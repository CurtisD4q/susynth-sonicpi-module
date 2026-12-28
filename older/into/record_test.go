//go:build older

package synth

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/susynth/susynth-sonicpi/internal/voices"
	"github.com/susynth/susynth-sonicpi/internal/voices/voicetest"
)

// TestRecord writes, to the file that VOICES names, the sum of what the older
// program's own code plays for the notes of voicetest, or this module's where the
// synth was changed.
func TestRecord(t *testing.T) {
	short := map[string]string{}
	for k, long := range movedOption {
		short[long] = k
	}
	var out strings.Builder
	for _, name := range voices.Names() {
		sy, ok := LookupSynth(name)
		if !ok {
			t.Fatalf("the older program has no %s", name)
		}
		if _, changed := voicetest.Changed[name]; changed {
			sum, _, err := voicetest.Sum(name, voicetest.Note.Start)
			if err != nil {
				t.Fatal(name, err)
			}
			fmt.Fprintln(&out, name, sum)
			continue
		}
		sum, _, err := voicetest.Sum(name, func(n voicetest.Note) (voicetest.Sound, error) {
			q := n.Params
			p := Params{Wave: sy.Wave, Speed: 1, Note: q.Note, Gain: q.Amp, Pan: q.Pan, Attack: q.Attack, Decay: q.Decay, Release: q.Release,
				AttackLevel: q.AttackLevel, DecayLevel: q.DecayLevel, SustainLevel: q.SustainLevel, EnvShape: q.EnvShape, EnvCurve: q.EnvCurve,
				LPF: q.Cutoff, Res: q.Res, CutoffMin: q.CutoffMin, CutoffEnv: EnvTimes(q.CutoffEnv), Opt: map[string]float64{}}
			for k, x := range q.Opt {
				p.Opt[k] = x
				if s, ok := short[k]; ok {
					p.Opt[s] = x
				}
			}
			v, err := New(strconv.Itoa(int(math.Round(math.Min(127, q.Note)))), voicetest.Rate, n.Delay, n.Gate, p, n.Seed)
			if err != nil {
				return nil, err
			}
			if s := n.Slides; s != nil {
				v.SetSlides(s[0], s[1], s[2], s[3], 0)
			}
			for _, c := range n.Changes {
				o := NoControl()
				o.Note, o.Amp, o.Pan, o.Cutoff, o.Kill = c.Note, c.Amp, c.Pan, c.Cutoff, c.Kill
				o.NoteSlide, o.AmpSlide, o.PanSlide, o.CutoffSlide = c.NoteSlide, c.AmpSlide, c.PanSlide, c.CutoffSlide
				v.Control(o, c.At)
			}
			return v, nil
		})
		if err != nil {
			t.Fatal(name, err)
		}
		fmt.Fprintln(&out, name, sum)
	}
	if err := os.WriteFile(os.Getenv("VOICES"), []byte(out.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
