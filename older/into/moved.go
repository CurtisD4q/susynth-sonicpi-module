//go:build older

// The files here are not of this module: "older voices" puts them in a clone of
// the older program, in its package synth, so that it plays the synths of this
// module where there is one (../voices.go).
package synth

import (
	"math"

	"github.com/susynth/susynth-sonicpi/internal/voices"
)

// movedName is the synth of this module that plays one of the older program's
// waves: it has one for all of Sonic Pi's names that sound alike.
var movedName = func() map[string]string {
	m := map[string]string{}
	for _, s := range SonicSynths {
		if _, ok := m[s.Wave]; !ok && s.Drum == "" && voices.Has(s.Name) {
			m[s.Wave] = s.Name
		}
	}
	return m
}()

// movedOption is Sonic Pi's name for an option the older program has a short one
// for.
var movedOption = map[string]string{"det": "detune", "div": "divisor", "dep": "depth", "pw": "pulse_width", "dpw": "dpulse_width",
	"mr": "mod_range", "mp": "mod_phase", "mw": "mod_wave", "mpw": "mod_pulse_width", "moff": "mod_phase_offset", "minv": "mod_invert_wave"}

// moved is the note on this module's synth, or nil where it has none. note is
// the one it plays, and v is the older program's voice, for its delay and seed.
func moved(v *Voice, note float64, p Params, seed uint32) *voices.Voice {
	name, ok := movedName[p.Wave]
	if !ok {
		return nil
	}
	q := voices.Params{Note: note, Amp: p.Gain, Pan: p.Pan, Attack: p.Attack, Decay: p.Decay, Release: p.Release,
		AttackLevel: p.AttackLevel, DecayLevel: p.DecayLevel, SustainLevel: p.SustainLevel, EnvShape: p.EnvShape, EnvCurve: p.EnvCurve,
		Opt: map[string]float64{}}
	if p.LPF > 0 { // cutoff:, on a synth that had no filter of its own there
		q.Opt["cutoff"] = 69 + 12*math.Log2(p.LPF/440)
	}
	for k, x := range p.Opt {
		if _, short := movedOption[k]; !short {
			q.Opt[k] = x
		}
	}
	for k, x := range p.Opt {
		if long, short := movedOption[k]; short {
			q.Opt[long] = x
		}
	}
	m, err := voices.New(name, int(v.sr), v.delay, v.gate, q, seed)
	if err != nil {
		panic(err)
	}
	return m
}

func movedControl(c Control) voices.Control {
	return voices.Control{Note: c.Note, Amp: c.Amp, Pan: c.Pan, Cutoff: c.Cutoff,
		NoteSlide: c.NoteSlide, AmpSlide: c.AmpSlide, PanSlide: c.PanSlide, CutoffSlide: c.CutoffSlide, Kill: c.Kill}
}
