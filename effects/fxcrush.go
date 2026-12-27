package effects

import "math"

// bitcrusher is written from the plain maths of the effect, and follows no
// other program's code:
//
//	hold    a sample is kept for N = sr / sample_rate frames, then the next
//	        is taken. N need not be whole: sample k is taken at the first
//	        frame at or after k*N.
//	round   what is kept is rounded to the nearest whole number of steps. A
//	        number of B bits has 2^B steps over the range from -1 to 1, so
//	        one step is 2 / 2^B.
//	filter  with a cutoff above 0 (a note), a low-pass after them: the
//	        two-pole Butterworth, 1 / (s² + √2 s + 1), taken over to samples
//	        by the bilinear transform.
//
// The folded-back frequencies that holding makes are the effect itself, so
// nothing is done against them. It delays nothing.
type bitcrusher struct {
	left float64    // frames until the next sample is taken
	kept [2]float64 // the sample that is held, rounded
	low  [2]lowpass2
}

func init() {
	defFX("bitcrusher", 1, map[string]float64{"sample_rate": 10000, "bits": 8, "cutoff": 0},
		func(float64) any { return &bitcrusher{} },
		func(f *simpleFX, out, in []float32) {
			b := f.st.(*bitcrusher)
			hold := f.sr / math.Max(1, f.g("sample_rate"))
			if !(hold > 1) { // a rate above the sound's own holds nothing
				hold = 1
			}
			step := 0.0 // no rounding: 32 bits are more than a sample here has
			if bits := f.g("bits"); bits < 32 {
				step = 2 / math.Pow(2, math.Max(1, bits))
			}
			cutoff := f.g("cutoff")
			if cutoff > 0 {
				hz := math.Min(midicps(cutoff), 0.49*f.sr)
				b.low[0].set(hz, f.sr)
				b.low[1].set(hz, f.sr)
			}
			b.left = math.Min(b.left, hold) // a higher rate is heard at once
			for i := 0; i+1 < len(in); i += 2 {
				take := b.left < 1e-6 // not 0: what is left is a sum, and near a whole frame it is out by a hair
				if take {
					b.left += hold
				}
				b.left--
				for ch := range b.kept {
					if take {
						b.kept[ch] = float64(in[i+ch])
						if step > 0 {
							b.kept[ch] = step * math.Round(b.kept[ch]/step)
						}
					}
					y := b.kept[ch]
					if cutoff > 0 {
						y = b.low[ch].run(y)
					}
					out[i+ch] = float32(y)
				}
			}
		})
}

// lowpass2 is a two-pole Butterworth low-pass.
type lowpass2 struct {
	b, a1, a2      float64
	x1, x2, y1, y2 float64
}

// set puts its corner at hz. With k = tan(π hz / sr), the bilinear transform
// turns 1 / (s² + √2 s + 1) into
//
//	k² (1 + 2z⁻¹ + z⁻²) / ((1 + √2 k + k²) + 2(k² - 1) z⁻¹ + (1 - √2 k + k²) z⁻²)
func (l *lowpass2) set(hz, sr float64) {
	k := math.Tan(math.Pi * hz / sr)
	over := 1 + math.Sqrt2*k + k*k
	l.b = k * k / over
	l.a1 = 2 * (k*k - 1) / over
	l.a2 = (1 - math.Sqrt2*k + k*k) / over
}

func (l *lowpass2) run(x float64) float64 {
	y := l.b*(x+2*l.x1+l.x2) - l.a1*l.y1 - l.a2*l.y2
	l.x2, l.x1 = l.x1, x
	l.y2, l.y1 = l.y1, y
	return y
}
