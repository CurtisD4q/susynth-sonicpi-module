package voices

import "math"

// sweep is what moves the note of the synths that begin with mod_: between the
// note itself and rng semitones over it. It is SuperCollider's LFSaw, LFPulse, LFTri or SinOsc at
// control rate, and by its sums: the step for a control block is a 32-bit float, so that a wave whose
// half is a whole number of blocks turns a block sooner or later as SuperCollider's does.
type sweep struct {
	rng, width float64
	wave       int
	invert     bool
	phase      float64
	step       float64
	duty       float64
	angle      int32
	turn       int32
}

// newSweep reads mod_range:, mod_phase: (seconds) and the rest.
func newSweep(sr float64, o func(string, float64) float64) *sweep {
	m := &sweep{rng: o("mod_range", 5), width: o("mod_pulse_width", 0.5), wave: int(o("mod_wave", 1)), invert: o("mod_invert_wave", 0) > 0}
	hz := float32(1 / math.Max(o("mod_phase", 0.25), 1e-3))
	block, off := blockLen/sr, o("mod_phase_offset", 0)
	switch m.wave {
	case 0:
		m.phase, m.step = 2*off+1, float64(hz*float32(2*block))
	case 2:
		m.phase, m.step = math.Mod(math.Mod(2*off+1, 4)+4, 4), float64(hz*float32(4*block))
	case 3:
		const cycle = blitSize * 65536
		m.angle, m.turn = int32(int64(math.Mod(off+0.25, 1)*cycle)), int32(int64(float64(hz)*block*cycle))
	default:
		m.phase, m.step, m.duty = off, float64(hz*float32(block)), m.width
	}
	return m
}

// next is how far over the note it is for the next control block, in semitones.
func (m *sweep) next() float64 {
	var c float64 // -1..1
	switch m.wave {
	case 0: // a saw, falling
		c = -m.phase
		if m.phase += m.step; m.phase >= 1 {
			m.phase -= 2
		}
	case 2: // a triangle, from the top. Its offset counts half as much, as Sonic Pi has it
		if c = m.phase; c > 1 {
			c = 2 - c
		}
		if m.phase += m.step; m.phase >= 3 {
			m.phase -= 4
		}
	case 3: // a sine, from the top
		sine, _ := blitTables()
		c = float64(sine.at(m.angle))
		m.angle += m.turn
	default: // a pulse, from the top
		c = -1
		if m.phase >= 1 { // the other side of it for a block at least
			m.phase--
			if m.duty = m.width; m.duty <= 0.5 {
				c = 1
			}
		} else if m.phase < m.duty {
			c = 1
		}
		m.phase += m.step
	}
	if m.invert {
		c = -c
	}
	return (c + 1) / 2 * m.rng
}
