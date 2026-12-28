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
