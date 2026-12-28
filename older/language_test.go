package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
)

// What is kept of the language is whole, and its older half is made from lists
// whose own checksums are kept beside it.
func TestTheVerdictsAreWhole(t *testing.T) {
	v, err := readVerdicts(languageFile)
	if err != nil {
		t.Fatal(err)
	}
	notes, err := readSums("notes.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for name := range notes {
		if _, ok := v[name]; !ok {
			t.Errorf("%s has no line", name)
		}
	}
}

// A made-up piece as the older program lists it, and as the language gives it.
const olderPiece = `thr+	main	run
ran	1	1	9
bpm	60.0	0.000000
bpm	90.0	0.000000
thr+	lead	loop
log	hello
log	a word of its own	warn
ev	0.000000	lead	3	f	echo	id=1,parent=0,bpm=90.0	1
ev	0.000000	lead	4	p	saw	n=60.0,amp=2.0,pan=0.0,r=0.66667,cutoff=80.0,bus=1,o_cutoff=80,o_release=1.0,o_wave=1,id=2	1
ev	0.000000	thread	5	s	kick	amp=1.0,pan=-0.0,rate=1.0,id=3	1
ev	0.500000	lead	6	c	saw	n=62.0,id=2	1
ev	4.864868	lead	4	p	saw	n=62.0,amp=0.0,pan=0.0,r=0.66667,cutoff=80.0,id=4	1
ev	4.864868	lead	3	fc	echo	id=1	1
cue	lead
err	7	lead	NoMethodError: no such word
log	too late to say when
ev	120.000000	lead	4	p	saw	n=62.0,amp=1.0,pan=0.0,r=0.66667,id=5	1
thr-	lead	loop
`

func languagePiece() []lang.Event {
	options := func(kv ...any) (out []lang.Option) {
		for i := 0; i < len(kv); i += 2 {
			out = append(out, lang.Option{Name: kv[i].(string), Value: kv[i+1].(float64)})
		}
		return out
	}
	third := 2.0 / 3
	return []lang.Event{
		{Kind: lang.EventTempo, Tempo: 90},
		{Kind: lang.EventSaid, Text: "hello"},
		{Kind: lang.EventSaid, Text: "with_fx :echo is not heard yet: its block plays without it"},
		{Kind: lang.EventNote, Part: "lead", Line: 5, Voice: "kick", Drum: "kick", Pitch: 60, Level: 1, Options: options("amp", 1.0, "pan", 0.0, "rate", 1.0)},
		{Kind: lang.EventNote, Part: "lead", Line: 4, Voice: "saw", Pitch: 60, Level: 1, Length: third, Options: options("amp", 2.0, "pan", 0.0, "release", third, "cutoff", 80.0, "wave", 1.0)},
		{At: 4.8648675, Kind: lang.EventNote, Part: "lead", Line: 4, Voice: "saw", Pitch: 62, Level: 0.001, Length: third, Options: options("amp", 0.0, "pan", 0.0, "release", third, "cutoff", 80.0)},
		{At: 5, Kind: lang.EventMistake, Part: "lead", Line: 7, Text: "NoMethodError: no such word"},
	}
}

func asList(t *testing.T, events []lang.Event) []line {
	t.Helper()
	var list strings.Builder
	for _, e := range events {
		l, err := olderLine(e)
		if err != nil {
			t.Fatal(err)
		}
		list.WriteString(l)
	}
	out, err := shared([]byte(list.String()))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestBothSayTheSame(t *testing.T) {
	was, err := shared([]byte(olderPiece))
	if err != nil {
		t.Fatal(err)
	}
	is := asList(t, languagePiece())
	if d := pairs(was, is); len(d) > 0 || sharedSum(was) != sharedSum(is) {
		t.Errorf("the same piece, and it differs:\n%s", differences(d))
	}
	if len(was) != 6 { // a tempo, three sounds, what was printed and a mistake
		t.Errorf("%d lines are left of it: %v", len(was), was)
	}
	if err := loops(was, is, map[string]bool{"lead": true}); err != nil {
		t.Error(err)
	}
	is[1].loop, is[2].loop, is[3].loop = "bass", "bass", "bass"
	if loops(was, is, map[string]bool{"lead": true}) == nil {
		t.Error("a sound of another loop is not told")
	}
}

// Each thing about a note that can be wrong is told, and as what it is.
func TestTheComparisonCanFail(t *testing.T) {
	was, err := shared([]byte(olderPiece))
	if err != nil {
		t.Fatal(err)
	}
	for want, change := range map[string]func(e []lang.Event) []lang.Event{
		"1 x another (note): note, from line 4":           func(e []lang.Event) []lang.Event { e[4].Pitch = 61; return e },
		"1 x another cutoff: note":                        func(e []lang.Event) []lang.Event { e[4].Options[3].Value = 80.00001; return e },
		"1 x another wave: note":                          func(e []lang.Event) []lang.Event { e[4].Options = e[4].Options[:4]; return e },
		"1 x another synth":                               func(e []lang.Event) []lang.Event { e[4].Voice = "beep"; return e },
		"1 x another time: note, from line 4, from 4.865": func(e []lang.Event) []lang.Event { e[5].At += 0.04; return e },
		"1 x only the older program has it: note":         func(e []lang.Event) []lang.Event { return append(e[:5:5], e[6]) },
		"1 x only the language has it: sample":            func(e []lang.Event) []lang.Event { return append(e, e[3]) },
		"1 x only the older program has it: mistake":      func(e []lang.Event) []lang.Event { return e[:6] },
		"1 x another text":                                func(e []lang.Event) []lang.Event { e[1].Text = "goodbye"; return e },
		"1 x another time: tempo":                         func(e []lang.Event) []lang.Event { e[0].At = 0.1; return e },
	} {
		is := asList(t, change(languagePiece()))
		got := string(differences(pairs(was, is)))
		if !strings.HasPrefix(got, want) || strings.Count(got[:strings.Index(got, "\n\n")], "\n") != 0 {
			t.Errorf("told as %q, not %q", got, want)
		}
		if sharedSum(was) == sharedSum(is) {
			t.Errorf("%s: the checksum is the same", want)
		}
	}
	late := asList(t, func() []lang.Event { e := languagePiece(); e[5].At += 0.04; return e }())
	if got := string(differences(pairs(was, late))); !strings.Contains(got, "later by 40.000 to 40.000 ms") && !strings.Contains(got, "later by 39.999 to 39.999 ms") {
		t.Errorf("late by 40 ms, and told as %q", got)
	}
}

// What susynth sounds a note by is held to the options it is made from.
func TestAnEventThatSaysTwoThings(t *testing.T) {
	for what, change := range map[string]func(*lang.Event){
		"level":  func(e *lang.Event) { e.Level = 0.5 },
		"length": func(e *lang.Event) { e.Length = 1 },
	} {
		e := languagePiece()[4]
		change(&e)
		if _, err := olderLine(e); err == nil || !strings.Contains(err.Error(), what) {
			t.Errorf("another %s than its options make: %v", what, err)
		}
	}
	for _, bad := range []string{
		"ev\t0.0\tl\t1\tp\tsaw\tn=60.0,zz=1.0\t1\n", "ev\t0.0\tl\t1\tmidi\tsaw\tn=60.0\t1\n", "new\tthing\n",
		"ev\t0.0\tl\t1\tp\tsaw\tn=60.0,o_res_slide=1.0\t1\n",
	} {
		if _, err := shared([]byte(bad)); err == nil {
			t.Errorf("%q is taken", bad)
		}
	}
}

func TestAHalfIsWrittenAsRubyWritesIt(t *testing.T) {
	for at, want := range map[float64]string{
		4.8648675: "4.864868", 8.1081125: "8.108112", 1.6216225: "1.621622", 14.594602500000004: "14.594602", 118.37844250000005: "118.378442",
		4.86486749999999: "4.864867", 8.10811250000001: "8.108113", 118.378442501: "118.378443", -0.0000025: "-0.000002", 0: "0.000000", 0.3333333333333333: "0.333333", 119.9999996: "120.000000",
	} {
		if got := when(at); got != want {
			t.Errorf("%v: %s, not %s", at, got, want)
		}
	}
}

// The verdict: as kept, and each way of not being so.
func TestTheVerdictCanFail(t *testing.T) {
	names := make([]string, examples)
	now := make([]verdict, examples)
	for i := range names {
		names[i] = fmt.Sprintf("made/up_%02d", i)
		now[i].older = sumOf([]byte{byte(i)})
		now[i].language = now[i].older
	}
	now[3].language = sumOf([]byte("late"))
	file := filepath.Join(t.TempDir(), languageFile)
	if err := os.WriteFile(file, verdicts(names, now), 0o644); err != nil {
		t.Fatal(err)
	}
	was, err := readVerdicts(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := judge(names, was, now); err != nil {
		t.Errorf("as it was, and told: %v", err)
	}
	for what, change := range map[string]func(){
		"a note that is not right":       func() { now[7].language = sumOf([]byte("x")) },
		"a wrong note that is other":     func() { now[3].language = sumOf([]byte("y")) },
		"a wrong note that is right now": func() { now[3].language = now[3].older },
		"another list of the older one":  func() { now[9].older = sumOf([]byte("z")) },
	} {
		kept := append([]verdict(nil), now...)
		change()
		if judge(names, was, now) == nil {
			t.Errorf("%s is not told", what)
		}
		copy(now, kept)
	}
}
