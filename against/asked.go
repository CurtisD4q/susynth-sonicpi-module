package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
)

// What a set asks for, by Sonic Pi's own language and by the language here: each note, sample and effect with all its options, each
// change of one, and what is printed. sonicpi.rb runs Sonic Pi's.

// asked is one thing that a set asks for.
type asked struct {
	at               float64
	kind, name, into string // into is the effects around it, the outermost first
	options          map[string]float64
}

const (
	sameTime = 0.0012 // seconds: Sonic Pi works its times out in steps of its own
	changed  = "control"
	printed  = "said"
)

// sonicPis is what sonicpi.rb writes.
type sonicPis struct {
	Defaults map[string]map[string]any `json:"defaults"` // of each design: a number, or the name of another option
	Sets     map[string]struct {
		How    string  `json:"how"`
		At     float64 `json:"at"` // where it came to
		Events []struct {
			T    float64        `json:"t"`
			K    string         `json:"k"`
			V    string         `json:"v"`
			ID   int64          `json:"id"`
			Into []string       `json:"into"`
			O    map[string]any `json:"o"`
		} `json:"events"`
	} `json:"sets"`
}

func askSonicPi(root, work string) (*sonicPis, error) {
	out := filepath.Join(work, "asked.json")
	c := exec.Command("ruby", "against/sonicpi.rb", root, "language/names.txt", fmt.Sprint(examplesLast), out)
	c.Env = append(os.Environ(), "LANG=C.UTF-8", "LC_ALL=C.UTF-8")
	c.Stdout = os.Stderr
	if err := c.Run(); err != nil {
		return nil, fmt.Errorf("against/sonicpi.rb: %w", err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		return nil, err
	}
	var s sonicPis
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	for _, set := range slices.Sorted(maps.Keys(s.Sets)) {
		err = errors.Join(err, s.whether(set))
	}
	return &s, err
}

// whether is why there is nothing to hold the language here to: Sonic Pi's own did not play the set to its end.
func (s *sonicPis) whether(set string) error {
	got, ok := s.Sets[set]
	switch {
	case !ok:
		return fmt.Errorf("%s: Sonic Pi's own language has not played it", set)
	case got.How != "limit" && got.How != "idle": // the time asked for, or nothing left to play
		return fmt.Errorf("%s: Sonic Pi's own language stopped at %.1f of %d seconds (%s), so nothing is said of its notes: run it again, with less else at work", set, got.At, examplesLast, got.How)
	}
	return nil
}

// one is a name for what has two.
func one(kind, name string) string {
	switch {
	case kind == "note" && name == "sine":
		return "beep"
	case kind == "note" && name == "mod_beep":
		return "mod_sine"
	case kind == "fx" && name == "cutoff":
		return "lpf"
	}
	return name
}

// whole is options with what the design has where the set names nothing.
func (s *sonicPis) whole(kind, name string, given map[string]float64) map[string]float64 {
	switch kind {
	case "sample":
		name = "stereo_player"
	case "fx":
		name = "fx_" + name
	}
	all := maps.Clone(s.Defaults[name])
	if all == nil {
		all = map[string]any{}
	}
	for k, v := range given {
		if kind == "sample" {
			k = strings.Replace(k, "cutoff", "lpf", 1)
		}
		if !notPlayed[k] {
			all[k] = v
		}
	}
	out := map[string]float64{}
	for k, v := range all {
		for range 5 { // decay_level is sustain_level, and so on
			if other, ok := v.(string); ok {
				v = all[other]
			}
		}
		f, _ := v.(float64)
		out[k] = f
	}
	return out
}

// notPlayed are options that the language works another out from, or that say where a sound goes, which is compared by itself.
var notPlayed = map[string]bool{"reps": true, "beat_stretch": true, "pitch_stretch": true, "rpitch": true, "slice": true, "num_slices": true, "onset": true, "index": true,
	"on": true, "slide": true, "path": true, "buf": true, "buffer": true, "in_bus": true, "out_bus": true, "duration": true}

func (s *sonicPis) of(set string) (out []asked, err error) {
	if err := s.whether(set); err != nil {
		return nil, err
	}
	got := s.Sets[set]
	names := map[int64]string{}
	for _, e := range got.Events {
		a := asked{at: e.T, kind: e.K, name: e.V}
		given := map[string]float64{}
		for k, v := range e.O {
			if f, ok := v.(float64); ok {
				given[k] = f
			}
		}
		switch e.K {
		case "note", "sample", "fx":
			a.name = one(e.K, e.V)
			names[e.ID] = a.name
			var into []string
			for _, f := range e.Into {
				into = append(into, one("fx", f))
			}
			a.into, a.options = strings.Join(into, ">"), s.whole(e.K, a.name, given)
		case changed:
			a.name, a.options = names[e.ID], given
		case printed:
			a.name = strings.Join(strings.Fields(e.V), " ")
		case "mistake":
		default: // a cue, the mixer
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

// ownWords are in what the module says for itself, which no set has printed.
var ownWords = []string{"it is silent", "a sound is asked for", "what is left to chance is"}

// here is what the language here gave.
func (s *sonicPis) here(events []lang.Event) (out []asked) {
	names, around := map[int64]string{}, map[int64]string{}
	for _, e := range events {
		a := asked{at: e.At}
		given := map[string]float64{}
		for _, o := range e.Options {
			given[o.Name] = o.Value
		}
		switch e.Kind {
		case lang.EventNote:
			if a.kind, a.name = "note", e.Voice; e.Drum != "" {
				a.kind, a.name = "sample", e.Drum
			} else {
				given["note"] = e.Pitch
			}
		case lang.EventEffect:
			a.kind, a.name = "fx", e.Voice
		case lang.EventChange:
			delete(given, "slide")
			a.kind, a.name, a.options = changed, names[e.ID], given
		case lang.EventSaid:
			if a.kind, a.name = printed, strings.Join(strings.Fields(e.Text), " "); slices.ContainsFunc(ownWords, func(w string) bool { return strings.Contains(a.name, w) }) {
				continue
			}
		case lang.EventMistake:
			a.kind, a.name = "mistake", e.Text
		default:
			continue
		}
		if a.options == nil && a.kind != printed && a.kind != "mistake" {
			a.name = one(a.kind, a.name)
			a.into, a.options = around[e.Into], s.whole(a.kind, a.name, given)
			names[e.ID] = a.name
			if a.kind == "fx" {
				around[e.ID] = strings.TrimPrefix(a.into+">"+a.name, ">")
			}
		}
		out = append(out, a)
	}
	return out
}

// differ is what is not the same of two things of one name: the options, or where it goes.
func differ(a, b asked) (out []string) {
	for k := range a.options {
		if _, ok := b.options[k]; !ok {
			out = append(out, k)
		}
	}
	for k, y := range b.options {
		if x, ok := a.options[k]; !ok || math.Abs(x-y) > max(2e-4, math.Abs(x)*1e-4) {
			out = append(out, k)
		}
	}
	if a.into != b.into {
		out = append(out, "where it goes")
	}
	if math.Abs(a.at-b.at) > sameTime {
		out = append(out, "when")
	}
	slices.Sort(out)
	return out
}

// verdict holds the one to the other, in the words of the page.
func verdict(there, here []asked) string {
	end := examplesLast - 0.05 // one side may have something at the end that the other has a step later
	left := map[string][]asked{}
	key := func(a asked) string { return a.kind + " " + a.name }
	for _, h := range here {
		if h.at <= end {
			left[key(h)] = append(left[key(h)], h)
		}
	}
	n, wrong := 0, map[string]int{}
	for _, a := range there {
		if a.at > end {
			continue
		}
		n++
		best, by := -1, []string(nil)
		for i, h := range left[key(a)] {
			// an effect is opened as the first sound in it is asked for or before: how far they are apart is told
			if a.kind != "fx" && math.Abs(a.at-h.at) > sameTime {
				continue
			}
			if d := differ(a, h); best < 0 || len(d) < len(by) {
				if best, by = i, d; len(d) == 0 {
					break
				}
			}
		}
		if best < 0 {
			wrong[a.kind+" is not here at its time"]++
			continue
		}
		left[key(a)] = slices.Delete(left[key(a)], best, best+1)
		if len(by) > 0 {
			wrong[a.kind+": "+strings.Join(by, ", ")]++
		}
	}
	for _, l := range left {
		for _, h := range l {
			what := h.kind
			if h.kind == printed || h.kind == "mistake" {
				what += fmt.Sprintf(" (%.60q)", h.name)
			}
			wrong[what+" is only here"]++
		}
	}
	if len(wrong) == 0 {
		return fmt.Sprintf("the same, all %d", n)
	}
	var out []string
	for _, k := range slices.SortedFunc(maps.Keys(wrong), func(a, b string) int { return cmp.Or(wrong[b]-wrong[a], strings.Compare(a, b)) }) {
		out = append(out, fmt.Sprintf("%d × %s", wrong[k], k))
	}
	return fmt.Sprintf("of %d, [differ](README.md#the-language-here-against-sonic-pi-itself): %s", n, strings.Join(out, "; "))
}
