package effects

import (
	"math"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// gverb: Sonic Pi runs SuperCollider's GVerb on each side of the sound, and cross-fades the two
// stereo results by spread. (GVerb has a spread of its own, which Sonic Pi leaves at 0.)

const gvRoom = 1000 // the largest room, a hundred times the usual one

func init() {
	defFX("gverb", 3, map[string]float64{"spread": 0.5, "damp": 0.5, "pre_damp": 0.5, "dry": 1, "room": 10, "max_room": -1,
		"release": 3, "ref_level": 0.7, "tail_level": 0.5, "amp": 1},
		func(float64) any { return &gverbs{} },
		func(f *simpleFX, out, in []float32) {
			s := f.st.(*gverbs)
			room := f.g("room")
			if most := f.g("max_room"); most != -1 && room >= most { // so says GVerb
				room = most - 1
			}
			if room = clamp(room, 1, gvRoom); math.IsNaN(room) {
				room = 1
			}
			if room != s.room && !f.mem.resize("gverb", gverbHolds(f.sr, room)) {
				room = math.Max(s.room, 1) // no room for a larger one: it stays as it is
			}
			damp, preDamp, dry := f.g("damp"), f.g("pre_damp"), f.g("dry")
			// In Sonic Pi these four are what they are as it starts. A set here can change
			// them as it plays: then there is a new one, with what sounds in the old if it fits.
			if s.c[0] == nil || s.room != room || s.release != f.g("release") || s.ref != f.g("ref_level") || s.tail != f.g("tail_level") {
				s.room, s.release, s.ref, s.tail = room, f.g("release"), f.g("ref_level"), f.g("tail_level")
				for i, old := range s.c {
					s.c[i] = ugens.NewGVerb(f.sr, room, s.release, damp, preDamp, 0, dry, s.ref, s.tail)
					if old != nil {
						s.c[i].Keep(old)
					}
				}
			}
			th := clamp(f.g("spread"), 0, 1) * math.Pi / 4 // XFade2 from -1 to 0
			a := f.g("amp")
			ca, cb := a*math.Cos(th), a*math.Sin(th)
			for _, c := range s.c {
				c.Set(damp, preDamp, dry)
			}
			for i := 0; i+1 < len(in); i += 2 {
				ll, lr := s.c[0].Run(float64(in[i]))
				rl, rr := s.c[1].Run(float64(in[i+1]))
				out[i], out[i+1] = float32(ll*ca+rl*cb), float32(rr*ca+lr*cb)
			}
		})
}

// gverbs is what a gverb keeps.
type gverbs struct {
	c                        [2]*ugens.GVerb
	room, release, ref, tail float64
}

// free lets its delay lines be used again.
func (s *gverbs) free() {
	for _, c := range s.c {
		if c != nil {
			c.Free()
		}
	}
}
