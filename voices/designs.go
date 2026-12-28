package voices

import (
	"math"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// The synths that follow Sonic Pi's own designs, unit generator by unit
// generator, down to the filter formulas SuperCollider uses, so that a note is
// built the way Sonic Pi builds it. The amplitude envelope, pan and amp are
// the voice's own (voice.go); a design makes the signal before them, and
// reads its options (cutoff:, res:, detune:...) from Params.Opt by their
// Sonic Pi names.

// native is one running native voice.
type native struct {
	next func() float64        // the next sample, before the amplitude envelope
	lr   func() (l, r float64) // for a stereo synth, in place of next
	cut  func(midi float64)    // control cutoff: (a MIDI note); nil if the synth has none
	cur  func() float64        // the cutoff now, as a MIDI note
	own  bool                  // the synth applies its amplitude envelope itself
}

// nativeMaker builds a native voice. o reads an option by Sonic Pi's name,
// giving d when the note did not set it.
type nativeMaker func(v *Voice, o func(string, float64) float64) *native

// cutoffHolder keeps a native voice's cutoff (a MIDI note) so control can
// move it.
type cutoffHolder struct {
	midi     float64
	was, cps float64 // the last note worked out, and its frequency
}

// hz is asked every sample, and the cutoff seldom moves: the frequency is
// worked out again only when it has.
func (c *cutoffHolder) hz() float64 {
	if c.midi != c.was || c.cps == 0 {
		c.was, c.cps = c.midi, midicps(c.midi)
	}
	return c.cps
}

// bassFilterEnv is the filter envelope bass_foundation and bass_highend
// share: Env.adsr(0, 0.5, 0.2, 0.2) held at its sustain.
func bassFilterEnv(t float64) float64 {
	if t >= 0.5 {
		return 0.2
	}
	return shapeAt(5, -4, 1, 0.2, t/0.5)
}

func newBassFoundation(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 83)}
	rq := rqOf(o("res", 0.5))
	var f scRLPF
	var sx osc
	var leak leaky
	n := 0
	return &native{
		next: func() float64 {
			t := float64(n) / v.sr
			n++
			x := sawBL(sx.step(v.freq/v.sr), v.freq/v.sr)
			return f.run(leak.run(x), cut.hz()*bassFilterEnv(t)+100, rq, v.sr)
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newBassHighend(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 102)}
	rq := rqOf(o("res", 0.9))
	drive := o("drive", 2)
	var f scRLPF
	var s [3]osc
	var leak leaky
	shelf := lowShelf(300, 1, -12, v.sr)
	peak := peakEQ(1600, 1, -6, v.sr)
	n := 0
	os := newOversamplerN(2) // the drive folds harmonics back otherwise
	shape := func(y float64) float64 {
		ab := math.Abs(y)
		return y * (ab + drive) / ((y*y+drive-1)*ab + 1)
	}
	return &native{
		next: func() float64 {
			t := float64(n) / v.sr
			n++
			var x float64
			for i, m := range [3]float64{0.25, 1, 1.5} {
				dt := v.freq * m / v.sr
				x += sawBL(s[i].step(dt), dt) * [3]float64{0.5, 0.4, 0.1}[i]
			}
			y := os.run(f.run(leak.run(x), cut.hz()*bassFilterEnv(t)+100, rq, v.sr), shape)
			y = peak.run(shelf.run(y))
			return y * 2
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newWinwoodLead(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 119)}
	rq := rqOf(o("res", 0.2))
	width, rate := o("lfo_width", 0.01), o("lfo_rate", 8)
	ratio, length := o("ramp_ratio", 0.5), math.Max(o("ramp_length", 0.2), 1e-4)
	var f scRLPF
	var p1, p2, lfo osc
	var leak leaky
	shelf := lowShelf(351, 1, -9, v.sr)
	n := 0
	return &native{
		next: func() float64 {
			t := float64(n) / v.sr
			n++
			ramp := 1.0
			if t < length {
				ramp = shapeAt(5, -4, 0, 1, t/length)
			}
			ramp = ratio*ramp + (1 - ratio)
			l := lfTriAt(lfo.step(rate / v.sr))
			f1 := v.freq * ramp * (1 + width*l)
			f2 := f1 * 1.001
			x := (pulseBL(p1.step(f1/v.sr), f1/v.sr, 0.2) + pulseBL(p2.step(f2/v.sr), f2/v.sr, 0.19)) * 0.5
			return shelf.run(f.run(leak.run(x), cut.hz(), rq, v.sr))
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newZawa(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 100)}
	rq := rqOf(o("res", 0.9))
	phase := math.Max(o("phase", 1), 1e-3) // seconds
	po := o("phase_offset", 0)
	wave, rng := int(o("wave", 3)), o("range", 24)
	disable, invert, pw := o("disable_wave", 0) > 0, o("invert_wave", 0) > 0, o("pulse_width", 0.5)
	var f scRLPF
	var lf osc
	var sync, saw float64 // SyncSaw phases in -1..1
	n := 0
	return &native{
		next: func() float64 {
			n++
			p := lf.step(1 / phase / v.sr)
			var c float64
			switch wave {
			case 0: // -LFSaw, starting at phase 2*offset+1
				c = -(math.Mod(2*po+1+2*p+1, 2) - 1)
			case 1: // LFPulse
				if math.Mod(po+p, 1) < pw {
					c = 1
				} else {
					c = -1
				}
			case 2: // LFTri, starting at phase 2*offset+1
				x := math.Mod(2*po+1+4*p+1, 4) - 1
				if x < 1 {
					c = x
				} else {
					c = 2 - x
				}
			default:
				c = math.Sin(2*math.Pi*p + (po+0.25)*2*math.Pi)
			}
			if invert {
				c = -c
			}
			note := 69 + 12*math.Log2(v.freq/440)
			sf := midicps(note + rng)
			if !disable {
				sf = midicps(linlin(c, -1, 1, note, note+rng))
			}
			// SyncSaw: a saw at sf whose phase restarts every period of the note
			f1, f2 := 2*v.freq/v.sr, 2*sf/v.sr
			z := saw
			saw += f2
			if saw >= 1 {
				saw -= 2
			}
			sync += f1
			if sync >= 1 {
				sync -= 2
				saw = (sync+1)*f2/f1 - 1
			}
			return f.run(z, cut.hz(), rq, v.sr) * 0.5
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newSupersaw(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 130)}
	rq := rqOf(o("res", 0.7))
	var f scRLPF
	var main osc
	var sh [4]osc
	dc := leakDC{coef: 0.995}
	nz := newNormalizer(1, 0.01, v.sr)
	rates := [4]float64{4, 7, 5, 2}
	return &native{
		next: func() float64 {
			in := lfSawAt(main.step(v.freq / v.sr))
			var sum float64
			for i := range sh {
				c := 0.0
				if in > lfSawAt(sh[i].step(rates[i]/v.sr)) {
					c = 1
				}
				sum += in - c
			}
			x := dc.run((sum - in) * 0.25)
			return nz.run(f.run(x, cut.hz(), rq, v.sr)) * 0.9
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newSubpulse(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 100)}
	pw, sub, det := o("pulse_width", 0.5), o("sub_amp", 1), o("sub_detune", -12)
	var p, s osc
	var leak leaky
	var lpq biq
	last := -1.0
	nz := newNormalizer(1, 0.01, v.sr)
	return &native{
		next: func() float64 {
			dt := v.freq / v.sr
			x := leak.run(pulseBL(p.step(dt), dt, pw))
			x += sub * math.Sin(2*math.Pi*s.step(v.freq*math.Pow(2, det/12)/v.sr))
			if hz := cut.hz(); hz != last {
				keep := lpq
				lpq = lowpass2(hz, v.sr)
				lpq.z1, lpq.z2 = keep.z1, keep.z2
				last = hz
			}
			return nz.run(lpq.run(x)) * 0.8
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newChiplead(v *Voice, o func(string, float64) float64) *native {
	w := [3]float64{0.125, 0.25, 0.5}[int(clamp(o("width", 0), 0, 2))]
	var p osc
	var leak leaky
	os := newOversamplerN(2)
	softclip := func(x float64) float64 {
		if a := math.Abs(x); a > 0.5 {
			return (a - 0.25) / x
		}
		return x
	}
	return &native{
		next: func() float64 {
			dt := v.freq / v.sr
			// its harmonics kept under 0.4 of the sample rate: the
			// oversampler's filters let through what is above, and the
			// clip would fold it back
			return os.run(leak.run(pulseBL(p.step(dt), dt/0.8, w)), softclip) * 0.8
		},
	}
}

func newChipbass(v *Voice, o func(string, float64) float64) *native {
	// a 32-step triangle, 16 levels, stepped at 32 times the note: read
	// from band-limited tables, at any speed. Stepped one step a sample at
	// most, it could not go above 1500 Hz (48000/32) and played high notes
	// at the wrong pitch; stepped as it was, each step aliased.
	tabs := chipTables()
	dt := v.freq / v.sr
	tab := tabs.forStep(dt)
	var p osc
	return &native{
		next: func() float64 { return tab.at(p.step(dt)) },
	}
}

func newTB303(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 120)}
	cmin := o("cutoff_min", 30)
	rq := rqOf(o("res", 0.9))
	wave, pw := int(o("wave", 0)), o("pulse_width", 0.5)
	// the level envelope is the voice's own; these time the filter's
	att, dec, sus, rel := o("attack", 0.01), o("decay", 0), o("sustain", 0), o("release", 1)
	pick := func(k string, d float64) float64 {
		if x := o(k, -1); x >= 0 {
			return x
		}
		return d
	}
	cat, cdc, csu, cre := pick("cutoff_attack", att), pick("cutoff_decay", dec), pick("cutoff_sustain", sus), pick("cutoff_release", rel)
	cal, csl := o("cutoff_attack_level", 1), o("cutoff_sustain_level", 1)
	cdl := o("cutoff_decay_level", -1)
	if cdl < 0 {
		cdl = csl
	}
	cc := o("cutoff_env_curve", 2)
	fe := &curveEnv{lv: []float64{0, cal, cdl, csl, 0}, tm: []float64{cat, cdc, csu, cre}, shape: 5, curve: cc}
	var f scRLPF
	var p osc
	var leak leaky
	n := 0
	return &native{
		next: func() float64 {
			t := float64(n) / v.sr
			n++
			dt := v.freq / v.sr
			var x float64
			switch wave {
			case 1:
				x = leak.run(pulseBL(p.step(dt), dt, pw))
			case 2:
				x = 2 * lfTriAt(p.step(dt))
			default:
				x = leak.run(sawBL(p.step(dt), dt))
			}
			return f.run(x, midicps(cmin)+fe.at(t)*cut.hz(), rq, v.sr)
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newGrowl(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 130)}
	rq := rqOf(o("res", 0.7))
	var sw, sn osc
	var leak leaky
	lp := lowpass2(440, v.sr)
	var f scRLPF
	ps := ugens.NewPitchShift(0.5, v.sr, v.rng)
	ps.Set(1, 0, 0.001)
	return &native{
		next: func() float64 {
			a := leak.run(sawBL(sw.step(0.25*v.freq/v.sr), 0.25*v.freq/v.sr))
			b := math.Sin(2 * math.Pi * sn.step(1.01*v.freq/v.sr))
			x := lp.run((a + b) * 0.5)
			// the pitch stays as it is, and the grains are up to 1 ms apart. They
			// begin with silence, so the sound swells in over half a second
			return f.run(ps.Run(x), cut.hz(), rq, v.sr) * 3
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

// The noise synths filter one kind of noise with an RLPF and a fixed gain.
func noiseSynth(src func(v *Voice) func() float64, gain float64) nativeMaker {
	return func(v *Voice, o func(string, float64) float64) *native {
		cut := &cutoffHolder{midi: o("cutoff", 110)}
		rq := rqOf(o("res", 0))
		gen := src(v)
		var f scRLPF
		return &native{
			next: func() float64 { return gain * f.run(gen(), cut.hz(), rq, v.sr) },
			cut:  func(m float64) { cut.midi = m },
			cur:  func() float64 { return cut.midi },
		}
	}
}

func newChipnoise(v *Voice, o func(string, float64) float64) *native {
	bands := [16]float64{1, 2, 4, 5.34, 8, 10.68, 16, 19.03, 25.4, 32, 42.71, 64, 128, 256, 512, 1024}
	var ph float64
	val := 1.0
	return &native{
		next: func() float64 {
			f := 220 * bands[int(clamp(math.Floor(o("freq_band", 0)), 0, 15))]
			ph += f / v.sr
			if ph >= 1 {
				ph -= math.Floor(ph)
				val = 1
				if white(v) < 0 {
					val = -1
				}
			}
			x := val
			if a := math.Abs(x); a > 0.5 {
				x = (a - 0.25) / x
			}
			return x * 0.8
		},
	}
}

func newRodeo(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 95)}
	rq := o("rq", 0.5)
	var p1, p2 osc
	var leak1, leak2 leaky
	var x1, x2, y1, y2 [4]float64
	n := 0
	// Sonic Pi sends a synth only the options that a set names, so what is not named is as
	// the compiled design has it: with the chorus on and the compressor off. The chorus
	// is heard through the compressor alone, so by itself it does nothing.
	useChorus, useComp := o("use_chorus", 1) != 0, o("use_compressor", 0) != 0
	var dl [4]*delayC
	// the chorus delays were picked with rrand(0.005, 0.02) when Sonic Pi's
	// rodeo synthdef was compiled, so they are the same every time
	maxd := [4]float64{0.00525897, 0.0170652, 0.0195377, 0.00738289}
	var lfn [4]lfNoise1
	for i := range dl {
		dl[i] = newDelayC(maxd[i], v.sr)
		lfn[i] = newLFNoise1(0.1+0.5*rand01(v), v)
	}
	// Splay.ar: four sources panned from left to right with equal power
	// pans, at 1/sqrt(4) each
	var gl, gr [4]float64
	for i := range gl {
		pos := -1 + 2*float64(i)/3
		a := (pos + 1) * math.Pi / 4
		gl[i], gr[i] = 0.5*math.Cos(a), 0.5*math.Sin(a)
	}
	run := func(k int, x, a0, a1, b1, b2 float64) float64 {
		y := a0*x + a1*x1[k] + a0*x2[k] + b1*y1[k] + b2*y2[k]
		x2[k], x1[k] = x1[k], x
		y2[k], y1[k] = y1[k], y
		return y
	}
	return &native{
		next: func() float64 {
			t := float64(n) / v.sr
			n++
			var fe float64 // the filter envelope: 1 falling to 0.8 over a second, squared
			if t < 1 {
				fe = shapeAt(5, -4, 1, 0.8, t)
			} else {
				fe = 0.8
			}
			fc := fe*fe*cut.hz() + 200 + v.freq
			w := 2 * math.Pi * math.Min(fc, v.sr*0.45) / v.sr
			cs, sn := math.Cos(w), math.Sin(w)
			al := sn * 0.5 * math.Sqrt(rq)
			r := 1 / (1 + al)
			a0, a1, b1, b2 := (1-cs)*0.5*r, (1-cs)*r, 2*cs*r, -(1-al)*r
			hi := 0.3 * leak2.run(pulseBL(p2.step(6.92429*v.freq/v.sr), 6.92429*v.freq/v.sr, 0.1))
			lo := 0.7 * leak1.run(pulseBL(p1.step(v.freq/v.sr), v.freq/v.sr, 0.2))
			a := run(1, run(0, lo, a0, a1, b1, b2), a0, a1, b1, b2)
			b := run(3, run(2, hi, a0, a1, b1, b2), a0, a1, b1, b2)
			if !useComp {
				return a + b
			}
			// chorus: four delays of the low pulse, spread over the stereo
			// field (or the dry pair when the chorus is off); then
			// 2*(snd+chorus), which the Compander leaves alone (its control
			// is amp_scale*snd, always below the 0.4 threshold, with slope 1
			// there), and Mix adds the two channels
			cl, cr := a, b
			if useChorus {
				cl, cr = 0, 0
				for i := range dl {
					dl[i].write(a)
					y := dl[i].read((0.75 + 0.25*lfn[i].next()) * maxd[i] * v.sr)
					cl += y * gl[i]
					cr += y * gr[i]
				}
			}
			return 2 * (a + b + cl + cr)
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newOrgan(v *Voice, o func(string, float64) float64) *native {
	env := adsrOf(o, 0.01, 0, 1, 0.01, 1)
	bars := [9]float64{o("bass", 8), o("quint", 8), o("fundamental", 8), o("oct", 8), o("nazard", 0),
		o("blockflute", 0), o("tierce", 0), o("larigot", 0), o("sifflute", 0)}
	discs := [9]float64{0.5, 1.5, 1, 2, 3, 4, 5, 6, 8}
	rf := o("rs_freq", 6.7)
	lf := math.Max(linlin(rf, 0, 6.666667, -0.047619, 5.666667), 0)
	delay, onset, fv := o("rs_delay", 0), o("rs_onset", 0), o("rs_freq_var", 0.1)
	var htPh, hpPh float64
	if rf >= 1 { // Select.kr(rs_freq, [0, -pi]): index 0 for rs_freq < 1
		htPh, hpPh = -math.Pi, -math.Pi/2
	}
	lt := newVibrato(v, lf, o("rs_amplitude_depth", 0.2), delay, onset, fv, fv, 0)
	ht := newVibrato(v, rf, o("rs_amplitude_depth", 0.2), delay, onset, fv, fv, htPh)
	lp := newVibrato(v, lf, o("rs_pan_depth", 0.05), delay, onset, fv, fv, 0)
	hp := newVibrato(v, rf, o("rs_pan_depth", 0.05), delay, onset, fv, fv, hpPh)
	pv := newVibrato(v, rf, o("rs_pitch_depth", 0.008), delay, onset, fv, fv, 0)
	var ph [9]float64
	lo, hi := lowpass2(800, v.sr), highpass2(800, v.sr)
	n := 0
	panGain := func(pos float64) (float64, float64) { // Pan2's gains with the centre at 1
		pos = clamp(pos, -1, 1)
		a := (pos + 1) * math.Pi / 4
		return math.Cos(a) / math.Sqrt2 * 2, math.Sin(a) / math.Sqrt2 * 2
	}
	return &native{
		own: true,
		lr: func() (float64, float64) {
			t := float64(n) / v.sr
			n++
			eg := env.shaped(t, 3)
			pitch := v.freq * (1 + pv.next(t))
			var x float64
			for i := range ph {
				ph[i] += pitch * discs[i] / v.sr
				ph[i] -= math.Floor(ph[i])
				x += math.Sin(2*math.Pi*ph[i]) * eg * bars[i] / 144
			}
			x = x / (1 + math.Abs(x))
			l := lo.run(x) * (1 + lt.next(t))
			h := hi.run(x) * (1 + ht.next(t))
			ll, lr := panGain(lp.next(t))
			hl, hr := panGain(hp.next(t))
			L, R := l*ll+h*hl, l*lr+h*hr
			L, R = L/(1+math.Abs(L))*4, R/(1+math.Abs(R))*4
			return L, R
		},
	}
}

func newProphet(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 110)}
	rq := 1 - o("res", 0.7)
	var p1, p5 osc
	var leak leaky
	nz := newNormalizer(1, 0.01, v.sr)
	lfn := newLFNoise1(0.2, v)
	var rl scRLPF
	var dc leakDC
	dc.coef = 0.995
	ph5 := 0.0
	n := 0
	return &native{
		own: true,
		next: func() float64 {
			t := float64(n) / v.sr
			n++
			env := v.envNow
			dt := v.freq / v.sr
			c := p1.step(dt)
			w1 := 0.1 / (1.2 + math.Sin(2*math.Pi*t))
			w2 := 0.8 * (1.2 + math.Sin(2*math.Pi*0.3*t) + 0.7) / 2
			w3 := 0.8 * (1.2 + lfTriAt(0.4*t)) / 2
			w4 := 0.8 * (1.2 + lfTriAt(0.4*t+0.19/4)) / 2
			ph5 += (2 + lfn.next()) / v.sr
			w5 := 0.8 * (1.2 + lfTriAt(ph5)) / 2
			cl := func(w float64) float64 { return w }
			s := pulseBL(c, dt, cl(w1)) + pulseBL(c, dt, cl(w2)) + pulseBL(c, dt, cl(w3)) + pulseBL(c, dt, cl(w4))
			s += 0.5 * pulseBL(p5.step(dt/2), dt/2, cl(w5))
			// scsynth's Pulse drifts in phase as its width moves, which lowers the
			// summed peaks the Normalizer sees; this trim matches the level measured
			// from the compiled synthdef (./against).
			s = nz.run(leak.run(s)*0.2) * 0.92
			y := rl.run(env*s*s, cut.hz(), rq, v.sr)
			return dc.run(1.5 * env * y)
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

// newBeep is a sine and no more, from phase_offset: of a cycle on. It has no
// filter: cutoff: does nothing to it.
func newBeep(v *Voice, o func(string, float64) float64) *native {
	p := 2 * math.Pi * o("phase_offset", 0)
	return &native{next: func() float64 {
		p += v.freq * 2 * math.Pi / v.sr
		return float64(float32(math.Sin(p)))
	}}
}

// filtered is how Sonic Pi makes its plain synths (basic.clj): a wave, a low-pass
// filter at cutoff:, and a normaliser, which brings what is left back to full
// level. gain is the design's amp-fudge.
func filtered(gain float64, wave func(v *Voice, o func(string, float64) float64) func() float64) nativeMaker {
	return func(v *Voice, o func(string, float64) float64) *native {
		cut := &cutoffHolder{midi: o("cutoff", 100)}
		x := wave(v, o)
		var lp butter
		nz := newNormalizer(1, 0.01, v.sr)
		return &native{
			next: func() float64 { return gain * nz.run(lp.low(x(), cut.hz(), v.sr)) },
			cut:  func(m float64) { cut.midi = m },
			cur:  func() float64 { return cut.midi },
		}
	}
}

func sineWave(v *Voice, _ func(string, float64) float64) func() float64 {
	var p osc
	return func() float64 { return math.Sin(2 * math.Pi * p.step(v.freq/v.sr)) }
}

func sawWave(v *Voice, _ func(string, float64) float64) func() float64 {
	var p osc
	var leak leaky
	return func() float64 {
		dt := v.freq / v.sr
		return leak.run(sawBL(p.step(dt), dt))
	}
}

func squareWave(v *Voice, _ func(string, float64) float64) func() float64 {
	var p osc
	var leak leaky
	return func() float64 {
		dt := v.freq / v.sr
		return leak.run(pulseBL(p.step(dt), dt, 0.5))
	}
}

func pulseWave(v *Voice, o func(string, float64) float64) func() float64 {
	w := o("pulse_width", 0.5)
	var p osc
	var leak leaky
	return func() float64 {
		dt := v.freq / v.sr
		return leak.run(pulseBL(p.step(dt), dt, w))
	}
}

func triWave(v *Voice, _ func(string, float64) float64) func() float64 {
	var p osc
	return func() float64 {
		dt := v.freq / v.sr
		return lfTriBL(p.step(dt), dt)
	}
}

// two is a wave twice, the second detune: semitones over the first.
// leaks is whether it is one of those that leak.
func two(wave func(p, dt float64) float64, leaks bool) func(v *Voice, o func(string, float64) float64) func() float64 {
	return func(v *Voice, o func(string, float64) float64) func() float64 {
		det := o("detune", 0.1)
		var a, b osc
		var leak leaky
		return func() float64 {
			d1 := v.freq / v.sr
			d2 := d1 * math.Pow(2, det/12)
			s := wave(a.step(d1), d1) + wave(b.step(d2), d2)
			if leaks {
				s = leak.run(s)
			}
			return 0.5 * s
		}
	}
}

func twoPulses(v *Voice, o func(string, float64) float64) func() float64 {
	w1, w2 := o("pulse_width", 0.5), o("dpulse_width", -1)
	if w2 < 0 {
		w2 = w1
	}
	det := o("detune", 0.1)
	var a, b osc
	var leak leaky
	return func() float64 {
		d1 := v.freq / v.sr
		d2 := d1 * math.Pow(2, det/12)
		return leak.run(pulseBL(a.step(d1), d1, w1)+pulseBL(b.step(d2), d2, w2)) / 2
	}
}

// fmSynth is a sine whose frequency another sine moves: divisor: times slower, by
// depth: times the note's own frequency, as far as the envelope is up. It then
// goes through a low-pass filter at cutoff:, and no normaliser. gain is the design's
// amp-fudge.
//
// Its sidebands spread a modulator's width apart, out to about (index + 1) of
// them either side (Carson's rule): high notes at a large depth: pass half the
// sample rate and would fold back as tones that are not in the note. Such a
// note is made at twice the rate and filtered back down.
func fmSynth(gain float64) nativeMaker {
	return func(v *Voice, o func(string, float64) float64) *native {
		cut := &cutoffHolder{midi: o("cutoff", 100)}
		div, depth := math.Max(o("divisor", 2), 1e-3), o("depth", 1)
		var carrier, modulator osc
		var lp butter
		steps := 1.0
		var down *hbDown
		if v.freq+(math.Abs(depth)*div+1)*v.freq/div > 0.45*v.sr {
			steps, down = 2, newHBDown(halfband(stageTaps(0)))
		}
		sine := func(p float64) float64 { return math.Sin(2 * math.Pi * p) }
		at := func() float64 {
			m := sine(modulator.step(v.freq / div / v.sr / steps))
			return sine(carrier.step(v.freq * (1 + v.envNow*depth*m) / v.sr / steps))
		}
		return &native{
			next: func() float64 {
				var x float64
				if down == nil {
					x = at()
				} else {
					down.push(at())
					down.push(at())
					x = down.out()
				}
				return gain * lp.low(x, cut.hz(), v.sr)
			},
			cut: func(m float64) { cut.midi = m },
			cur: func() float64 { return cut.midi },
		}
	}
}

// bellPart is one sine of a bell: its frequency ratio, level and the share
// of the decay, sustain and release times it lasts for.
type bellPart struct{ ratio, level, mult float64 }

func newBellSynth(parts []bellPart) nativeMaker {
	return func(v *Voice, o func(string, float64) float64) *native {
		att, dec, sus, rel := o("attack", 0), o("decay", 0), o("sustain", 0), o("release", 1)
		al, sl := o("attack_level", 1), o("sustain_level", 1)
		ph := make([]osc, len(parts))
		n := 0
		return &native{
			own: true,
			next: func() float64 {
				t := float64(n) / v.sr
				n++
				var s float64
				for i, p := range parts {
					e := bellEnv(t, att, dec*p.mult, sus*p.mult, rel*p.mult, al, sl)
					if e == 0 {
						continue
					}
					s += p.level * e * math.Sin(2*math.Pi*ph[i].step(v.freq*p.ratio/v.sr))
				}
				return s
			},
		}
	}
}

// bellEnv is the linear envelope of one bell partial: 0 up to the attack
// level, down to the sustain level over the decay, held, then to 0.
func bellEnv(t, a, d, s, r, al, sl float64) float64 {
	if t < a {
		return al * t / a
	}
	t -= a
	if t < d {
		return al + (sl-al)*t/d
	}
	t -= d
	if t < s {
		return sl
	}
	t -= s
	if t < r {
		return sl * (1 - t/r)
	}
	return 0
}

// ringz is SuperCollider's Ringz: a resonator that rings for ring seconds.
type ringz struct{ y1, y2, hz, b1, b2 float64 }

func (r *ringz) run(x, hz, ring, sr float64) float64 {
	if hz != r.hz {
		r.hz = hz
		q := 0.0
		if ring != 0 {
			q = math.Exp(math.Log(0.001) / (ring * sr))
		}
		r.b1, r.b2 = 4*q*q*math.Cos(2*math.Pi*math.Min(hz, sr*0.49)/sr)/(1+q*q), -q*q
	}
	y := x + r.b1*r.y1 + r.b2*r.y2
	out := 0.5 * (y - r.y2)
	r.y2, r.y1 = r.y1, y
	return out
}

func newDarkAmbience(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 110)}
	rq := rqOf(o("res", 0.7))
	up := [2]float64{math.Pow(2, o("detune1", 12)/12), math.Pow(2, o("detune2", 24)/12)}
	ring := math.Max(o("ring", 0.2), 0)
	var src func() float64
	gain := 0.002
	switch int(clamp(o("noise", 0), 0, 4)) {
	case 0:
		src, gain = pinkSrc(v), 0.005
	case 1:
		src = brownSrc(v)
	case 2:
		src = whiteSrc(v)
	case 3:
		src, gain = clipSrc(v), 0.001
	default:
		src, gain = graySrc(v), 0.001
	}
	var rings [3]ringz
	room := ugens.NewGVerb(v.sr, clamp(math.Abs(o("room", 70)), 0.1, 299), o("reverb_time", 100), 0.5, 0.5, 15, 1, 0.7, 0.5)
	var f [2]scRLPF
	return &native{
		own: true, // its envelope is on what goes into the reverb, and on what comes out
		lr: func() (float64, float64) {
			x := gain * src()
			x = 2*rings[0].run(x, v.freq, ring, v.sr) + rings[1].run(x, v.freq*up[0], ring, v.sr) + rings[2].run(x, v.freq*up[1], ring, v.sr)
			l, r := room.Run(v.envNow * x / 4)
			hz := cut.hz()
			return f[0].run(v.envNow*math.Tanh(l), hz, rq, v.sr), f[1].run(v.envNow*math.Tanh(r), hz, rq, v.sr)
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}

func newHollow(v *Voice, o func(string, float64) float64) *native {
	cut := &cutoffHolder{midi: o("cutoff", 90)}
	rq := 1 - o("res", 0.99)
	norm := o("norm", 0) != 0
	var src func() float64
	switch int(o("noise", 1)) {
	case 0:
		src = pinkSrc(v)
	case 2:
		w := whiteSrc(v)
		src = func() float64 { return 0.5 * w() }
	case 3:
		c := clipSrc(v)
		src = func() float64 { return 0.2 * c() }
	case 4:
		g := graySrc(v)
		src = func() float64 { return 0.2 * g() }
	default:
		b := brownSrc(v)
		src = func() float64 { return 0.4 * b() }
	}
	var bp [3]scBPF
	var lp butter
	nz := newNormalizer(1, 0.01, v.sr)
	mul := [3]float64{1, 2, 4}
	gain := [3]float64{1, 0.5, 0.125}
	return &native{
		own: true,
		next: func() float64 {
			env := v.envNow
			x := src() * env
			var s float64
			for k := range bp {
				s += gain[k] * bp[k].run(x, math.Min(v.freq*mul[k], v.sr*0.49), rq, v.sr)
			}
			y := lp.low(s, cut.hz(), v.sr)
			if norm {
				y = nz.run(y)
			}
			return 15 * env * y
		},
		cut: func(m float64) { cut.midi = m },
		cur: func() float64 { return cut.midi },
	}
}
