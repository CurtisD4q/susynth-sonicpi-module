package voices

import "math"

// sweep is what moves the note of the synths that begin with mod_: between the
// note itself and rng semitones over it.
type sweep struct {
	rng, period, off, width float64
	wave                    int
	invert                  bool
}

// newSweep reads mod_range:, mod_phase: (seconds) and the rest.
func newSweep(o func(string, float64) float64) *sweep {
	return &sweep{rng: o("mod_range", 5), period: math.Max(o("mod_phase", 0.25), 1e-3), off: o("mod_phase_offset", 0),
		width: o("mod_pulse_width", 0.5), wave: int(o("mod_wave", 1)), invert: o("mod_invert_wave", 0) > 0}
}

// semis is how far over the note it is t seconds in.
func (m *sweep) semis(t float64) float64 {
	x := t/m.period + m.off
	if m.wave == 2 { // its offset counts half as much, as Sonic Pi has it
		x = t/m.period + m.off/2
	}
	x -= math.Floor(x)
	var c float64 // -1..1
	switch m.wave {
	case 0: // a saw, falling
		c = 1 - 2*x
	case 2: // a triangle, from the top
		c = 4*math.Abs(x-0.5) - 1
	case 3: // a sine, from the top
		c = math.Cos(2 * math.Pi * x)
	default: // a pulse, from the top
		c = -1
		if x < m.width {
			c = 1
		}
	}
	if m.invert {
		c = -c
	}
	return (c + 1) / 2 * m.rng
}
