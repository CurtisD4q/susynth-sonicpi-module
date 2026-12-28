package voices

import (
	"math"
	"testing"
)

// PinkNoise has the same energy in each octave. It is a sum of 17 numbers in the
// room of 16, so it leans 1/16 up, as SuperCollider's does; a voice takes that out.
func TestPinkNoise(t *testing.T) {
	const n = 1 << 21
	next := pinkSrc(&Voice{sr: 48000, rng: 12345})
	x := make([]float64, n)
	var sum float64
	for i := range x {
		x[i] = next()
		sum += x[i]
		if x[i] < -1 || x[i] > 1+2.0/16 {
			t.Fatalf("%g", x[i])
		}
	}
	if m := sum / n; math.Abs(m-1.0/16) > 0.01 {
		t.Errorf("leans %g, and not 1/16", m)
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for hz := 62.5; hz < 9000; hz *= 2 {
		var q scBPF
		var p float64
		for _, v := range x {
			y := q.run(v, hz, 0.5, 48000)
			p += y * y
		}
		db := 10 * math.Log10(p/n)
		lo, hi = min(lo, db), max(hi, db)
	}
	if hi-lo > 2 {
		t.Errorf("the octaves are %.1f dB apart", hi-lo)
	}
}
