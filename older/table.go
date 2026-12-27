package main

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// An ev is one line of the notes that makes or changes a sound.
type ev struct {
	at, loop, kind, name string
	opts                 map[string]string
}

// The kinds of ev the examples have. Live input, MIDI, a plug-in and an
// instrument each have a kind of their own, and none of the examples does.
var kinds = []string{"p", "s", "c", "f", "fc"} // a synth, a sample, a control, with_fx and its end

func readNotes(b []byte) (evs []ev, mistakes []string, err error) {
	for _, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		f := strings.Split(l, "\t")
		switch {
		case f[0] == "err" && len(f) == 4:
			mistakes = append(mistakes, fmt.Sprintf("line %s (%s)", f[1], f[2]))
		case f[0] == "ev":
			if len(f) != 8 || !slices.Contains(kinds, f[4]) {
				return nil, nil, fmt.Errorf("a line of the notes of a kind nobody has said anything of: %q", l)
			}
			e := ev{at: f[1], loop: f[2], kind: f[4], name: f[5], opts: map[string]string{}}
			for _, o := range strings.Split(f[6], ",") {
				k, v, _ := strings.Cut(o, "=")
				e.opts[k] = v
			}
			evs = append(evs, e)
		}
	}
	return evs, mistakes, nil
}

var (
	comment = regexp.MustCompile(`(?m)^\s*#.*$`)
	coder   = regexp.MustCompile(`(?mi)^#\s*coded by (.*)$`)
	random  = regexp.MustCompile(`\b(rrand_i|rrand|rand_i|rand|choose|pick|shuffle|one_in|dice|rdist)\b`)
	// the slides that the runtime gives a short name
	slides = map[string]string{"nsl": "note", "asl": "amp", "psl": "pan", "cusl": "cutoff", "rsl": "rate"}
)

// tableOf is EXAMPLES.md: what each example asks for, by its notes, and by its
// text for the random numbers. other has the notes with other random numbers.
func tableOf(names []string, sets, notes, other string) ([]byte, error) {
	var out bytes.Buffer
	fmt.Fprintf(&out, `# What each of the %d examples asks for

Written by `+"`go run ./older make`"+` from the notes of the first %d seconds. Not written by hand.

**Random numbers** says what became of the notes when each table of random numbers was read back to
front: *none* (the set asks for none), *nothing* (it asks, and its notes stay as they were), *shades*
(the same sounds at the same times, with another level, pan or cutoff), *pitches* (the same times,
other notes or samples) or *times* (sounds at other times).
**Slides** are the options that glide, and how many times `+"`control`"+` changed a sound that was playing.
**Samples** are named where there are four or fewer.

| Example | Coded by | Sounds | Synths | Samples | with_fx | Slides | Random numbers |
| --- | --- | --- | --- | --- | --- | --- | --- |
`, len(names), seconds)
	count := map[string]int{}
	var wrong []string
	for _, name := range names {
		text, err := os.ReadFile(filepath.Join(sets, name+".rb"))
		if err != nil {
			return nil, err
		}
		a, err := os.ReadFile(filepath.Join(notes, name+".tsv"))
		if err != nil {
			return nil, err
		}
		b, err := os.ReadFile(filepath.Join(other, name+".tsv"))
		if err != nil {
			return nil, err
		}
		evs, mistakes, err := readNotes(a)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		evs2, _, err := readNotes(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		by := "not said"
		if m := coder.FindSubmatch(text); m != nil {
			by = strings.TrimSpace(string(m[1]))
		}
		asks := random.Match(comment.ReplaceAll(text, nil))
		changed := change(evs, evs2)
		if !asks {
			if changed != "nothing" {
				return nil, fmt.Errorf("%s: no word for random numbers was found in it, and they change its notes", name)
			}
			changed = "none"
		}
		n, synths, samples, effects, sliding, controls := 0, set{}, set{}, set{}, set{}, 0
		for _, e := range evs {
			switch e.kind {
			case "p":
				n++
				synths[e.name] = true
			case "s":
				n++
				samples[e.name] = true
			case "f":
				effects[e.name] = true
			case "c":
				controls++
			}
			for k := range e.opts {
				if s := slides[k]; s != "" {
					sliding[s] = true
				} else if s, ok := strings.CutSuffix(strings.TrimPrefix(k, "o_"), "_slide"); ok {
					sliding[s] = true
				}
			}
		}
		smp := samples.list()
		if len(samples) > 4 {
			smp = fmt.Sprintf("%d of them", len(samples))
		}
		slide := sliding.list()
		if controls > 0 {
			slide += fmt.Sprintf(" (%d controls)", controls)
			slide = strings.TrimPrefix(slide, "- ")
		}
		fmt.Fprintf(&out, "| `%s` | %s | %d | %s | %s | %s | %s | %s |\n", name, by, n, synths.list(), smp, effects.list(), slide, changed)
		for what, is := range map[string]bool{"random": asks, "fx": len(effects) > 0, "slides": len(sliding) > 0, "controls": controls > 0, "samples": len(samples) > 0, "synths": len(synths) > 0} {
			if is {
				count[what]++
			}
		}
		count[changed]++
		for _, m := range mistakes {
			wrong = append(wrong, fmt.Sprintf("`%s`, %s", name, m))
		}
	}
	fmt.Fprintf(&out, `
| Of the %d | how many |
| --- | --- |
| play a synth | %d |
| play a sample | %d |
| have an effect (with_fx) | %d |
| have an option that slides | %d |
| change a sound that is playing (control) | %d |
| ask for random numbers | %d |
| and with other tables: nothing, shades, pitches, times | %d, %d, %d, %d |
| ask for live input, MIDI, a plug-in or an instrument | 0 |
`, len(names), count["synths"], count["samples"], count["fx"], count["slides"], count["controls"], count["random"],
		count["nothing"], count["shades"], count["pitches"], count["times"])
	fmt.Fprintf(&out, "\nA loop stopped with an error in: %s.\n", cmp.Or(strings.Join(wrong, "; "), "none"))
	return out.Bytes(), nil
}

type set map[string]bool

func (s set) list() string {
	return cmp.Or(strings.Join(slices.Sorted(maps.Keys(s)), ", "), "-")
}

// change says what other random numbers did to the sounds a set plays.
func change(a, b []ev) string {
	// what each sound is, less and less exactly
	line := func(e ev) string {
		o := make([]string, 0, len(e.opts))
		for k, v := range e.opts {
			if k != "id" && k != "bus" && k != "parent" {
				o = append(o, k+"="+v)
			}
		}
		slices.Sort(o)
		return e.at + " " + e.loop + " " + e.kind + " " + e.name + " " + strings.Join(o, ",")
	}
	note := func(e ev) string {
		return e.at + " " + e.loop + " " + e.kind + " " + e.name + " " + e.opts["n"] + " " + e.opts["rate"] + " " + e.opts["i"]
	}
	when := func(e ev) string { return e.at + " " + e.loop + " " + e.kind }
	for _, by := range []struct {
		is   string
		what func(ev) string
	}{{"nothing", line}, {"shades", note}, {"pitches", when}} {
		if slices.Equal(sorted(a, by.what), sorted(b, by.what)) {
			return by.is
		}
	}
	return "times"
}

func sorted(evs []ev, what func(ev) string) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = what(e)
	}
	slices.Sort(out)
	return out
}
