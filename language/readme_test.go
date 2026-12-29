package language_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/modwire"
	"github.com/CurtisD4q/susynth/kit/songmodel"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// Every set that susynth's README shows in its part on Sonic Pi is read with nothing to say of it, plays its notes on
// synths and samples that are here, and has each of its comment lines taken by susynth. The README is that of the
// susynth in go.mod.
func TestTheSetsOfTheReadme(t *testing.T) {
	dir, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/CurtisD4q/susynth").Output()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(dir)), "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, part, _ := strings.Cut(string(b), "\n## Play a Sonic Pi set\n")
	part, _, _ = strings.Cut(part, "\n## ")
	sets := regexp.MustCompile("(?s)```ruby\n(.*?)```").FindAllStringSubmatch(part, -1)
	if len(sets) < 4 {
		t.Fatalf("%d sets in the README's part on Sonic Pi", len(sets))
	}
	list, err := os.ReadFile("../samples/samples.tsv")
	if err != nil {
		t.Fatal(err)
	}
	ranges, err := os.ReadFile("ranges.txt")
	if err != nil {
		t.Fatal(err)
	}
	have, synths := []string{"break"}, voices.Names()
	for l := range strings.Lines(string(list)) {
		if name, _, _ := strings.Cut(l, "\t"); !strings.HasPrefix(name, "#") {
			have = append(have, name)
		}
	}
	for _, m := range sets {
		code := m[1]
		r := open(t)
		ask := func(what string) modwire.Answer {
			a, err := r.Ask(modwire.Question{Ask: what, Code: code})
			if err != nil {
				t.Fatalf("%v, of\n%s", err, code)
			}
			return a
		}
		wrong := append(ask(modwire.AskMistakes).Mistakes, ask(modwire.AskHints).Mistakes...)
		mm, err := r.Run(lang.Run{Code: code, Voices: synths, Samples: have, Lengths: []float64{2}})
		if err != nil {
			t.Fatal(err)
		}
		if wrong = append(wrong, mm...); len(wrong) > 0 {
			t.Errorf("%+v, of\n%s", wrong, code)
		}
		notes := map[string]int{}
		for upTo := 0.0; upTo < 12; {
			g, err := r.Until(12, 0)
			if err != nil {
				t.Fatal(err)
			}
			upTo = g.UpTo
			for _, e := range g.Events {
				switch {
				case e.Kind == lang.EventNote:
					notes[e.Part]++
				case e.Kind == lang.EventMistake || e.Kind == lang.EventSaid && !strings.HasPrefix(e.Text, "what is left to chance"):
					t.Errorf("%q, of\n%s", e.Text, code)
				}
			}
		}
		read := ask(modwire.AskRead).Reading
		for _, p := range read.Parts {
			if notes[p.Name] == 0 {
				t.Errorf("the loop %s plays nothing in 12 seconds, of\n%s", p.Name, code)
			}
		}
		s := songmodel.SetOf(code, *read, lang.Description{Name: "sonicpi", Kind: lang.Notes, CommentMark: "#", PartWord: "loop", MinTempo: 10, MaxTempo: 999},
			func(name string) bool { return slices.Contains(effects.FXUnits(), name) })
		if len(s.Words) > 0 {
			t.Errorf("susynth takes %+v for words, of\n%s", s.Words, code)
		}
		has := func(effect string, options map[string]float64) {
			for name := range options { // ranges.txt has a line for each that an effect of these has
				if !regexp.MustCompile(`(?m)^` + name + `\t.*\bfx_` + effect + `\b`).Match(ranges) {
					t.Errorf("%s has no %s, of\n%s", effect, name, code)
				}
			}
		}
		for _, b := range s.Buses {
			if has(b.FX, b.Opts); b.Bad != "" {
				t.Errorf("a bus with %q, of\n%s", b.Bad, code)
			}
		}
		for _, p := range s.Plugs {
			if p.Builtin {
				has(p.Name, p.Opts)
			}
			if p.Bad != "" || notes[p.Part] == 0 {
				t.Errorf("%+v, of\n%s", p, code)
			}
		}
	}
}
