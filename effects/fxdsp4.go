package effects

import (
	"math"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// Octaver, flanger, whammy, ixi_techno.

// delayC is a delay line read with cubic interpolation (SuperCollider's
// DelayC and AllpassC).
type delayC struct {
	buf []float64
	w   int
	n   int // how many have gone in (through)
}

func newDelayC(maxSec, sr float64) *delayC {
	return &delayC{buf: ugens.Line(delayLen(maxSec, sr))}
}

func freeLines(d [2]*delayC) {
	for _, l := range d {
		if l != nil {
			ugens.Free(l.buf)
			l.buf = nil
		}
	}
}

// delayLen is how many samples a delayC of maxSec seconds keeps.
func delayLen(maxSec, sr float64) int {
	n := 1
	for float64(n) < maxSec*sr+4 {
		n <<= 1
	}
	return n
}

func (d *delayC) at(k int) float64 { return d.buf[(k+len(d.buf)*4)&(len(d.buf)-1)] }

// read gives the sound dsamp samples back (before this sample is written).
func (d *delayC) read(dsamp float64) float64 {
	dsamp = clamp(dsamp, 1, float64(len(d.buf)-3))
	p := float64(d.w) - dsamp
	i := int(math.Floor(p))
	f := p - float64(i)
	x0, x1, x2, x3 := d.at(i-1), d.at(i), d.at(i+1), d.at(i+2)
	c1 := 0.5 * (x2 - x0)
	c2 := x0 - 2.5*x1 + 2*x2 - 0.5*x3
	c3 := 0.5*(x3-x0) + 1.5*(x1-x2)
	return ((c3*f+c2)*f+c1)*f + x1
}

func (d *delayC) write(x float64) {
	d.buf[d.w&(len(d.buf)-1)] = x
	d.w = (d.w + 1) & (len(d.buf) - 1)
}

// through writes a sample and gives the sound dsamp samples back, as DelayC does: no less than 2, and no more than the
// line is long. At its longest the line has come round, and the sound is not late at all.
func (d *delayC) through(x, dsamp float64) (y float64) {
	n := len(d.buf)
	d.buf[d.w] = x
	d.n++
	if dsamp = clamp(dsamp, 2, float64(n)); float64(d.n) > dsamp { // else nothing had gone in yet
		p := float64(d.w) - dsamp
		i := int(math.Floor(p))
		f := p - float64(i)
		x0, x1, x2, x3 := d.at(i-1), d.at(i), d.at(i+1), d.at(i+2)
		c1 := 0.5 * (x2 - x0)
		c2 := x0 - 2.5*x1 + 2*x2 - 0.5*x3
		c3 := 0.5*(x3-x0) + 1.5*(x1-x2)
		y = ((c3*f+c2)*f+c1)*f + x1
	}
	d.w = (d.w + 1) & (n - 1)
	return y
}

// whammyLen is how many samples a whammy's line has: a power of two, with room for a control block more, and 20 seconds
// at the most.
func whammyLen(sr, most float64) int {
	n := 1
	for float64(n) < math.Ceil(min(delaySeconds(most, 0), 20)*sr+1)+krBlock {
		n <<= 1
	}
	return n
}

func whammyHolds(sr, most float64) int64 { return 2 * 8 * int64(whammyLen(sr, most)) }

// lowThatEnds is SuperCollider's LPF at a cutoff that stands still, to its end: at each control block what is under a million
// millionth of a thousandth in it is made nothing. The octaver counts how often its sound goes up through 0, and which of two
// waves it lets through after a silence is by how often the filter's last ring did.
type lowThatEnds struct {
	a0, b1, b2, y1, y2 float64
	n                  int
}

func (l *lowThatEnds) run(x, freq, sr float64) float64 {
	if l.n%krBlock == 0 {
		if l.n == 0 {
			c := 1 / math.Tan(math.Min(freq, sr*0.49)*math.Pi/sr)
			l.a0 = 1 / (1 + math.Sqrt2*c + c*c)
			l.b1, l.b2 = -2*(1-c*c)*l.a0, -(1-math.Sqrt2*c+c*c)*l.a0
		}
		for _, y := range []*float64{&l.y1, &l.y2} {
			if !(math.Abs(*y) > 1e-15 && math.Abs(*y) < 1e15) {
				*y = 0
			}
		}
	}
	l.n++
	y0 := x + l.b1*l.y1 + l.b2*l.y2
	y := float32(l.a0 * (y0 + 2*l.y1 + l.y2))
	l.y2, l.y1 = l.y1, y0
	return float64(y)
}

func init() {
	type octaver struct {
		lp          [2]lowThatEnds
		dc          [2]leakDC
		sub, subsb  [2]float64
		prev, prev2 [2]float64
	}
	defFX("octaver", 1, map[string]float64{"super_amp": 1, "sub_amp": 1, "subsub_amp": 1},
		func(float64) any {
			return &octaver{dc: [2]leakDC{{coef: 0.995}, {coef: 0.995}}}
		},
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*octaver)
			stereo(out, in, func(ch int, x float64) float64 {
				lp := s.lp[ch].run(x, 440, f.sr)
				super := 2 * s.dc[ch].run(math.Abs(lp))
				if lp > 0 && s.prev[ch] <= 0 { // ToggleFF flips on a rising trigger
					s.sub[ch] = 1 - s.sub[ch]
				}
				s.prev[ch] = lp
				if s.sub[ch] > 0 && s.prev2[ch] <= 0 {
					s.subsb[ch] = 1 - s.subsb[ch]
				}
				s.prev2[ch] = s.sub[ch]
				return super*f.g("super_amp") + lp*s.sub[ch]*f.g("sub_amp") + lp*s.subsb[ch]*f.g("subsub_amp")
			})
		})

	type ixi struct {
		phase, hz float64
		n         int
		f         [2]movingFilter
	}
	defFX("ixi_techno", 1, map[string]float64{"phase": 4, "phase_offset": 0, "cutoff_min": 60, "cutoff_max": 120, "res": 0.8},
		func(float64) any { return &ixi{} },
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*ixi)
			rq := linlin(f.g("res"), 1, 0, 0, 1)
			if s.n == 0 {
				s.phase = (f.g("phase_offset") - 0.25) * 2 * math.Pi
			}
			for i := 0; i+1 < len(in); i += 2 {
				if s.n%krBlock == 0 {
					w := math.Sin(s.phase)
					lo, hi := midicps(f.g("cutoff_min")), midicps(f.g("cutoff_max"))
					s.hz = lo * math.Pow(hi/lo, (w+1)/2)
					s.phase += 2 * math.Pi * krBlock / f.sr / math.Max(f.g("phase"), 1e-4)
					for ch := range s.f {
						s.f[ch].move(s.hz, rq, f.sr, false)
					}
				}
				s.n++
				for ch := 0; ch < 2; ch++ {
					out[i+ch] = float32(s.f[ch].run(float64(in[i+ch])))
				}
			}
		})

	defFX("flanger", 1, map[string]float64{"phase": 4, "phase_offset": 0, "wave": 4, "invert_wave": 0, "stereo_invert_wave": 0,
		"pulse_width": 0.5, "delay": 5, "max_delay": 20, "depth": 5, "feedback": 0, "decay": 2, "invert_flange": 0},
		func(sr float64) any {
			s := &flangerLines{w: newCtlWave(sr)}
			for i := 0; i < 2; i++ {
				s.d[i] = newDelayC(0.2, sr) // room for max_delay
				s.lim[i] = newNormalizer(1, 0.01, sr)
				s.lim[i].limit = true
			}
			return s
		},
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*flangerLines)
			fb := clamp(f.g("feedback"), 0, 1)
			for i := 0; i+1 < len(in); i += 2 {
				if s.n%krBlock == 0 {
					wo := waveOpts{phase: f.g("phase"), offset: f.g("phase_offset"), width: f.g("pulse_width"), wave: int(f.g("wave"))}
					w := s.w.step(wo, krBlock)
					c := (w + 1) / 2
					if f.g("invert_wave") > 0 {
						c = 1 - c
					}
					cl := c
					if f.g("stereo_invert_wave") > 0 {
						cl = 1 - c
					}
					for ch, cw := range [2]float64{cl, c} {
						// AllpassC: its delay is never less than 2 samples, and its feedback, which makes the
						// tail last decay seconds, is that of the delay that was asked for. Both go to their next over the block
						t, dec := math.Max(cw*f.g("depth")/1000+f.g("delay")/1000, 0), f.g("decay")/1000
						g := 0.0
						if dec != 0 && t != 0 {
							g = math.Copysign(math.Pow(0.001, t/math.Abs(dec)), dec)
						}
						s.samples[ch].set(math.Max(t*f.sr, 2))
						s.back[ch].set(g)
					}
				}
				s.n++
				mul := 1.0
				if f.g("invert_flange") > 0 {
					mul = -1
				}
				for ch := 0; ch < 2; ch++ {
					x := float64(in[i+ch])
					li := (s.n - 1) % krBlock
					fbk := s.lim[ch].run(s.local[ch][li]*fb) + (1-fb)*x
					s.samples[ch].next()
					s.back[ch].next()
					dl, g := s.samples[ch].now, s.back[ch].now // as they are one sample on
					v := s.d[ch].read(dl)
					wr := fbk + g*v
					y := v - g*wr
					s.d[ch].write(wr)
					wet := x + mul*y
					s.local[ch][li] = wet
					out[i+ch] = float32(wet)
				}
			}
		})

	defFX("whammy", 1, map[string]float64{"transpose": 12, "deltime": 0.05, "max_delay_time": 1, "grainsize": 0.075, "pre_amp": 1},
		func(sr float64) any {
			return &whammyLines{dc: [2]leakDC{{coef: 0.995}, {coef: 0.995}}}
		},
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*whammyLines)
			// the delay is as long as max_delay_time asks for as Sonic Pi's starts; a set here can change it, and it begins anew
			if m := f.g("max_delay_time"); s.d[0] == nil || m != s.most && f.mem.resize("whammy", whammyHolds(f.sr, m)) {
				s.most = m
				for i := range s.d {
					s.d[i] = &delayC{buf: ugens.Line(whammyLen(f.sr, m))}
				}
			}
			gs := math.Max(f.g("grainsize"), 0.001)
			// The grains run at the interval's ratio / grainsize, by Sonic Pi's design. A delay
			// that shortens by grainsize that often raises the pitch to 1 + ratio times
			// what it was: transpose: 12 is not an octave, but three times the pitch, and
			// there is no transpose: that leaves it alone
			ratio := math.Pow(2, clamp(f.g("transpose"), -120, 120)/12) // ten octaves are more than are heard
			gf := ratio / gs
			pre := f.g("pre_amp")
			pre *= pre // Sonic Pi's design has it twice
			for i := 0; i+1 < len(in); i += 2 {
				// LFSaw(gf, 1.0) for the left, LFSaw(gf, 0.0) for the right; SinOsc windows at -pi/2 and +pi/2
				for ch := 0; ch < 2; ch++ {
					var saw, win float64
					if ch == 0 {
						saw = s.p1 + 1
						if saw >= 1 {
							saw -= 2
						}
						win = math.Sin(s.p2 - math.Pi/2)
					} else {
						saw = s.p1
						win = math.Sin(s.p2 + math.Pi/2)
					}
					dt := saw*(-gs/2) + f.g("deltime")
					v := s.d[ch].through(float64(in[i+ch])*pre, dt*f.sr)
					out[i+ch] = float32(s.dc[ch].run(v * (win + 1) / 2))
				}
				s.p1 += 2 * gf / f.sr
				for s.p1 >= 1 {
					s.p1 -= 2
				}
				for s.p1 < -1 {
					s.p1 += 2
				}
				s.p2 += 2 * math.Pi * gf / f.sr
			}
		})
}

// whammyLines is what a whammy keeps.
type whammyLines struct {
	most   float64 // the max_delay_time it was made for
	d      [2]*delayC
	dc     [2]leakDC
	p1, p2 float64
}

// free lets its delay lines be used again.
func (s *whammyLines) free() {
	freeLines(s.d)
}

// flangerLines is what a flanger keeps.
type flangerLines struct {
	w       *ctlWave
	d       [2]*delayC
	lim     [2]*normalizer
	local   [2][krBlock]float64 // LocalIn: what the effect made a control block ago
	samples [2]ramp             // the delay
	back    [2]ramp             // and the feedback
	n       int
}

// free lets its delay lines be used again.
func (s *flangerLines) free() {
	freeLines(s.d)
}
