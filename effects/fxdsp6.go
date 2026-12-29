package effects

import (
	"math"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// pitch_shift is SuperCollider's PitchShift on each side, as Sonic Pi has it. With quality: 1, which
// is ours and has to be asked for, it is another sum: pvshift.go.
func init() {
	defFX("pitch_shift", 1, map[string]float64{"pitch": 0, "window_size": 0.2, "pitch_dis": 0, "time_dis": 0},
		func(float64) any { return &shifter{} },
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*shifter)
			// the window is what it is as Sonic Pi's starts; a set here can change it, and it begins anew
			if w := f.g("window_size"); s.c[0] == nil || w != s.window && f.mem.resize("pitch_shift", 2*ugens.PitchShiftHolds(f.sr, w)) {
				s.window = w
				s.c = [2]*ugens.PitchShift{ugens.NewPitchShift(w, f.sr, 1), ugens.NewPitchShift(w, f.sr, 2)}
			}
			ratio := math.Pow(2, clamp(f.g("pitch"), -120, 120)/12)
			for _, c := range s.c {
				c.Set(ratio, f.g("pitch_dis"), f.g("time_dis"))
			}
			stereo(out, in, func(ch int, x float64) float64 { return s.c[ch].Run(x) })
		})
}

// shifter is what a pitch_shift keeps.
type shifter struct {
	c      [2]*ugens.PitchShift
	window float64
}

// free lets its delay lines be used again.
func (s *shifter) free() {
	for _, c := range s.c {
		if c != nil {
			c.Free()
		}
	}
}
