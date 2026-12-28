package voices

import "math"

// Mixer is what Sonic Pi's mixers do to one part of what is played, in all but the limiter: each part
// goes through one, after its effects, and the parts are then added up. All of it is linear, so
// the sum is what Sonic Pi has, where the parts are added first.
//
// It is the run's own mixer (RunLevel) and then the main one (mixer.scd), in its order and with what
// is on unless somebody turns it: a high-pass at MIDI note 22 and a low-pass at 135.5, LeakDC, and the fixed
// filters at 10 and 20500 Hz. What is not here is the limiter, which is not linear, and is susynth's own; and what does nothing
// unless it is asked for (pre_amp:, amp:, force_mono and invert_stereo).
type Mixer struct {
	sr  float64
	on  [2]mixerSide
	buf [2][blockLen]float64
}

type mixerSide struct {
	high, low, deep, top blockFilter
	dc                   leakDC
}

// RunLevel is what all that a run plays comes to in Sonic Pi before its main mixer: each
// run has a mixer of its own, with amp 0.3 (job_mixer in lang/sound.rb). A Voice does not
// have it, and a Mixer does. It comes after the run's effects, as those that depend on how loud a sound
// is (distortion, compressor) have it at its full level in Sonic Pi. What is over 1 by then is the
// limiter's to turn down.
const RunLevel = 0.3

// NewMixer is one for sound at sr frames a second.
func NewMixer(sr int) *Mixer {
	m := &Mixer{sr: float64(sr)}
	for i := range m.on {
		m.on[i].dc.coef = 0.995
	}
	return m
}

// Process takes a part's sound, stereo with the sides in turn, through it, where it is.
func (m *Mixer) Process(x []float32) {
	for len(x) > 1 {
		n := min(len(x)/2, blockLen)
		for c := range m.on {
			b, s := &m.buf[c], &m.on[c]
			for i := range n {
				b[i] = float64(clean(float64(x[2*i+c]))) * RunLevel // what is no number does not get into the filters
			}
			s.high.runs(b[:n], midicps(22), m.sr, true)
			s.low.runs(b[:n], midicps(135.5), m.sr, false)
			for i := range n {
				b[i] = s.dc.run(b[i])
			}
			s.deep.runs(b[:n], 10, m.sr, true)
			s.top.runs(b[:n], 20500, m.sr, false)
			for i := range n {
				if math.Abs(b[i]) < 1e-30 { // so that what trails off comes to an end
					b[i] = 0
				}
				x[2*i+c] = clean(b[i])
			}
		}
		x = x[2*n:]
	}
}
