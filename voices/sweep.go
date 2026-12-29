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
	saw                float64
	pulse              slowPulse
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
	m.saw, m.pulse = 2*off+1, slowPulse{off, m.width.now}
	m.tri = math.Mod(math.Mod(2*off+1, 4)+4, 4)
	m.sine = int32(int64(math.Mod(off+0.25, 1) * sineCycle))
	return m
}

// slowPulse is LFPulse at control rate, from the top: 1, and -1 once it is width of a period on. Another width is taken as the
// next period begins.
type slowPulse struct{ at, width float64 }

func (p *slowPulse) next(hz float32, width, block float64) float64 {
	y := -1.0
	if p.at >= 1 { // the other side of it for a block at least
		p.at--
		if p.width = width; width <= 0.5 {
			y = 1
		}
	} else if p.at < p.width {
		y = 1
	}
	p.at += float64(hz * float32(block))
	return y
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
	pulse := m.pulse.next(hz, m.width.now, m.block)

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
