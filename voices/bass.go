package voices

// Bass is what Sonic Pi's main mixer does to the lowest sounds, for a pair of channels: a
// high-pass at MIDI note 22 (29 Hz), LeakDC at its 0.995 and a high-pass at 10 Hz, in that
// order, each SuperCollider's (sonic-pi-mixer, in etc/synthdefs/designs/supercollider/mixer.scd
// at 68a38d0; THIRD-PARTY.md has what it takes away). It keeps every sum as it is, so it may be run on
// each sound of a set or on all of them together. Its low-passes, at 20.5 and 21.1 kHz, are not here.
type Bass struct {
	side [2]struct {
		low, ten biq
		leak     leakDC
	}
}

// NewBass is one at so many frames a second.
func NewBass(rate int) *Bass {
	b := &Bass{}
	for i := range b.side {
		s, sr := &b.side[i], float64(rate)
		s.low, s.leak.coef, s.ten = highpass2(midicps(22), sr), 0.995, highpass2(10, sr)
	}
	return b
}

// Run is a frame, filtered.
func (b *Bass) Run(left, right float32) (l, r float32) {
	one := func(i int, x float32) float32 {
		s := &b.side[i]
		return float32(s.ten.run(s.leak.run(s.low.run(float64(x)))))
	}
	return one(0, left), one(1, right)
}
