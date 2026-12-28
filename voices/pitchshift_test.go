package voices

import (
	"math"
	"testing"
)

// The pitch goes to its ratio: a sine comes out at ratio times its frequency, by where it is loudest.
// (Each grain begins at a phase of its own, so a tone is spread by a little.)
func TestPitchShift(t *testing.T) {
	const sr, hz = 48000, 400.0
	for _, ratio := range []float64{0.5, 1, 1.5, 2, 4} {
		p := newPitchShift(0.2, sr, 1)
		p.set(ratio, 0, 0)
		var x []float64
		for i := range 3 * sr {
			y := p.run(math.Sin(2 * math.Pi * hz * float64(i) / sr))
			if i >= sr {
				x = append(x, y)
			}
		}
		best, at := 0.0, 0.0
		for f := 100.0; f < 2000; f += 2.5 {
			var re, im float64
			for i, v := range x[:sr] {
				a := 2 * math.Pi * f * float64(i) / sr
				re, im = re+v*math.Cos(a), im+v*math.Sin(a)
			}
			if m := math.Hypot(re, im); m > best {
				best, at = m, f
			}
		}
		if math.Abs(at-ratio*hz) > 10 {
			t.Errorf("a ratio of %g puts %g Hz at %g", ratio, hz, at)
		}
	}
}
