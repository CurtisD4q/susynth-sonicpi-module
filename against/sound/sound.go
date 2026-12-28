// Package sound says how far one sound is from another, for the tests that hold this module to
// Sonic Pi.
package sound

import "math"

// Rate is the frames in a second.
const Rate = 48000

// Apart is how far a sound is from another, in dB against that other: -20 is a tenth.
func Apart(is, want [][2]float32) float64 {
	var d, w float64
	for i := range min(len(is), len(want)) {
		for ch := range 2 {
			a, b := float64(is[i][ch]), float64(want[i][ch])
			d, w = d+(a-b)*(a-b), w+b*b
		}
	}
	return 10 * math.Log10((d+1e-30)/(w+1e-30))
}

// Levels is how loud each tenth of a second is, left and right, in dB, and no less than Quiet.
func Levels(x [][2]float32) (out []float64) {
	const n = Rate / 10
	for i := 0; i+n <= len(x); i += n {
		for ch := range 2 {
			var p float64
			for _, f := range x[i : i+n] {
				p += float64(f[ch]) * float64(f[ch])
			}
			out = append(out, math.Max(Quiet, 10*math.Log10(p/n+1e-30)))
		}
	}
	return out
}

// Quiet is the least that Levels says.
const Quiet = -60.0
