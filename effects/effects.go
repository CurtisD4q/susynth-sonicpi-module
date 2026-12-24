// Package effects is the effects susynth had built in, ported from Sonic
// Pi's: reverb, echo, distortion, the filters and the rest. Source is
// them as susynth asks for effects (kit/fx).
package effects

import "math"

// Source is the effects, as susynth's engine or an effects helper asks
// for them.
var Source = Effects{}

// midicps is a MIDI note's frequency in Hz.
func midicps(m float64) float64 { return 440 * math.Pow(2, (m-69)/12) }

// besselI0 is the modified Bessel function of the first kind, order 0:
// the Kaiser window of the oversampler's filters is made with it.
func besselI0(x float64) float64 {
	sum, term := 1.0, 1.0
	for k := 1; k < 64; k++ {
		term *= (x / 2) / float64(k)
		sum += term * term
		if term*term < sum*1e-17 {
			break
		}
	}
	return sum
}
