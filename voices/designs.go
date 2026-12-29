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
	own  bool                  // the synth applies its amplitude envelope itself
	pans bool                  // and its pan (v.panNow), at Pan2's gains
}

// nativeMaker builds a native voice. o reads an option by Sonic Pi's name,
// giving d when the note did not set it.
type nativeMaker func(v *Voice, o func(string, float64) float64) *native

// bassFilterEnv is the filter envelope bass_foundation and bass_highend
// share: Env.adsr(0, 0.5, 0.2, 0.2) held at its sustain.
func bassFilterEnv(t float64) float64 {
	if t == 0 { // it begins at 0, and is up with the next sample; the filter hears it by control blocks
		return 0
	}
	if t >= 0.5 {
		return 0.2
	}
	return shapeAt(5, -4, 1, 0.2, t/0.5)
}

func newBassFoundation(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(83)
	res := v.live("res", 0.5)
	var f scRLPF
	wave := newSaw(v.sr)
	n := 0
	return &native{
		next: func() float64 {
			t := float64(n) / v.sr
			n++
			return f.run(wave.next(v.freq), cut.hz()*bassFilterEnv(t)+100, res.now, v.sr)
		},
	}
}

func newBassHighend(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(102)
	res := v.live("res", 0.9)
	push := v.live("drive", 2)
	var f scRLPF
	s := [3]saw{newSaw(v.sr), newSaw(v.sr), newSaw(v.sr)}
	shelf := lowShelf(300, 1, -12, v.sr)
	peak := peakEQ(1600, 1, -6, v.sr)
	n := 0
	// The design squares the sound with a power, which in SuperCollider keeps the sign: so the half of a wave below 0 is
	// bent another way, and grows without end as it nears -1.32 (with drive: 2), where what it is divided by is 0. Sonic Pi
	// lets that out as a burst, thousands of times as loud as full. Here no more than 4 comes out, which a plain note does not reach.
	shape := func(y float64) float64 {
		ab, drive := math.Abs(y), push.now
		by := (y*ab+drive-1)*ab + 1
		if x := y * (ab + drive) / by; by > 0 && x > -4 {
			return min(x, 4)
		}
		return -4
	}
	return &native{
		next: func() float64 {
			t := float64(n) / v.sr
			n++
			var x float64
			for i, m := range [3]float64{0.25, 1, 1.5} {
				x += s[i].next(v.freq*m) * [3]float64{0.5, 0.4, 0.1}[i]
			}
			y := shape(f.run(x, cut.hz()*bassFilterEnv(t)+100, res.now, v.sr))
			y = peak.run(shelf.run(y))
			return y * 2
		},
	}
}

func newWinwoodLead(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(119)
	res := v.live("res", 0.2)
	width, rate := v.live("lfo_width", 0.01), v.live("lfo_rate", 8)
	ratio, length := o("ramp_ratio", 0.5), math.Max(o("ramp_length", 0.2), 1e-4)
	var f scRLPF
	p1, p2 := newPulse(v.sr), newPulse(v.sr)
	var lfo osc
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
			l := lfTriAt(lfo.step(rate.now / v.sr))
			f1 := v.freq * ramp * (1 + width.now*l)
			f2 := f1 * 1.001
			x := (p1.next(f1, 0.2) + p2.next(f2, 0.19)) * 0.5
			return shelf.run(f.run(x, cut.hz(), res.now, v.sr))
		},
	}
}

// syncSaw is SuperCollider's SyncSaw: a saw that begins again with every period of another.
type syncSaw struct{ p1, p2, f1, f2 float64 } // -1 to 1, and how far with each sample

func (s *syncSaw) next() float64 {
	z := s.p2
	if s.p2 += s.f2; s.p2 >= 1 {
		s.p2 -= 2
	}
	if s.p1 += s.f1; s.p1 >= 1 {
		s.p1 -= 2
		s.p2 = (s.p1+1)*s.f2/s.f1 - 1
	}
	return z
}

func newZawa(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(100)
	res := v.live("res", 0.9)
	phase := v.live("phase", 1) // seconds
	po := o("phase_offset", 0)
	wave, rng := v.jump("wave", 3), v.live("range", 24)
	disable, invert, pw := v.jump("disable_wave", 0), v.jump("invert_wave", 0), v.live("pulse_width", 0.5)
	var f scRLPF
	var lf osc
	pulse := slowPulse{po, pw.now}
	var sync syncSaw
	n := 0
	return &native{
		next: func() float64 {
			if n++; n%blockLen != 1 {
				return f.run(sync.next(), cut.hz(), res.now, v.sr) * 0.5
			}
			p := lf.step(blockLen / math.Max(phase.now, 1e-3) / v.sr)
			up := pulse.next(1/max(float32(phase.now), 1e-3), pw.now, blockLen/v.sr)
			var c float64
			switch int(wave.now) {
			case 0: // -LFSaw, starting at phase 2*offset+1
				c = -(math.Mod(2*po+1+2*p+1, 2) - 1)
			case 1: // LFPulse
				c = up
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
			if invert.now > 0 {
				c = -c
			}
			note := 69 + 12*math.Log2(v.freq/440)
			sf := midicps(note + rng.now)
			if disable.now <= 0 {
				sf = midicps(linlin(c, -1, 1, note, note+rng.now))
			}
			sync.f1, sync.f2 = min(2*v.freq/v.sr, 2), min(2*sf/v.sr, 2)
			if n == 1 {
				sync.next() // SyncSaw is a sample on as it starts
			}
			return f.run(sync.next(), cut.hz(), res.now, v.sr) * 0.5
		},
	}
}

func newSupersaw(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(130)
	res := v.live("res", 0.7)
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
			return nz.run(f.run(x, cut.hz(), res.now, v.sr)) * 0.9
		},
	}
}

func newSubpulse(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(100)
	pw, sub, det := v.live("pulse_width", 0.5), v.jump("sub_amp", 1), v.live("sub_detune", -12)
	p := newPulse(v.sr)
	var s osc
	var lp butter
	nz := newNormalizer(1, 0.01, v.sr)
	return &native{
		next: func() float64 {
			x := p.next(v.freq, pw.now)
			x += sub.at() * math.Sin(2*math.Pi*s.step(v.freq*math.Pow(2, det.now/12)/v.sr))
			return nz.run(lp.low(x, cut.hz(), v.sr)) * 0.8
		},
	}
}

func newChiplead(v *Voice, o func(string, float64) float64) *native {
	width, hz := v.jump("width", 0), v.chipHz(0.1)
	p := newPulse(v.sr)
	softclip := func(x float64) float64 {
		if a := math.Abs(x); a > 0.5 {
			return (a - 0.25) / x
		}
		return x
	}
	return &native{
		next: func() float64 {
			return softclip(p.next(hz(), [3]float64{0.125, 0.25, 0.5}[int(clamp(width.now, 0, 2))])) * 0.8 // what goes above half the sample rate folds back, as in Sonic Pi
		},
	}
}

func newChipbass(v *Voice, o func(string, float64) float64) *native {
	// a 32-step triangle, 16 levels, stepped at 32 times the note: read
	// from band-limited tables, at any speed. Stepped one step a sample at
	// most, it could not go above 1500 Hz (48000/32) and played high notes
	// at the wrong pitch; stepped as it was, each step aliased.
	tabs := chipTables()
	hz, n := v.chipHz(0), 0
	var to moving // Impulse goes to another frequency over a control block
	var p osc
	var tab waveTable
	was := 0.0
	return &native{
		next: func() float64 {
			if n%blockLen == 0 {
				to.set(hz())
			}
			n++
			dt := to.next() / v.sr
			if dt != was {
				was, tab = dt, tabs.forStep(dt)
			}
			return tab.at(p.step(dt))
		},
	}
}

func newTB303(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(120)
	cmin := v.live("cutoff_min", 30)
	res := v.live("res", 0.9)
	wave, pw := v.jump("wave", 0), v.live("pulse_width", 0.5)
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
	fe := newStages(v.sr/blockLen, 0, [4]float64{cal, cdl, csl, 0}, [4]float64{cat, cdc, csu, cre}, 5)
	fe.curve = cc
	level := 0.0
	var f scRLPF
	var p osc
	a, b := newSaw(v.sr), newPulse(v.sr)
	n := 0
	return &native{
		next: func() float64 {
			if n%blockLen == 0 {
				level = fe.next()
			}
			n++
			var x float64
			switch int(wave.now) {
			case 1:
				x = b.next(v.freq, pw.now)
			case 2:
				x = 2 * lfTriAt(p.step(v.freq/v.sr))
			default:
				x = a.next(v.freq)
			}
			return f.run(x, midicps(cmin.now)+level*cut.hz(), res.now, v.sr)
		},
	}
}

func newGrowl(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(130)
	res := v.live("res", 0.7)
	sw := newSaw(v.sr)
	var sn osc
	lp := lowpass2(440, v.sr)
	var f scRLPF
	ps := ugens.NewPitchShift(0.5, v.sr, v.rng)
	ps.Set(1, 0, 0.001)
	return &native{
		next: func() float64 {
			a := sw.next(0.25 * v.freq)
			b := math.Sin(2 * math.Pi * sn.step(1.01*v.freq/v.sr))
			x := lp.run((a + b) * 0.5)
			// the pitch stays as it is, and the grains are up to 1 ms apart. They
			// begin with silence, so the sound swells in over half a second
			return f.run(ps.Run(x), cut.hz(), res.now, v.sr) * 3
		},
	}
}

// The noise synths filter one kind of noise with an RLPF and a fixed gain.
func noiseSynth(src func(v *Voice) func() float64, gain float64) nativeMaker {
	return func(v *Voice, o func(string, float64) float64) *native {
		cut := v.cutoff(110)
		res := v.live("res", 0)
		gen := src(v)
		var f scRLPF
		return &native{
			next: func() float64 { return gain * f.run(gen(), cut.hz(), res.now, v.sr) },
		}
	}
}

func newChipnoise(v *Voice, o func(string, float64) float64) *native {
	bands := [16]float64{1, 2, 4, 5.34, 8, 10.68, 16, 19.03, 25.4, 32, 42.71, 64, 128, 256, 512, 1024}
	band := v.live("freq_band", 0)
	var ph float64
	val := 1.0
	return &native{
		next: func() float64 {
			f := 220 * bands[int(clamp(math.Floor(band.now), 0, 15))]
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
	cut := v.cutoff(95)
	rq := v.jump("rq", 0.5)
	p1, p2 := newPulse(v.sr), newPulse(v.sr)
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
			al := sn * 0.5 * math.Sqrt(math.Max(rq.now, 0))
			r := 1 / (1 + al)
			a0, a1, b1, b2 := (1-cs)*0.5*r, (1-cs)*r, 2*cs*r, -(1-al)*r
			hi := 0.3 * p2.next(6.92429*v.freq, 0.1)
			lo := 0.7 * p1.next(v.freq, 0.2)
			a := run(1, run(0, lo, a0, a1, b1, b2), a0, a1, b1, b2)
			b := run(3, run(2, hi, a0, a1, b1, b2), a0, a1, b1, b2)
			if !useComp {
				return clamp(a+b, -4, 4) // as fm's: what a cutoff that jumps up lets out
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
			return clamp(2*(a+b+cl+cr), -4, 4)
		},
	}
}

func newOrgan(v *Voice, o func(string, float64) float64) *native {
	discs := [9]float64{0.5, 1.5, 1, 2, 3, 4, 5, 6, 8}
	turn := v.live("rs_freq", 6.7)
	rf := func() float64 { return turn.now }
	lf := func() float64 { return math.Max(linlin(turn.now, 0, 6.666667, -0.047619, 5.666667), 0) }
	delay, onset, fv := o("rs_delay", 0), o("rs_onset", 0), o("rs_freq_var", 0.1)
	var htPh, hpPh float64 // in periods, though the design's numbers look like radians
	if turn.now >= 1 {     // Select.kr(rs_freq, [0, -pi]): index 0 for rs_freq < 1
		htPh, hpPh = -math.Pi, -math.Pi/2
	}
	lt := newVibrato(v, lf, o("rs_amplitude_depth", 0.2), delay, onset, fv, fv, 0)
	ht := newVibrato(v, rf, o("rs_amplitude_depth", 0.2), delay, onset, fv, fv, htPh)
	lp := newVibrato(v, lf, o("rs_pan_depth", 0.05), delay, onset, fv, fv, 0)
	hp := newVibrato(v, rf, o("rs_pan_depth", 0.05), delay, onset, fv, fv, hpPh)
	pv := newVibrato(v, rf, o("rs_pitch_depth", 0.008), delay, onset, fv, fv, 0)
	lo, hi := lowpass2(800, v.sr), highpass2(800, v.sr)
	type bar struct {
		level       *live
		disc        float64
		phase, step int32
	}
	var bars [9]bar
	for i, name := range [9]string{"bass", "quint", "fundamental", "oct", "nazard", "blockflute", "tierce", "larigot", "sifflute"} {
		d := 0.0
		if i < 4 {
			d = 8
		}
		bars[i] = bar{level: v.live(name, d), disc: discs[i]}
	}
	sine, _ := blitTables()
	n := 0
	// of the low and the high part: its level, and Pan2's gains
	var part [2]struct{ level, left, right moving }
	return &native{
		own:  true,
		pans: true,
		lr: func() (float64, float64) {
			if n%blockLen == 0 {
				pitch := v.freq * (1 + pv.next()) * blitSize * 65536 / v.sr
				for i := range bars {
					bars[i].step = int32(int64(pitch * bars[i].disc))
				}
				for i, m := range [2][2]*vibrato{{lt, lp}, {ht, hp}} {
					part[i].level.set(1 + m[0].next())
					a := (clamp(m[1].next()+v.panNow, -1, 1) + 1) * math.Pi / 4
					part[i].left.set(math.Cos(a))
					part[i].right.set(math.Sin(a))
				}
			}
			n++
			var x float64
			for i := range bars {
				b := &bars[i]
				if b.level.now != 0 || b.level.was != 0 {
					x += float64(sine.at(b.phase)) * b.level.at()
				}
				b.phase += b.step
			}
			x *= v.envNow / 144
			x = x / (1 + math.Abs(x))
			l, h := lo.run(x)*part[0].level.next(), hi.run(x)*part[1].level.next()
			L := l*part[0].left.next() + h*part[1].left.next()
			R := l*part[0].right.next() + h*part[1].right.next()
			const full = 4 * math.Sqrt2 // the voice's own gains have the pan in the middle
			return L / (1 + math.Abs(L)) * full, R / (1 + math.Abs(R)) * full
		},
	}
}

func newProphet(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(110)
	res := v.live("res", 0.7)
	p := [5]pulse{newPulse(v.sr), newPulse(v.sr), newPulse(v.sr), newPulse(v.sr), newPulse(v.sr)}
	nz := newNormalizer(1, 0.01, v.sr)
	wander := newLFNoise2(0.2, v)
	drift := moving{}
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
			w1 := 0.1 / (1.2 + math.Sin(2*math.Pi*t))
			w2 := 0.8 * (1.2 + math.Sin(2*math.Pi*0.3*t) + 0.7) / 2
			w3 := 0.8 * (1.2 + lfTriAt(0.4*t)) / 2
			w4 := 0.8 * (1.2 + lfTriAt(0.4*t+0.19/4)) / 2
			if (n-1)%blockLen == 0 {
				drift.set(wander.next())
			}
			ph5 += (2 + drift.to) / v.sr
			w5 := 0.8 * (1.2 + lfTriAt(ph5)) / 2
			s := p[0].next(v.freq, w1) + p[1].next(v.freq, w2) + p[2].next(v.freq, w3) + p[3].next(v.freq, w4) + 0.5*p[4].next(v.freq/2, w5)
			s = nz.run(s * 0.2)
			y := rl.run(env*s*s, cut.hz(), res.now, v.sr)
			return dc.run(1.5 * env * y)
		},
	}
}

// newBeep is a sine and no more, phase_offset: of a cycle on. Another goes on from the next control block, over that
// block, as SinOsc's phase does. It has no filter: cutoff: does nothing to it.
func newBeep(v *Voice, o func(string, float64) float64) *native {
	offset := v.jump("phase_offset", 0)
	from := offset.now
	p, n := 2*math.Pi*from, 0
	var on moving // how much further it is than it began
	return &native{next: func() float64 {
		if n%blockLen == 0 {
			on.set(2 * math.Pi * (offset.now - from))
		}
		n++
		y := math.Sin(p + on.next())
		p += v.freq * 2 * math.Pi / v.sr
		return y
	}}
}

// filtered is how Sonic Pi makes its plain synths (basic.clj): a wave, a low-pass
// filter at cutoff:, and a normaliser, which brings what is left back to full
// level. gain is the design's amp-fudge.
func filtered(gain float64, wave func(v *Voice, o func(string, float64) float64) func() float64) nativeMaker {
	return func(v *Voice, o func(string, float64) float64) *native {
		cut := v.cutoff(100)
		x := wave(v, o)
		var lp butter
		nz := newNormalizer(1, 0.01, v.sr)
		return &native{
			next: func() float64 { return gain * nz.run(lp.low(x(), cut.hz(), v.sr)) },
		}
	}
}

func sineWave(v *Voice, _ func(string, float64) float64) func() float64 {
	var p osc
	return func() float64 { return math.Sin(2 * math.Pi * p.step(v.freq/v.sr)) }
}

func sawWave(v *Voice, _ func(string, float64) float64) func() float64 {
	s := newSaw(v.sr)
	return func() float64 { return s.next(v.freq) }
}

func squareWave(v *Voice, _ func(string, float64) float64) func() float64 {
	p := newPulse(v.sr)
	return func() float64 { return p.next(v.freq, 0.5) }
}

func pulseWave(v *Voice, o func(string, float64) float64) func() float64 {
	w := v.live("pulse_width", 0.5)
	p := newPulse(v.sr)
	return func() float64 { return p.next(v.freq, w.now) }
}

func triWave(v *Voice, _ func(string, float64) float64) func() float64 {
	var p osc
	return func() float64 {
		dt := v.freq / v.sr
		return lfTriBL(p.step(dt), dt)
	}
}

// twoTris, twoSaws and twoPulses are a wave twice, the second detune: semitones over the first.
func twoTris(v *Voice, o func(string, float64) float64) func() float64 {
	up := v.interval("detune", 0.1)
	var a, b osc
	return func() float64 {
		d1, d2 := v.freq/v.sr, v.freq*up()/v.sr
		return 0.5 * (lfTriBL(a.step(d1), d1) + lfTriBL(b.step(d2), d2))
	}
}

func twoSaws(v *Voice, o func(string, float64) float64) func() float64 {
	up := v.interval("detune", 0.1)
	a, b := newSaw(v.sr), newSaw(v.sr)
	return func() float64 { return 0.5 * (a.next(v.freq) + b.next(v.freq*up())) }
}

func twoPulses(v *Voice, o func(string, float64) float64) func() float64 {
	w1, w2 := v.live("pulse_width", 0.5), v.live(secondWidth, 0.5)
	up := v.interval("detune", 0.1)
	a, b := newPulse(v.sr), newPulse(v.sr)
	return func() float64 {
		return 0.5 * (a.next(v.freq, w1.now) + b.next(v.freq*up(), w2.now))
	}
}

// fmSynth is a sine whose frequency another sine moves: divisor: times slower, by
// depth: times the note's own frequency, as far as the envelope is up. It then
// goes through a low-pass filter at cutoff:, and no normaliser. gain is the design's
// amp-fudge.
// What its sidebands have above half the sample rate folds back, as in Sonic Pi.
func fmSynth(gain float64) nativeMaker {
	return func(v *Voice, o func(string, float64) float64) *native {
		cut := v.cutoff(100)
		divisor, depth := v.live("divisor", 2), v.live("depth", 1)
		var carrier, modulator osc
		var lp butter
		sine := func(p float64) float64 { return math.Sin(2 * math.Pi * p) }
		var hz moving // the carrier goes to another pitch over a control block, the modulator at once
		n := 0
		return &native{
			next: func() float64 {
				if n%blockLen == 0 {
					hz.set(v.freq)
				}
				n++
				m := sine(modulator.step(v.freq / math.Max(divisor.now, 1e-3) / v.sr))
				y := gain * lp.low(sine(carrier.step(hz.next()*(1+v.envNow*depth.at()*m)/v.sr)), cut.hz(), v.sr)
				// A cutoff that goes up at once, from far down, has SuperCollider's filter let out a burst: from 30 to 100 forty
				// times as loud as full. Sonic Pi lets that through. Here no more than 4 comes out, which no note reaches.
				return clamp(y, -4, 4)
			},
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
		ph, env := make([]osc, len(parts)), make([]Envelope, len(parts))
		for i, p := range parts {
			env[i] = Envelope{st: newStages(v.sr/blockLen, 0, [4]float64{al, sl, sl, 0}, [4]float64{att, dec * p.mult, sus * p.mult, rel * p.mult}, 1)}
		}
		return &native{
			own: true,
			next: func() float64 {
				var s float64
				for i, p := range parts {
					s += p.level * float64(env[i].Next()) * math.Sin(2*math.Pi*ph[i].step(v.freq*p.ratio/v.sr))
				}
				return s
			},
		}
	}
}

// ringz is SuperCollider's Ringz: a resonator that rings for ring seconds.
type ringz struct {
	steps
	y1, y2 float64
}

func (r *ringz) run(x, hz, ring, sr float64) float64 {
	if r.due(hz, ring) {
		q := 0.0
		if ring != 0 {
			q = math.Exp(math.Log(0.001) / (ring * sr))
		}
		r.set([3]float64{0.5, 4 * q * q * math.Cos(2*math.Pi*math.Min(hz, sr*0.49)/sr) / (1 + q*q), -q * q})
	}
	y := x + r.now[1]*r.y1 + r.now[2]*r.y2
	out := 0.5 * (y - r.y2)
	r.y2, r.y1 = r.y1, y
	r.done()
	return out
}

// noises is the noise that noise: names now: pink, brown, white, clip or gray, each at its gain. Another is there from the
// next control block on.
func (v *Voice) noises(d float64, gains ...float64) func() float64 {
	which := v.jump("noise", d)
	made := [5]func(v *Voice) func() float64{pinkSrc, brownSrc, whiteSrc, clipSrc, graySrc}
	var have [5]func() float64
	pick := func() int {
		i := int(clamp(which.now, 0, 4))
		if have[i] == nil {
			have[i] = made[i](v)
		}
		return i
	}
	i := pick()
	was := which.now
	return func() float64 {
		if which.now != was {
			was, i = which.now, pick()
		}
		return gains[i] * have[i]()
	}
}

func newDarkAmbience(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(110)
	res := v.live("res", 0.7)
	up1, up2 := v.interval("detune1", 12), v.interval("detune2", 24)
	ring := v.jump("ring", 0.2)
	src := v.noises(0, 0.005, 0.002, 0.002, 0.001, 0.001)
	var rings [3]ringz
	room := ugens.NewGVerb(v.sr, clamp(math.Abs(o("room", 70)), 0.1, 299), o("reverb_time", 100), 0.5, 0.5, 15, 1, 0.7, 0.5)
	var f [2]scRLPF
	return &native{
		own: true, // its envelope is on what goes into the reverb, and on what comes out
		lr: func() (float64, float64) {
			x := src()
			x = 2*rings[0].run(x, v.freq, math.Max(ring.now, 0), v.sr) + rings[1].run(x, v.freq*up1(), math.Max(ring.now, 0), v.sr) + rings[2].run(x, v.freq*up2(), math.Max(ring.now, 0), v.sr)
			l, r := room.Run(v.envNow * x / 4)
			hz := cut.hz()
			return f[0].run(v.envNow*math.Tanh(l), hz, res.now, v.sr), f[1].run(v.envNow*math.Tanh(r), hz, res.now, v.sr)
		},
	}
}

func newHollow(v *Voice, o func(string, float64) float64) *native {
	cut := v.cutoff(90)
	res := v.live("res", 0.99)
	norm := v.jump("norm", 0)
	src := v.noises(1, 1, 0.4, 0.5, 0.2, 0.2)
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
				s += gain[k] * bp[k].run(x, math.Min(v.freq*mul[k], v.sr*0.49), res.now, v.sr)
			}
			y := lp.low(s, cut.hz(), v.sr)
			if norm.now != 0 {
				y = nz.run(y)
			}
			return 15 * env * y
		},
	}
}
