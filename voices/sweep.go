package voices

import "math"

// sweep is what moves the note of the synths that begin with mod_: between the
// note itself and mod_range: semitones over it. It is SuperCollider's LFSaw, LFPulse, LFTri or SinOsc at
// control rate, and by its sums: the step for a control block is a 32-bit float, so that a wave whose
// half is a whole number of blocks turns a block sooner or later as SuperCollider's does.
// All four go on side by side, as in Sonic Pi, so that another mod_wave: is where it would have been.
type sweep struct {
	rng, width, length *live // length is of a period, in seconds
	wave, invert       *live
	block              float64 // in seconds
	saw, pulse, duty   float64
	tri                float64
	sine               int32
}

// sineCycle is a period of the sine's angle.
const sineCycle = blitSize * 65536

// newSweep reads mod_range:, mod_phase: (seconds) and the rest.
func newSweep(v *Voice, o func(string, float64) float64) *sweep {
	m := &sweep{rng: v.live("mod_range", 5), width: v.live("mod_pulse_width", 0.5), length: v.live("mod_phase", 0.25),
		wave: v.jump("mod_wave", 1), invert: v.jump("mod_invert_wave", 0), block: blockLen / v.sr}
	off := o("mod_phase_offset", 0)
	m.saw, m.pulse, m.duty = 2*off+1, off, m.width.now
	m.tri = math.Mod(math.Mod(2*off+1, 4)+4, 4)
	m.sine = int32(int64(math.Mod(off+0.25, 1) * sineCycle))
	return m
}

// next is how far over the note it is for the next control block, in semitones.
func (m *sweep) next() float64 {
	hz := 1 / max(float32(m.length.now), 1e-3)
	saw := -m.saw // falling
	if m.saw += float64(hz * float32(2*m.block)); m.saw >= 1 {
		m.saw -= 2
	}
	tri := m.tri // from the top. Its offset counts half as much, as Sonic Pi has it
	if tri > 1 {
		tri = 2 - tri
	}
	if m.tri += float64(hz * float32(4*m.block)); m.tri >= 3 {
		m.tri -= 4
	}
	table, _ := blitTables()
	sine := float64(table.at(m.sine)) // from the top
	m.sine += int32(int64(float64(hz) * m.block * sineCycle))
	pulse := -1.0     // from the top
	if m.pulse >= 1 { // the other side of it for a block at least
		m.pulse--
		if m.duty = m.width.now; m.duty <= 0.5 {
			pulse = 1
		}
	} else if m.pulse < m.duty {
		pulse = 1
	}
	m.pulse += float64(hz * float32(m.block))

	c := pulse
	switch int(m.wave.now) {
	case 0:
		c = saw
	case 2:
		c = tri
	case 3:
		c = sine
	}
	if m.invert.now > 0 {
		c = -c
	}
	return (c + 1) / 2 * m.rng.now
}
