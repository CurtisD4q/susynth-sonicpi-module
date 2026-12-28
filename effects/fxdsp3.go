package effects

import (
	"math"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// Effects driven by control-rate waves: slicer, wobble, panslicer, tremolo,
// and the compressor.

const krBlock = 64 // SuperCollider's control block, in samples

// ctlWave is the wave of Sonic Pi's slicer family: -1..1, held for each
// control block, starting where the options say.
type ctlWave struct {
	sr        float64
	phase     float64 // cycles, 0..1 for pulse/sine; the saw and triangle use their own scale
	tick      int
	started   bool
	rng       uint64
	coin      bool
	lastCycle int
	width     float64 // the pulse's, which is new only as a cycle begins
}

func newCtlWave(sr float64) *ctlWave { return &ctlWave{sr: sr, rng: 1} }

type waveOpts struct {
	phase, offset, width, probability, probPos float64
	wave, invert                               int
	seed                                       float64
}

func (w *ctlWave) rand01() float64 {
	w.rng ^= w.rng << 13
	w.rng ^= w.rng >> 7
	w.rng ^= w.rng << 17
	return float64(w.rng>>11) / (1 << 53)
}

// step advances n samples and returns the wave (-1..1) for them.
func (w *ctlWave) step(o waveOpts, n int) float64 {
	// the wave's own numbers are 32-bit floats: a cycle that is a whole number of control blocks
	// ends where Sonic Pi's does only if they are so here
	rate := float64(float32(1 / math.Max(o.phase, 1e-4)))
	step := func(cycles float64) float64 { return float64(float32(rate) * float32(cycles*float64(n)/w.sr)) }
	if !w.started {
		w.started = true
		w.rng = uint64(o.seed)*2654435761 + 88172645463325252
		// the oscillators' own starting phases, in their own units
		switch o.wave {
		case 0, 2:
			w.phase = 2*o.offset + 1
		case 1:
			w.phase, w.width = o.offset, o.width
		case 4:
			w.phase = o.offset + 0.5
		default:
			w.phase = (o.offset + 0.25) * 2 * math.Pi
		}
		w.lastCycle = -1
	}
	var v float64
	switch o.wave {
	case 0: // -1 * LFSaw
		v = -w.phase
		w.phase += step(2)
		w.phase = under(w.phase, 1)
	case 1: // LFPulse
		if w.phase >= 1 {
			w.phase -= math.Floor(w.phase)
			w.width = o.width
			if v = -1; w.width <= 0.5 { // the other side of it for a block at least
				v = 1
			}
		} else if v = -1; w.phase < w.width {
			v = 1
		}
		w.phase += step(1)
	case 2: // LFTri
		z := w.phase
		if z > 1 {
			z = 2 - z
		}
		v = z
		w.phase += step(4)
		if w.phase >= 3 {
			w.phase -= 4
		}
	case 4: // LFCub: a sine made of cubics, period 2
		q := w.phase
		if q > 1.5 {
			q -= 2
		} else if q > 0.5 {
			q = 1 - q
		}
		v = 3*q - 4*q*q*q
		w.phase += step(2)
		w.phase = under(w.phase, 2)
	default: // SinOsc
		v = math.Sin(w.phase)
		w.phase += 2 * math.Pi * rate * float64(n) / w.sr
	}
	if o.invert > 0 {
		v = -v
	}
	if o.probability > 0 {
		// Impulse.kr(rate) fires at the start of each cycle: a new coin
		c := int(w.tickTime(n) * rate)
		if c != w.lastCycle {
			w.lastCycle = c
			w.coin = w.rand01() < clamp(o.probability, 0, 1)
		}
		if !w.coin {
			v = linlin(clamp(o.probPos, 0, 1), 0, 1, -1, 1)
		}
	}
	return v
}

// under is a phase of a cycle of 2 brought under top, a whole number of
// cycles taken from it. One far out of any cycle, as an option can put it,
// is brought near first: 2 at a time it would not come.
func under(phase, top float64) float64 {
	if math.Abs(phase) > 1e6 {
		if phase = math.Mod(phase, 2); math.IsNaN(phase) {
			return 0
		}
	}
	for phase >= top {
		phase -= 2
	}
	return phase
}

func (w *ctlWave) tickTime(n int) float64 {
	t := float64(w.tick) / w.sr
	w.tick += n
	return t
}

// lagUD is Lag/LagUD at control rate.
type lagUD struct {
	y    float64
	init bool
}

func (l *lagUD) run(x, up, down, sr float64) float64 {
	if !l.init {
		l.init, l.y = true, x
		return x
	}
	t := down
	if x > l.y {
		t = up
	}
	if t <= 0 {
		l.y = x
		return x
	}
	b := math.Exp(math.Log(0.001) / (t * sr / krBlock))
	l.y = x + b*(l.y-x)
	return l.y
}

// ramp is a level that has a new value for each control block, and goes to it over the block.
type ramp struct {
	now, to, by float64
	on          bool
}

func (r *ramp) set(to float64) {
	if !r.on {
		r.on, r.to = true, to
	}
	r.now, r.by, r.to = r.to, (to-r.to)/krBlock, to
}

func (r *ramp) next() float64 {
	x := r.now
	r.now += r.by
	return x
}

func init() {
	type slicer struct {
		w   *ctlWave
		up  lagUD
		sm  lagUD
		amp ramp
		n   int
	}
	slicerDefaults := map[string]float64{"phase": 0.25, "amp_min": 0, "amp_max": 1, "pulse_width": 0.5,
		"smooth": 0, "smooth_up": 0, "smooth_down": 0, "probability": 0, "prob_pos": 0, "phase_offset": 0,
		"wave": 1, "invert_wave": 0, "seed": 0}
	opts := func(f *simpleFX) waveOpts {
		return waveOpts{phase: f.g("phase"), offset: f.g("phase_offset"), width: f.g("pulse_width"),
			probability: f.g("probability"), probPos: f.g("prob_pos"), wave: int(f.g("wave")), invert: int(f.g("invert_wave")), seed: f.g("seed")}
	}
	defFX("slicer", 1, slicerDefaults, func(sr float64) any { return &slicer{w: newCtlWave(sr)} },
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*slicer)
			for i := 0; i+1 < len(in); i += 2 {
				if s.n%krBlock == 0 {
					w := s.w.step(opts(f), krBlock)
					a := linlin(w, -1, 1, f.g("amp_min"), f.g("amp_max"))
					a = s.up.run(a, f.g("smooth_up"), f.g("smooth_down"), f.sr)
					s.amp.set(s.sm.run(a, f.g("smooth"), f.g("smooth"), f.sr))
				}
				s.n++
				a := float32(s.amp.next())
				out[i], out[i+1] = in[i]*a, in[i+1]*a
			}
		})

	type wobble struct {
		w  *ctlWave
		up lagUD
		sm lagUD
		hz float64
		n  int
		f  [2]movingFilter
	}
	wobbleDefaults := map[string]float64{"phase": 0.5, "cutoff_min": 60, "cutoff_max": 120, "res": 0.8,
		"pulse_width": 0.5, "filter": 0, "smooth": 0, "smooth_up": 0, "smooth_down": 0, "phase_offset": 0,
		"wave": 0, "invert_wave": 0, "probability": 0, "prob_pos": 0, "seed": 0}
	defFX("wobble", 1, wobbleDefaults, func(sr float64) any { return &wobble{w: newCtlWave(sr), hz: 1000} },
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*wobble)
			rq := linlin(f.g("res"), 1, 0, 0, 1)
			for i := 0; i+1 < len(in); i += 2 {
				if s.n%krBlock == 0 {
					w := s.w.step(opts(f), krBlock)
					lo, hi := midicps(f.g("cutoff_min")), midicps(f.g("cutoff_max"))
					hz := lo * math.Pow(hi/lo, (w+1)/2) // lin-exp
					hz = s.up.run(hz, f.g("smooth_up"), f.g("smooth_down"), f.sr)
					s.hz = s.sm.run(hz, f.g("smooth"), f.g("smooth"), f.sr)
					for ch := range s.f {
						s.f[ch].move(s.hz, rq, f.sr, f.g("filter") > 0)
					}
				}
				s.n++
				for ch := 0; ch < 2; ch++ {
					out[i+ch] = float32(s.f[ch].run(float64(in[i+ch])))
				}
			}
		})

	type panslicer struct {
		w   *ctlWave
		up  lagUD
		sm  lagUD
		amp [2]ramp // of the two sides
		n   int
	}
	panDefaults := map[string]float64{"phase": 0.25, "pan_min": -1, "pan_max": 1, "pulse_width": 0.5,
		"smooth": 0, "smooth_up": 0, "smooth_down": 0, "probability": 0, "prob_pos": 0, "phase_offset": 0,
		"wave": 1, "invert_wave": 0, "seed": 0, "amp": 1}
	defFX("panslicer", 1, panDefaults, func(sr float64) any { return &panslicer{w: newCtlWave(sr)} },
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*panslicer)
			for i := 0; i+1 < len(in); i += 2 {
				if s.n%krBlock == 0 {
					w := s.w.step(opts(f), krBlock)
					p := linlin(w, -1, 1, clamp(f.g("pan_min"), -1, 1), clamp(f.g("pan_max"), -1, 1))
					p = s.up.run(p, f.g("smooth_up"), f.g("smooth_down"), f.sr)
					l, r := balance2(1, 1, s.sm.run(p, f.g("smooth"), f.g("smooth"), f.sr))
					s.amp[0].set(l)
					s.amp[1].set(r)
				}
				s.n++
				out[i], out[i+1] = in[i]*float32(s.amp[0].next()), in[i+1]*float32(s.amp[1].next())
			}
		})

	type trem struct {
		w    *ctlWave
		n    int
		gain ramp
	}
	defFX("tremolo", 1, map[string]float64{"phase": 4, "phase_offset": 0, "wave": 2, "invert_wave": 0, "pulse_width": 0.5, "depth": 0.5},
		func(sr float64) any { return &trem{w: newCtlWave(sr)} },
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*trem)
			for i := 0; i+1 < len(in); i += 2 {
				if s.n%krBlock == 0 {
					wo := opts(f)
					wo.invert = 0
					w := s.w.step(wo, krBlock) // -1..1 as the other slicers
					// Sonic Pi's tremolo maps each wave to 0..1, then (a quirk of its
					// definition) once more through (x+1)/2
					c0 := (w + 1) / 2
					if wo.wave == 0 {
						c0 = (1 - w) / 2
					}
					c := (c0 + 1) / 2
					if f.g("invert_wave") > 0 {
						c = 1 - c
					}
					s.gain.set(1 - c*f.g("depth"))
				}
				s.n++
				g := float32(s.gain.next())
				out[i], out[i+1] = in[i]*g, in[i+1]*g
			}
		})

	defFX("compressor", 1, map[string]float64{"threshold": 0.2, "clamp_time": 0.01, "slope_above": 0.5, "slope_below": 1, "relax_time": 0.01},
		func(float64) any { return &compander{} },
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*compander)
			// with a sidechain it is the other sound's level that sets the gain
			heard := in
			if len(f.key) >= len(in) {
				heard = f.key
			}
			for i := 0; i+1 < len(in); i += 2 {
				l, r := s.next(f, (float64(heard[i])+float64(heard[i+1]))/2, in[i], in[i+1])
				out[i], out[i+1] = l, r
			}
		})
}

// compander is SuperCollider's Compander for the two sides of a sound, which one
// control sets. It goes by control blocks: it follows the control through a whole
// block, and only then plays that block, with a gain that goes straight to what the
// block's end asks for. So its sound is a block late (latency), and what is heard of a
// loud beginning is held down from its own first block on.
type compander struct {
	block   [krBlock][2]float32 // what is to be played, then what comes after it
	pos     int
	max     float64 // the control's level
	gain    float64
	slope   float64
	most    float64 // the most gain for this block
	started bool
}

func (s *compander) latency() int { return krBlock }

func (s *compander) next(f *simpleFX, control float64, l, r float32) (float32, float32) {
	coef := func(t float64) float64 {
		if t <= 0 {
			return 0
		}
		return math.Exp(math.Log(0.1) / (t * f.sr)) // 20 dB in the time asked
	}
	follow := func() {
		x := math.Abs(control)
		if x < s.max {
			s.max = x + (s.max-x)*coef(f.g("relax_time"))
		} else {
			s.max = x + (s.max-x)*coef(f.g("clamp_time"))
		}
	}
	if !s.started { // SuperCollider makes a sample as it starts, and begins again
		s.started = true
		follow()
		s.gain, s.most = s.wanted(f)/krBlock, math.Inf(1)
	}
	follow()
	was := s.block[s.pos]
	s.block[s.pos] = [2]float32{l, r}
	g := min(s.gain, s.most)
	x, y := float32(float64(was[0])*g), float32(float64(was[1])*g)
	s.gain += s.slope
	if s.pos++; s.pos == krBlock {
		s.pos = 0
		w := s.wanted(f)
		s.slope = (w - s.gain) / krBlock
		// The gain that slope_below under 1 gives to what is all but silent goes to the
		// millions. In SuperCollider it is still there as the next sound begins, and lets
		// a burst through. Here it is held to what the block itself asks for, and a gain
		// that is to fall is at once no more than the new one, or 1.
		var peak float64
		for _, x := range s.block {
			peak = max(peak, math.Abs(float64(x[0])), math.Abs(float64(x[1])))
		}
		s.most = ugens.CompanderMost(peak, f.g("threshold"), f.g("slope_below"), f.g("slope_above"))
		if w < s.gain {
			s.most = min(s.most, max(1, w))
		}
	}
	return x, y
}

// wanted is the gain for the control's level now.
func (s *compander) wanted(f *simpleFX) float64 {
	return ugens.CompanderGain(s.max, f.g("threshold"), f.g("slope_below"), f.g("slope_above"))
}

// movingFilter is SuperCollider's RLPF, or its RHPF, whose cutoff is moved at each control
// block: over the block its coefficients go from what they were to the new
// ones, in steps of three samples. A cutoff that jumps does not click then as one that
// is there at once.
type movingFilter struct {
	freq, rq   float64
	high, on   bool
	a0, b1, b2 float64
	da, d1, d2 float64 // what is added every third sample
	to         [3]float64
	n          int
	y1, y2     float64
	x1, x2     float64
	loud       float64 // how loud it goes in
}

// move gives it a new cutoff, in Hz, for the control block that begins.
func (f *movingFilter) move(freq, rq, sr float64, high bool) {
	if f.on && high != f.high { // a filter each: the other has not heard what came before
		*f = movingFilter{}
	}
	const steps = krBlock / 3
	if f.on && f.n > 0 {
		f.a0, f.b1, f.b2 = f.to[0], f.to[1], f.to[2]
	}
	f.n, f.da, f.d1, f.d2 = 0, 0, 0, 0
	if f.on && freq == f.freq && rq == f.rq {
		return
	}
	f.freq, f.rq, f.high = freq, rq, high
	pf := math.Min(freq, sr*0.49) * 2 * math.Pi / sr
	d := math.Tan(pf * math.Max(0.001, rq) * 0.5)
	c := (1 - d) / (1 + d)
	b1, sign := (1+c)*math.Cos(pf), -1.0
	if high {
		sign = 1
	}
	f.to = [3]float64{(1 + c + sign*b1) * 0.25, b1, -c}
	if !f.on {
		f.on = true
		f.a0, f.b1, f.b2 = f.to[0], f.to[1], f.to[2]
		return
	}
	f.da, f.d1, f.d2 = (f.to[0]-f.a0)/steps, (f.to[1]-f.b1)/steps, (f.to[2]-f.b2)/steps
}

func (f *movingFilter) run(x float64) (y float64) {
	if f.high {
		// Kept as what went in and came out, and not as SuperCollider keeps it: the sum that it
		// keeps is hundreds of times the sound where the cutoff is low, and is let out as a
		// burst when the cutoff jumps. Where the cutoff stands still the two are the same.
		y = f.a0*(x-2*f.x1+f.x2) + f.b1*f.y1 + f.b2*f.y2
		f.x2, f.x1, f.y2, f.y1 = f.x1, x, f.y1, y
	} else {
		y0 := f.a0*x + f.b1*f.y1 + f.b2*f.y2
		y = y0 + 2*f.y1 + f.y2
		f.y2, f.y1 = f.y1, y0
	}
	// A cutoff that goes up and down many times a second feeds the filter, and with much resonance the sound grows without
	// end. No sound is let over what the filter makes of one that stands still, at its loudest: twice what went in, over rq.
	f.loud = max(f.loud*0.9999, math.Abs(x))
	if most := 2 * f.loud / min(max(f.rq, 0.001), 1); !(math.Abs(y) <= most) {
		less := most / math.Abs(y)
		if !(less > 0) { // so far that it is no number
			f.x1, f.x2, f.y1, f.y2 = 0, 0, 0, 0
			return 0
		}
		f.y1, f.y2, y = f.y1*less, f.y2*less, y*less
	}
	if f.n++; f.n%3 == 0 {
		f.a0, f.b1, f.b2 = f.a0+f.da, f.b1+f.d1, f.b2+f.d2
	}
	return y
}
