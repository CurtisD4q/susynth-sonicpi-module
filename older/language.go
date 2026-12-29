package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/modwire"

	"github.com/CurtisD4q/susynth-sonicpi-module/language/chance"
	"github.com/CurtisD4q/susynth-sonicpi-module/language/shut"
)

// languageFile has, for each example, a checksum of what the older program and
// the language both say of its notes, by each of them.
const languageFile = "language.tsv"

// longName is what the language calls each option that the older program's lists
// have a short name for: Sonic Pi's own names. It is written out here and not
// read from language/answer.rb, so that a slip there is found.
var longName = map[string]string{
	"amp": "amp", "pan": "pan", "a": "attack", "d": "decay", "s": "sustain", "r": "release",
	"al": "attack_level", "dl": "decay_level", "sl": "sustain_level",
	"ca": "cutoff_attack", "cd": "cutoff_decay", "cs": "cutoff_sustain", "cr": "cutoff_release",
	"cal": "cutoff_attack_level", "cdl": "cutoff_decay_level", "csl": "cutoff_sustain_level", "cmin": "cutoff_min",
	"ec": "env_curve", "cutoff": "cutoff", "res": "res", "hpf": "hpf",
	"nsl": "note_slide", "asl": "amp_slide", "psl": "pan_slide", "cusl": "cutoff_slide", "rsl": "rate_slide",
	"rate": "rate", "st": "start", "fi": "finish", "i": "index",
	"det": "detune", "div": "divisor", "dep": "depth", "vel": "vel", "vr": "vibrato_rate", "vd": "vibrato_depth",
	"vdl": "vibrato_delay", "von": "vibrato_onset", "pw": "pulse_width", "dpw": "dpulse_width",
	"mr": "mod_range", "mp": "mod_phase", "mw": "mod_wave", "mpw": "mod_pulse_width", "moff": "mod_phase_offset", "minv": "mod_invert_wave",
}

// ---- what both say ---------------------------------------------------------------

// A line is a line of a list of notes in the columns that both have, and in one
// form: a number with five places, the options in the order of their names.
type line struct {
	at   float64 // in seconds; of what is printed, which has none in the older lists, its place
	kind string  // p, s, bpm, log or err
	in   string  // the line of the set, for p, s and err
	name string  // the synth or the sample; the tempo; what was printed or went wrong
	opts map[string]string
	loop string // not compared by the checksum: see loops
}

func (l line) options() string {
	var o []string
	for _, k := range slices.Sorted(maps.Keys(l.opts)) {
		o = append(o, k+"="+l.opts[k])
	}
	return strings.Join(o, ",")
}

// what is the line without its time.
func (l line) what() string { return strings.Join([]string{l.kind, l.in, l.name, l.options()}, "\t") }

func (l line) String() string { return fmt.Sprintf("%.6f\t%s", l.at, l.what()) }

// shared is what a list, the older program's or the language's in the same
// form, has in the columns that both can say. What it takes out is in README.md
// ("What the language cannot say").
func shared(list []byte) ([]line, error) {
	var out, printed []line
	before := 0 // how many were printed before the last sound
	for text := range strings.Lines(string(list)) {
		text = strings.TrimSuffix(text, "\n")
		f := strings.Split(text, "\t")
		no := fmt.Errorf("a line of the notes of a kind nobody has said anything of: %q", text)
		switch f[0] {
		case "thr+", "thr-", "ran", "cue":
		case "bpm": // bpm, tempo, time
			if len(f) != 3 {
				return nil, no
			}
			at, err := strconv.ParseFloat(f[2], 64)
			if err != nil {
				return nil, no
			}
			// of two at one time the last: the set's own, over the 60 it starts at
			if n := len(out); n > 0 && out[n-1].kind == "bpm" && out[n-1].at == at {
				out = out[:n-1]
			}
			out = append(out, line{at: at, kind: "bpm", name: places(f[1])})
		case "log": // log, text; "warn" after it is the program's own word, not the set's
			if len(f) == 2 {
				printed = append(printed, line{at: seconds + float64(len(printed)), kind: "log", name: f[1]})
			}
		case "err": // err, line, loop, text
			if len(f) != 4 {
				return nil, no
			}
			out = append(out, line{at: 2 * seconds, kind: "err", in: f[1], name: f[3], loop: f[2]})
		case "ev": // ev, time, loop, line, kind, name, options, run
			if len(f) != 8 || !slices.Contains(kinds, f[4]) {
				return nil, no
			}
			if f[4] != "p" && f[4] != "s" {
				continue
			}
			at, err := strconv.ParseFloat(f[1], 64)
			if err != nil {
				return nil, no
			}
			if at >= seconds { // begun before the end, and heard after it
				continue
			}
			before = len(printed)
			l := line{at: at, kind: f[4], in: f[3], name: f[5], loop: f[2], opts: map[string]string{}}
			own := map[string]string{} // what the set gave, by Sonic Pi's names
			for _, o := range strings.Split(f[6], ",") {
				k, v, _ := strings.Cut(o, "=")
				switch name := longName[k]; {
				case k == "id" || k == "bus": // which effect it goes through
				case k == "n":
					l.opts["(note)"] = places(v)
				case name != "":
					l.opts[name] = places(v)
				case strings.HasPrefix(k, "o_"):
					own[k[2:]] = places(v)
				default:
					return nil, fmt.Errorf("an option nobody has said anything of, %q, in %q", k, text)
				}
			}
			for k, v := range own {
				if _, ok := l.opts[k]; ok {
					continue // what the program made of it is there
				}
				if strings.HasSuffix(k, "_slide") {
					return nil, fmt.Errorf("%q is in beats, and the list does not say how long one is: %q", k, text)
				}
				l.opts[k] = v
			}
			out = append(out, l)
		default:
			return nil, no
		}
	}
	// the older lists do not say when a thing was printed, and go on a little past
	// the end: what is printed after the last sound may be either side of it
	out = append(out, printed[:before]...)
	// what sounds at one time sounds at once: its order is no part of the notes
	slices.SortStableFunc(out, func(a, b line) int { return strings.Compare(order(a), order(b)) })
	return out, nil
}

func order(l line) string { return fmt.Sprintf("%016.6f\t%s", l.at+1000, l.what()) }

// places is a number as the older lists round one, to five places, and always
// with all five; anything else stays as it is.
func places(s string) string {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	if v = rounded(v); v == 0 {
		v = 0 // and not -0
	}
	return strconv.FormatFloat(v, 'f', 5, 64)
}

// rounded is Ruby's v.round(5): halves go away from 0, and what multiplying
// loses is put right.
func rounded(v float64) float64 {
	const s = 1e5
	f := math.Round(v * s)
	if v > 0 && (f+0.5)/s <= v {
		f++
	} else if v < 0 && (f-0.5)/s >= v {
		f--
	}
	return f / s
}

func sharedSum(lines []line) string {
	var b bytes.Buffer
	for _, l := range lines {
		fmt.Fprintln(&b, l)
	}
	return sumOf(b.Bytes())
}

// ---- the language's notes -----------------------------------------------------------

// A sayer is the language, with Sonic Pi's own tables of random numbers put in.
type sayer struct {
	open func(context.Context, string) (asked, error)
}

type asked interface {
	Ask(context.Context, []byte) ([]byte, error)
	Close()
}

// sayerOf builds the reader from this tree, as it is given out, and gives it the tables that the
// older program has, which are Sonic Pi's: as the module's helper gives it a person's own.
func sayerOf(s stage, work string) (sayer, error) {
	file := filepath.Join(work, "reader.wasm")
	fmt.Println("building the language")
	if err := run(nil, "go", "run", "./language/build", "-o", file); err != nil {
		return sayer{}, err
	}
	numbers := map[string][]byte{}
	for _, name := range chance.Names {
		b, err := os.ReadFile(filepath.Join(s.src, "internal", "rubyvm", "randstream", name+".s16"))
		if err != nil {
			return sayer{}, err
		}
		numbers[name] = b
	}
	tables, err := chance.Of(numbers)
	if err != nil {
		return sayer{}, err
	}
	if tables.Whose != chance.SonicPis {
		return sayer{}, errors.New("the older program's tables of random numbers are not Sonic Pi's")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return sayer{}, err
	}
	// in the sandbox the module's helper runs it in
	open := shut.Open(func() (string, error) { return file, nil }, sumOf(b), tables)
	return sayer{func(ctx context.Context, cache string) (asked, error) { return open(ctx, cache) }}, nil
}

// notes has the language play a set, and gives its notes in the older program's
// lines. loops are the parts that the language knows by name.
func (s sayer) notes(set string) (list []byte, loops map[string]bool, err error) {
	code, err := os.ReadFile(set)
	if err != nil {
		return nil, nil, err
	}
	// The older program, and Sonic Pi before 5.1, begin at 60. On the first line, so that every line keeps its number
	code = append([]byte("use_bpm 60; "), code...)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	c, err := s.open(ctx, "")
	if err != nil {
		return nil, nil, err
	}
	defer c.Close()
	l := modwire.Asked{Ask: modwire.Asker(func(q []byte) ([]byte, error) { return c.Ask(ctx, q) })}
	loops = map[string]bool{}
	read, err := l.Ask(modwire.Question{Ask: modwire.AskRead, Code: string(code)})
	if err != nil {
		return nil, nil, err
	}
	if read.Reading != nil {
		for _, p := range read.Reading.Parts {
			loops[p.Name] = true
		}
	}
	mistakes, err := l.Run(lang.Run{Code: string(code)})
	if err != nil {
		return nil, nil, err
	}
	for _, m := range mistakes {
		if !m.Warning {
			return nil, nil, fmt.Errorf("line %d: %s", m.Line, m.Text)
		}
	}
	var out bytes.Buffer
	for upTo := 0.0; upTo < seconds; {
		g, err := l.Until(seconds, 0)
		if err != nil {
			return nil, nil, err
		}
		if len(g.Events) == 0 && g.UpTo <= upTo {
			return nil, nil, fmt.Errorf("it stands still at %g s", upTo)
		}
		upTo = g.UpTo
		for _, e := range g.Events {
			text, err := olderLine(e)
			if err != nil {
				return nil, nil, err
			}
			out.WriteString(text)
		}
	}
	return out.Bytes(), loops, nil
}

// olderLine is an event as a line of the older lists, with what the event
// cannot say left out. It holds what an event says twice to be the same.
func olderLine(e lang.Event) (string, error) {
	oneLine := strings.NewReplacer("\t", " ", "\n", " ").Replace
	switch e.Kind {
	case lang.EventTempo:
		return fmt.Sprintf("bpm\t%s\t%s\n", short(e.Tempo), when(e.At)), nil
	case lang.EventSaid:
		if own(e.Text) {
			return fmt.Sprintf("log\t%s\twarn\n", oneLine(e.Text)), nil
		}
		return fmt.Sprintf("log\t%s\n", oneLine(e.Text)), nil
	case lang.EventMistake:
		return fmt.Sprintf("err\t%d\t%s\t%s\n", e.Line, e.Part, oneLine(e.Text)), nil
	case lang.EventEffect, lang.EventEffectEnd, lang.EventChange:
		return "", nil // the older lists say them in their own way, and are not held to it
	case lang.EventNote:
	default:
		return "", fmt.Errorf("an event of a kind nobody has said anything of: %q", e.Kind)
	}
	kind, opts := "p", []string{"n=" + short(e.Pitch)}
	if e.Drum != "" {
		kind, opts = "s", nil
		if e.Drum != e.Voice || e.Pitch != 60 {
			return "", fmt.Errorf("a sample that is said as two: %+v", e)
		}
	}
	has := map[string]float64{}
	for _, o := range e.Options {
		has[o.Name] = o.Value
		opts = append(opts, shortName(o.Name)+"="+short(o.Value))
	}
	// susynth sounds a note by its level and its length, and the older lists have
	// neither: they are the options over again
	if want := min(max(has["amp"], 0.001), 1); e.Level != want {
		return "", fmt.Errorf("at %g s, line %d: its level is %g, and its amp makes %g", e.At, e.Line, e.Level, want)
	}
	length := has["attack"] + has["decay"] + has["sustain"] + has["release"]
	if _, held := has["sustain"]; kind == "s" && !held {
		length = 0 // to the end of the sample
	}
	if math.Abs(e.Length-length) > 1e-9 {
		return "", fmt.Errorf("at %g s, line %d: its length is %g, and its options make %g", e.At, e.Line, e.Length, length)
	}
	return fmt.Sprintf("ev\t%s\t%s\t%d\t%s\t%s\t%s\t1\n", when(e.At), e.Part, e.Line, kind, e.Voice, strings.Join(opts, ",")), nil
}

// when is a time as the older lists have it, to a millionth of a second. The
// Ruby they are made with goes by the first fifteen figures or so: a time that
// is half a millionth from both its neighbours by those (4.8648675, and
// 14.594602500000004 too) it writes as the even one of them, where Go goes by
// the whole of the number. Two of the examples have such times.
func when(at float64) string {
	const kept = 6
	whole := len(strconv.FormatFloat(math.Trunc(math.Abs(at)), 'f', 0, 64))
	t := strconv.FormatFloat(at, 'f', max(15-whole, kept), 64)
	cut := strings.IndexByte(t, '.') + 1 + kept
	if strings.TrimRight(t[cut:], "0") != "5" {
		return strconv.FormatFloat(at, 'f', kept, 64)
	}
	if (t[cut-1]-'0')%2 == 0 {
		return t[:cut]
	}
	return strconv.FormatFloat(at+math.Copysign(1e-7, at), 'f', kept, 64)
}

// own says whether the language says a thing of itself, and not for the set.
func own(text string) bool {
	return strings.HasPrefix(text, "what is left to chance ") || strings.Contains(text, " is not heard yet: ") || strings.Contains(text, " is not heard with susynth's own voice: ") || strings.HasPrefix(text, "sidechain: is not heard here: ") || strings.HasPrefix(text, "a sound is asked for ") && strings.Contains(text, " before the time that has been played ")
}

func shortName(long string) string {
	for s, l := range longName {
		if l == long {
			return s
		}
	}
	return "o_" + long
}

// short is a number as Ruby writes one rounded to five places.
func short(v float64) string {
	t := strconv.FormatFloat(rounded(v), 'f', -1, 64)
	if !strings.Contains(t, ".") {
		t += ".0"
	}
	return t
}

// ---- what is not the same -------------------------------------------------------------

// A pair is a line of the older program's and the language's line for the same
// sound; one of them is nil where the other has none.
type pair struct{ was, is *line }

// pairs are the lines that are not in both, each with the one it stands for:
// first the same sound at another time, no more than half a second off, then
// another sound from the same line at the same time.
func pairs(was, is []line) []pair {
	left := func(a, b []line) (out []line) {
		n := map[string]int{}
		for _, l := range b {
			n[l.String()]++
		}
		for _, l := range a {
			if n[l.String()]--; n[l.String()] < 0 {
				out = append(out, l)
			}
		}
		return out
	}
	a, b := left(was, is), left(is, was)
	taken := make([]bool, len(b))
	found := make([]*line, len(a))
	match := func(same func(x, y line) bool) {
		for i := range a {
			if found[i] != nil {
				continue
			}
			best := -1
			for j := range b {
				if !taken[j] && same(a[i], b[j]) && (best < 0 || math.Abs(b[j].at-a[i].at) < math.Abs(b[best].at-a[i].at)) {
					best = j
				}
			}
			if best >= 0 {
				taken[best], found[i] = true, &b[best]
			}
		}
	}
	match(func(x, y line) bool { return x.what() == y.what() && math.Abs(x.at-y.at) <= 0.5 })
	match(func(x, y line) bool { return x.kind == y.kind && x.in == y.in && x.at == y.at && x.name == y.name })
	match(func(x, y line) bool { return x.kind == y.kind && x.in == y.in && x.at == y.at })
	var out []pair
	for i := range a {
		out = append(out, pair{&a[i], found[i]})
	}
	for j := range b {
		if !taken[j] {
			out = append(out, pair{nil, &b[j]})
		}
	}
	return out
}

// kindOf is what is not the same of a pair, in words that many share.
func (p pair) kindOf() string {
	kind := map[string]string{"p": "note", "s": "sample", "bpm": "tempo", "log": "printed", "err": "mistake"}
	switch {
	case p.is == nil:
		return "only the older program has it: " + kind[p.was.kind]
	case p.was == nil:
		return "only the language has it: " + kind[p.is.kind]
	case p.was.what() == p.is.what():
		return "another time: " + kind[p.is.kind]
	case p.was.name != p.is.name:
		return "another " + map[string]string{"p": "synth", "s": "sample", "log": "text", "err": "mistake"}[p.is.kind]
	}
	var not []string
	names := maps.Clone(p.was.opts)
	maps.Copy(names, p.is.opts)
	for _, k := range slices.Sorted(maps.Keys(names)) {
		if p.was.opts[k] != p.is.opts[k] {
			not = append(not, k)
		}
	}
	return "another " + strings.Join(not, ", ") + ": " + kind[p.is.kind]
}

// differences is the pairs in words: how many of each kind, from which lines of
// the set, when, and by how much, and then every one of them.
func differences(ps []pair) []byte {
	type group struct {
		n           int
		first, last float64
		least, most float64
		lines       set
	}
	groups := map[string]*group{}
	var all bytes.Buffer
	for _, p := range ps {
		k := p.kindOf()
		g := groups[k]
		if g == nil {
			g = &group{first: math.Inf(1), last: math.Inf(-1), least: math.Inf(1), most: math.Inf(-1), lines: set{}}
			groups[k] = g
		}
		one := p.was
		if one == nil {
			one = p.is
		}
		g.n++
		g.first, g.last = min(g.first, one.at), max(g.last, one.at)
		if one.in != "" {
			g.lines[one.in] = true
		}
		if p.was != nil && p.is != nil {
			by := (p.is.at - p.was.at) * 1000
			g.least, g.most = min(g.least, by), max(g.most, by)
		}
		for _, l := range []struct {
			who string
			l   *line
		}{{"older   ", p.was}, {"language", p.is}} {
			if l.l != nil {
				fmt.Fprintf(&all, "%s\t%s\n", l.who, l.l)
			}
		}
		fmt.Fprintln(&all)
	}
	var out bytes.Buffer
	for _, k := range slices.Sorted(maps.Keys(groups)) {
		g := groups[k]
		fmt.Fprintf(&out, "%d x %s", g.n, k)
		if len(g.lines) > 0 {
			fmt.Fprintf(&out, ", from line %s", g.lines.list())
		}
		if g.first < seconds { // the older lists have no time for what is printed, or goes wrong
			fmt.Fprintf(&out, ", from %.3f s to %.3f s", g.first, g.last)
		}
		if g.least != 0 && !math.IsInf(g.least, 0) || g.most != 0 && !math.IsInf(g.most, 0) {
			fmt.Fprintf(&out, ", later by %.3f to %.3f ms", g.least, g.most)
		}
		fmt.Fprintln(&out)
	}
	fmt.Fprintln(&out)
	out.Write(all.Bytes())
	return out.Bytes()
}

// loops holds the loop of each sound that is in both: where the language knows
// the loop by name, it is to say the same one. The rest play in threads the set
// gives no name in so many words, which the language says are of the part that
// started them.
func loops(was, is []line, known map[string]bool) error {
	a, b := map[string][]string{}, map[string][]string{}
	for _, l := range was {
		a[l.String()] = append(a[l.String()], l.loop)
	}
	for _, l := range is {
		b[l.String()] = append(b[l.String()], l.loop)
	}
	for k, by := range a {
		if len(b[k]) != len(by) || strings.HasPrefix(k, "log") {
			continue
		}
		for _, name := range by {
			if known[name] && !slices.Contains(b[k], name) {
				return fmt.Errorf("the loop %s plays %q, and the language says it is of %s", name, k, strings.Join(b[k], ", "))
			}
		}
	}
	return nil
}

// ---- the command ------------------------------------------------------------------------

// A verdict is an example's two checksums.
type verdict struct{ older, language string }

// againstLanguage has the older program and the language play every example, and
// holds what both say of the notes against the checksums kept, or writes them.
func againstLanguage(work string, rewrite bool) error {
	s, err := prepare(work)
	if err != nil {
		return err
	}
	l, err := sayerOf(s, work)
	if err != nil {
		return err
	}
	dir := filepath.Join(work, "notes")
	fmt.Printf("the older program's notes of %d examples, %d seconds of each\n", len(s.names), seconds)
	if err := s.program.allNotes(s, dir); err != nil {
		return err
	}
	sums, err := sumsOf(s.names, dir)
	if err != nil {
		return err
	}
	kept1, err := readSums(filepath.Join(kept, "notes.tsv"))
	if err != nil {
		return err
	}
	for i, name := range s.names {
		if sums[i] != kept1[name] {
			return fmt.Errorf("%s: the older program's notes are not those whose checksum is kept: go run ./older check", name)
		}
	}
	fmt.Println("the language's")
	again := make([]verdict, len(s.names))
	found := make([][]byte, len(s.names))
	if err := each(s.names, func(i int, name string) error {
		list, known, err := l.notes(filepath.Join(s.sets, name+".rb"))
		if err != nil {
			return err
		}
		if err := write(filepath.Join(work, "language", name+".tsv"), list); err != nil {
			return err
		}
		is, err := shared(list)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(filepath.Join(dir, name+".tsv"))
		if err != nil {
			return err
		}
		was, err := shared(b)
		if err != nil {
			return err
		}
		again[i] = verdict{sharedSum(was), sharedSum(is)}
		if again[i].older != again[i].language {
			found[i] = differences(pairs(was, is))
			if err := write(filepath.Join(work, "differences", name+".txt"), found[i]); err != nil {
				return err
			}
		}
		return loops(was, is, known)
	}); err != nil {
		return err
	}
	for i, name := range s.names {
		if found[i] != nil {
			head, _, _ := bytes.Cut(found[i], []byte("\n\n"))
			fmt.Printf("%s\n    %s\n", name, bytes.ReplaceAll(head, []byte("\n"), []byte("\n    ")))
		}
	}
	file := filepath.Join(kept, languageFile)
	if rewrite {
		return write(file, verdicts(s.names, again))
	}
	was, err := readVerdicts(file)
	if err != nil {
		return err
	}
	return judge(s.names, was, again)
}

// judge says which examples are not as the checksums kept say.
func judge(names []string, was map[string]verdict, again []verdict) error {
	other, same := 0, 0
	for i, name := range names {
		a, b := again[i], was[name]
		if a.older == a.language {
			same++
		}
		switch {
		case a == b:
			continue
		case a.older != b.older:
			fmt.Printf("DIFFERS %s: what the older program's list has of it, or what is taken out of that\n", name)
		case a.language == a.older:
			fmt.Printf("DIFFERS %s: the language now has the same notes as the older program\n", name)
		case b.language == b.older:
			fmt.Printf("DIFFERS %s: the language had the same notes as the older program, and has others now\n", name)
		default:
			fmt.Printf("DIFFERS %s: the language's notes are not what they were, nor the older program's\n", name)
		}
		// so that the line can be put right from what a workflow says, where the older program cannot be run
		fmt.Printf("    its line in %s would have %s and %s\n", languageFile, a.older, a.language)
		other++
	}
	fmt.Printf("%d of %d examples: the language has the same notes as the older program\n", same, len(names))
	if other > 0 {
		return fmt.Errorf(`%d examples are not as %s/%s says
    go run ./older language -work DIR   leaves every difference in DIR/differences
    go run ./older language -write      writes the checksums anew, when it is to be so`, other, kept, languageFile)
	}
	fmt.Println("and the others differ as they did")
	return nil
}

func verdicts(names []string, v []verdict) []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, "example\tSHA-256 of the older program's notes, as far as the language can say them\tthe language's\n")
	for i, name := range names {
		is := v[i].language
		if is == v[i].older {
			is = "the same"
		}
		fmt.Fprintf(&out, "%s\t%s\t%s\n", name, v[i].older, is)
	}
	return out.Bytes()
}

func readVerdicts(file string) (map[string]verdict, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	out := map[string]verdict{}
	for i, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if i == 0 {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 3 || len(f[1]) != 64 || f[2] != "the same" && len(f[2]) != 64 || f[1] == f[2] {
			return nil, fmt.Errorf("%s: line %d is not an example and its two checksums", file, i+1)
		}
		if f[2] == "the same" {
			f[2] = f[1]
		}
		out[f[0]] = verdict{f[1], f[2]}
	}
	if len(out) != examples {
		return nil, fmt.Errorf("%s: %d examples, not %d", file, len(out), examples)
	}
	return out, nil
}
