package language_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/lang/langtest"
	"github.com/CurtisD4q/susynth/kit/modwire"
	"github.com/CurtisD4q/susynth/kit/songmodel"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
)

// What every language is held to, as a reader.
func TestSonicPiIsALanguage(t *testing.T) {
	r := open(t)
	var sets []string
	for _, s := range songs {
		sets = append(sets, s.Code)
	}
	langtest.Check(t, r, sets...)
}

// And as one that gives its notes ahead of time: the same to the last bit,
// however they are asked for.
func TestTheNotesAreTheSameHoweverTheyAreAskedFor(t *testing.T) {
	langtest.CheckNotes(t, openLang, songs...)
}

// plays is what a set plays before a time, a line for each event.
func plays(t *testing.T, r reader, to float64) []string {
	t.Helper()
	var out []string
	for {
		g, err := r.Until(to, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range g.Events {
			at := strconv.FormatFloat(math.Round(e.At*1000)/1000, 'g', -1, 64)
			switch e.Kind {
			case lang.EventNote:
				out = append(out, fmt.Sprintf("%s %s %s %v", at, e.Part, e.Voice, e.Pitch))
			case lang.EventTempo:
				out = append(out, fmt.Sprintf("%s tempo %v", at, e.Tempo))
			default:
				out = append(out, fmt.Sprintf("%s %s %s: %s", at, e.Part, e.Kind, e.Text))
			}
		}
		if g.UpTo >= to {
			return out
		}
	}
}

// run runs a set at a beat a second, which these tests count in, but for what the set itself says.
func run(t *testing.T, r reader, x lang.Run) []lang.Mistake {
	t.Helper()
	x.Code = "use_bpm 60; " + x.Code
	m, err := r.Run(x)
	if err != nil {
		t.Fatalf("%v, of\n%s", err, x.Code)
	}
	return m
}

func same(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n  %s\nwant\n  %s", what, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestASetIsRead(t *testing.T) {
	r := open(t)
	for _, c := range []struct{ code, parts, comments, more string }{
		{"play 60", "main 1-1", "", "tempo 0"},
		{"use_bpm 120\nuse_synth :saw\n", "", "", "tempo 120"},
		{"# one\nlive_loop :a do\n  # two\n  sample :bd_haus\n  sleep 1\nend\n\nplay 1\nplay 2\nlive_loop :b do sleep 1 end\n", "a 2-6, main 8-9, b 10-10", "1 one, 3 two", "tempo 0, bd_haus"},
		{"in_thread name: :named do\n  sleep 1\nend\nin_thread do\n  play 1\nend\nlive_loop(:x, sync: :y) { sleep 1 }\n", "named 1-3, main 4-5, x 7-7", "", "tempo 0"},
		{"live_loop :out do\n  play 1\n  live_loop :in do\n    sleep 1\n  end\n  sleep 1\nend\n", "out 1-2, in 3-5", "", "tempo 0"},
		{"live_loop :a do\n sleep 1\nend\nlive_loop :a do\n sleep 2\nend\n", "a 4-6", "", "tempo 0"},
		{"x = <<~T\n  # not a comment\nT\n# a comment\nputs \"# nor this\"", "", "4 a comment", "tempo 0"},
		{"live_loop :\"a b\" do\n  play \"#{1 + 1}\".to_i\n  sleep 1\nend", "a b 1-4", "", "tempo 0"},
		{"with_fx :echo do\n  live_loop :far do\n    sleep 1\n  end\nend", "far 2-4", "", "tempo 0"},
		// as it is typed: what Ruby cannot read still has its loops
		{"use_bpm 90\nlive_loop :a do\n  play 60,\n  sleep 1\n\nlive_loop :b do\n  sleep 1\nend\n", "a 2-4, b 6-7", "", "tempo 90, 4 wrong"},
	} {
		got := r.Read(c.code)
		var parts, comments, more []string
		for _, p := range got.Parts {
			parts = append(parts, fmt.Sprintf("%s %d-%d", p.Name, p.First, p.Last))
		}
		for _, x := range got.Comments {
			comments = append(comments, fmt.Sprintf("%d %s", x.Line, x.Text))
		}
		more = append(append(more, fmt.Sprint("tempo ", got.Tempo)), got.Samples...)
		for _, m := range got.Mistakes {
			more = append(more, fmt.Sprintf("%d wrong", m.Line))
		}
		slices.Sort(parts)
		want := strings.Split(c.parts, ", ")
		slices.Sort(want)
		if strings.Join(parts, ", ") != strings.Join(want, ", ") || strings.Join(comments, ", ") != c.comments || strings.Join(more, ", ") != c.more {
			t.Errorf("%s\nreads as %v; %v; %v", c.code, parts, comments, more)
		}
	}
}

// What of Sonic Pi's is not here to be played is said, once, and its notes are given.
func TestWhatIsNotHereIsSaid(t *testing.T) {
	r := open(t)
	const set = "use_synth :piano\nplay 60\nsample :bd_haus\nsample [:hat_bdu].first\nsynth [:kalimba].first\nsample :bd_tek\nsynth :beep\nsleep 1\nsample :bd_haus"
	texts := func(m []lang.Mistake) (out []string) {
		for _, x := range m {
			out = append(out, fmt.Sprintf("%d %v %s", x.Line, x.Warning, x.Text))
		}
		return out
	}
	if got := texts(run(t, r, lang.Run{Code: set})); len(got) != 0 {
		t.Errorf("with susynth's own voice: %q", got)
	}
	same(t, "what is not here", texts(run(t, r, lang.Run{Code: set, Afresh: true, Voices: []string{"beep"}, Samples: []string{"bd_tek"}})), []string{
		"1 true the synth :piano isn't in this module; it is silent",
		"3 true the sample :bd_haus isn't in this module; it is silent",
	})
	// that these are Sonic Pi's, and no fault of the set's, is said beside the words, and of a name that is nobody's not
	run(t, r, lang.Run{Code: set + "\nsample :nosuch\nsynth :nobody", Afresh: true, Voices: []string{"beep"}, Samples: []string{"bd_tek"}})
	if n, all := strings.Count(string(*r.raw), `"Absent":true`), strings.Count(string(*r.raw), `"Warning":true`); n != 2 || all != 4 {
		t.Errorf("%d of %d are said to be absent: %s", n, all, *r.raw)
	}
	run(t, r, lang.Run{Code: set, Afresh: true, Voices: []string{"beep"}, Samples: []string{"bd_tek"}})
	var said, notes []string
	for _, e := range plays(t, r, 2) {
		if strings.Contains(e, "isn't in") {
			said = append(said, e)
		} else if !strings.Contains(e, "tempo") {
			notes = append(notes, e)
		}
	}
	if len(said) != 2 || !strings.Contains(said[0], "sample :hat_bdu") || !strings.Contains(said[1], "synth :kalimba") {
		t.Errorf("as it plays: %q", said)
	}
	if len(notes) != 7 {
		t.Errorf("%d notes: %q", len(notes), notes)
	}
	// what a comment does in susynth is said to be one's, and the set plays on
	run(t, r, lang.Run{Code: "bus :rep, :echo, phase: 0.5\nbus :rep, :reverb\nsend :rep, 0.4\nplay 60\nuse_synth :sfz, file: \"~/x/piano.sfz\"\nplay 61", At: 2, Afresh: true, Voices: []string{"beep"}})
	same(t, "a bus, and an instrument", plays(t, r, 4), []string{"2 tempo 60",
		"2 main said: bus and send do nothing here: a bus is made in a comment, as # bus rep echo, and # NAME sends 0.3 to rep sends a loop to it", "2 main beep 60",
		"2 main said: synth :sfz is silent here: an instrument is given to a loop in a comment, as # NAME plays sfz piano", "2 main sfz 61"})
}

// A mistake is said where it is, and what is not heard yet is said too.
func TestWhatIsSaidOfASet(t *testing.T) {
	r := open(t)
	if m := r.Read("play 60\nlive_loop :a do\n  play 1\n").Mistakes; len(m) != 1 || m[0].Line != 4 && m[0].Line != 3 || m[0].Text != "a do, if or def is missing its end" {
		t.Errorf("a missing end: %+v", m)
	}
	ask := func(what, code string) string {
		a, err := r.Ask(modwire.Question{Ask: what, Code: code})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, m := range a.Mistakes {
			out = append(out, fmt.Sprintf("%d %v %s", m.Line, m.Warning, m.Text))
		}
		return strings.Join(out, "\n")
	}
	const set = "use_synth :saww\nsample :bd_house\nwith_fx :reverb do\n  play 60\nend\nsample :bd_haus\nlive_audio :mic"
	// which samples of the person's own there are it is not told here
	if got := ask(modwire.AskMistakes, set); got != "1 true there is no synth :saww: it is silent" {
		t.Errorf("mistakes:\n%s", got)
	}
	if got := ask(modwire.AskHints, set); got != "7 true what comes in from outside is not heard here: live_audio and the synth :sound_in are silent" {
		t.Errorf("hints:\n%s", got)
	}
	if _, err := r.Ask(modwire.Question{Ask: "sing"}); err == nil || !strings.Contains(err.Error(), "does not answer") {
		t.Errorf("a question that is none: %v", err)
	}
}

// namer is the reader with the names of effects it gives, as susynth has it.
type namer struct {
	reader
	t *testing.T
}

func (n namer) FXNames() []string {
	a, err := n.Ask(modwire.Question{Ask: modwire.AskFXNames, Effects: []string{"reverb", "another_modules"}})
	if err != nil {
		n.t.Fatal(err)
	}
	return a.Names
}

// A set's comments put a loop or a bus through an effect by its name: the ones
// this module has, and what susynth says others bring.
func TestASetNamesTheEffects(t *testing.T) {
	r := open(t)
	a, err := r.Ask(modwire.Question{Ask: modwire.AskDescribe})
	if err != nil || !slices.Contains(a.Can, modwire.CanFXNames) {
		t.Errorf("it can %q (%v)", a.Can, err)
	}
	n := namer{r, t}
	want := append(effects.Source.Names(), "another_modules")
	slices.Sort(want)
	if got := n.FXNames(); !slices.Equal(got, want) {
		t.Errorf("the effects it names are %q, want %q", got, want)
	}
	set := songmodel.For(n, "# drums through echo phase 0.25 mix 0.6\n# bus hall reverb room 0.8\n# drums sends 0.8 to hall\n# drums through Some Plug-in\nlive_loop :drums do\n  sample :bd_tek\n  sleep 1\nend")
	if len(set.Plugs) != 2 || !set.Plugs[0].Builtin || set.Plugs[0].Name != "echo" || set.Plugs[0].Opts["phase"] != 0.25 || set.Plugs[1].Builtin {
		t.Errorf("a loop goes through %+v", set.Plugs)
	}
	if len(set.Buses) != 1 || set.Buses[0].FX != "reverb" || set.Buses[0].Bad != "" || len(set.Sends) != 1 || set.Sends[0].Bus != "hall" {
		t.Errorf("its buses are %+v, and what is sent %+v", set.Buses, set.Sends)
	}
}

func TestAChangeIsTakenInTime(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "live_loop :a do\n  play 60 + tick\n  sleep 1\nend\nlive_loop :gone do\n  play 1\n  sleep 1\nend\nin_thread do\n  9.times { play 2; sleep 1 }\nend"})
	run(t, r, lang.Run{At: 2.5, Code: "use_bpm 120\nlive_loop :a do\n  play 80 + tick\n  sleep 1\nend\nlive_loop :new do\n  play 3\n  sleep 1\nend"})
	same(t, "a loop goes on with its count, what is gone ends, and what is new starts", plays(t, r, 4), []string{
		"0 tempo 60", "0 a beep 60", "0 gone beep 1", "0 main beep 2",
		"1 a beep 61", "1 gone beep 1", "1 main beep 2",
		"2 a beep 62", "2 gone beep 1", "2 main beep 2",
		"2.5 tempo 120", "2.5 new beep 3",
		"3 a beep 83", "3 new beep 3", "3.5 a beep 84", "3.5 new beep 3",
	})
	// a version that fails: the last that worked comes back, in its place, and what is wrong is said
	run(t, r, lang.Run{At: 4, Code: "use_bpm 120\nlive_loop :a do\n  play 20 + tick\n  sleep 0.75\n  nil.sing\n  sleep 0.25\nend"})
	same(t, "a version that fails", plays(t, r, 6.6), []string{"4 tempo 120", "4 a beep 25",
		"4.375 a mistake: live_loop :a: NoMethodError: undefined method 'sing' for nil",
		"4.375 a said: :a went back to the version that worked", "4.5 a beep 86", "5 a beep 87", "5.5 a beep 88", "6 a beep 89", "6.5 a beep 90"})
	// stopped, it plays again with the next run, as new
	if err := r.Stop(7, "a"); err != nil {
		t.Fatal(err)
	}
	run(t, r, lang.Run{At: 8, Code: "live_loop :a do\n  play 60 + tick\n  sleep 1\nend"})
	same(t, "stopped and run again", plays(t, r, 10), []string{"8 tempo 60", "8 a beep 60", "9 a beep 61"})
}

// A set that is run again changes a loop as Sonic Pi does: the round that has begun is played to its end, and the next has the
// new code; the loop is the one it was. Each of these was run by Sonic Pi's own code (68a38d0) too, and gave the same, but for
// the four at the end, where this module is otherwise, on purpose (README.md).
func TestALoopChangesAsItsRoundEnds(t *testing.T) {
	two := func(a, b int) string {
		return fmt.Sprintf("live_loop :a do\n  play %d\n  sleep 1\n  play %d\n  sleep 1\nend\n", a, b)
	}
	type then struct {
		at   float64
		code string
	}
	for _, c := range []struct {
		what, code string
		then       []then
		to         float64
		want       []string
	}{
		{"in a round", two(60, 61), []then{{2.5, two(70, 71)}}, 6, []string{"0 tempo 60", "0 a beep 60", "1 a beep 61", "2 a beep 60", "2.5 tempo 60", "3 a beep 61", "4 a beep 70", "5 a beep 71"}},
		{"at the moment a round begins, that round has it", two(60, 61), []then{{4, two(70, 71)}}, 6, []string{"0 tempo 60", "0 a beep 60", "1 a beep 61", "2 a beep 60", "3 a beep 61", "4 tempo 60", "4 a beep 70", "5 a beep 71"}},
		{"twice within a round, the last counts", two(60, 61), []then{{2.3, two(70, 71)}, {3.2, two(80, 81)}}, 6, []string{"0 tempo 60", "0 a beep 60", "1 a beep 61", "2 a beep 60", "2.3 tempo 60", "3 a beep 61", "3.2 tempo 60", "4 a beep 80", "5 a beep 81"}},
		{"the same again", two(60, 61), []then{{2.5, two(60, 61)}}, 6, []string{"0 tempo 60", "0 a beep 60", "1 a beep 61", "2 a beep 60", "2.5 tempo 60", "3 a beep 61", "4 a beep 60", "5 a beep 61"}},
		{"one that waits in a sync", "live_loop :b do\n  sync :go\n  play 60\nend\nlive_loop :g do\n  sleep 2\n  cue :go\nend", []then{{1.5, "live_loop :b do\n  sync :go\n  play 70\nend\nlive_loop :g do\n  sleep 2\n  cue :go\nend"}}, 5, []string{"0 tempo 60", "1.5 tempo 60", "2 b beep 60", "4 b beep 70"}},
		{"one that has not begun", "live_loop :b, sync: :go do\n  play 60\n  sleep 1\nend\nlive_loop :g do\n  sleep 2\n  cue :go\nend", []then{{1.5, "live_loop :b, sync: :go do\n  play 70\n  sleep 1\nend\nlive_loop :g do\n  sleep 2\n  cue :go\nend"}}, 4, []string{"0 tempo 60", "1.5 tempo 60", "2 b beep 70", "3 b beep 70"}},
		{"its ticks and its chances go on", "live_loop :a do\n  play 60 + tick + rand_i(2) * 100\n  sleep 1\nend", []then{{1.5, "live_loop :a do\n  play 80 + tick + rand_i(2) * 100\n  sleep 1\nend"}}, 5, []string{"0 tempo 60", "0 a said: what is left to chance is not as in Sonic Pi: this module's own tables of random numbers play. Its page says how to have Sonic Pi's", "0 a beep 160", "1 a beep 61", "1.5 tempo 60", "2 a beep 182", "3 a beep 83", "4 a beep 184"}},
		{"what it uses goes on", "live_loop :a do\n  use_synth :saw\n  play 60\n  sleep 1\nend", []then{{0.5, "live_loop :a do\n  play 70\n  sleep 1\nend"}}, 3, []string{"0 tempo 60", "0 a saw 60", "0.5 tempo 60", "1 a saw 70", "2 a saw 70"}},
		{"what it calls is new at once", "define(:f) { play 60 }\nlive_loop :a do\n  f\n  sleep 1\n  f\n  sleep 1\nend", []then{{2.5, "define(:f) { play 70 }\nlive_loop :a do\n  f\n  sleep 1\n  f\n  sleep 1\nend"}}, 5, []string{"0 tempo 60", "0 a beep 60", "1 a beep 60", "2 a beep 60", "2.5 tempo 60", "3 a beep 70", "4 a beep 70"}},
		{"a thread with a name plays on", "in_thread name: :t do\n  4.times { play 60; sleep 1 }\nend", []then{{1.5, "in_thread name: :t do\n  4.times { play 70; sleep 1 }\nend"}}, 6, []string{"0 tempo 60", "0 t beep 60", "1 t beep 60", "1.5 tempo 60", "2 t beep 60", "3 t beep 60"}},
		{"what a loop has begun plays on", "live_loop :a do\n  in_thread { 4.times { play 60; sleep 0.5 } }\n  sleep 2\nend", []then{{0.7, "live_loop :a do\n  in_thread { 4.times { play 70; sleep 0.5 } }\n  sleep 2\nend"}}, 3, []string{"0 tempo 60", "0 a beep 60", "0.5 a beep 60", "0.7 tempo 60", "1 a beep 60", "1.5 a beep 60", "2 a beep 70", "2.5 a beep 70"}},
		{"a loop in a loop", "live_loop :a do\n  live_loop(:b) { play 50; sleep 1 }\n  play 60\n  sleep 2\nend", []then{{2.7, "live_loop :a do\n  live_loop(:b) { play 51; sleep 1 }\n  play 70\n  sleep 2\nend"}}, 6, []string{"0 tempo 60", "0 a beep 60", "0 b beep 50", "1 b beep 50", "2 a beep 60", "2 b beep 50", "2.7 tempo 60", "3 b beep 50", "4 a beep 70", "4 b beep 51", "5 b beep 51"}},
		{"whether its rounds are told", "live_loop(:a, auto_cue: false) { sleep 1 }\nlive_loop(:b) { sync :a; play 40 }", []then{{1.5, "live_loop(:a) { sleep 1 }\nlive_loop(:b) { sync :a; play 40 }"}}, 4, []string{"0 tempo 60", "1.5 tempo 60", "2 b beep 40", "3 b beep 40"}},
		{"one that waits for a loop that is gone", "live_loop(:a) { play 50; sleep 1 }\nlive_loop(:b) { sync :a; play 60 }", []then{{2, "live_loop(:c) { play 52; sleep 1 }\nlive_loop(:b) { sync :c; play 62 }"}}, 5, []string{"0 tempo 60", "0 a beep 50", "1 a beep 50", "1 b beep 60", "2 tempo 60", "2 c beep 52", "3 c beep 52", "3 b beep 62", "4 c beep 52", "4 b beep 62"}},
		{"the synth and the effects above it", "use_synth :saw\n" + two(60, 61), []then{{0.5, "use_synth :tri\nwith_fx(:echo) do\n" + two(70, 71) + "end"}, {2.5, "use_synth :tri\nwith_fx(:echo) do\n" + two(80, 81) + "end"}}, 5, []string{"0 tempo 60", "0 a saw 60", "0.5 tempo 60", "0.5 main said: with_fx :echo is not heard with susynth's own voice: its block plays without it", "0.5 main effect: ", "0.5 main effect-end: ", "1 a saw 61", "2 a said: :a plays on with the synth and the effects it began with, as in Sonic Pi: to hear the new, stop the loop or play from the start", "2 a saw 70", "2.5 tempo 60", "2.5 main said: with_fx :echo is not heard with susynth's own voice: its block plays without it", "2.5 main effect: ", "2.5 main effect-end: ", "3 a saw 71", "4 a saw 80"}},
		{"the tempo above it", two(60, 61), []then{{0.5, "use_bpm 120\n" + two(70, 71)}}, 4, []string{"0 tempo 60", "0 a beep 60", "0.5 tempo 120", "1 a beep 61", "2 a beep 70", "2.5 a beep 71", "3 a beep 70", "3.5 a beep 71"}},
		{"a loop that is gone", two(60, 61) + "live_loop :b do\n  play 40\n  sleep 1\nend", []then{{0.5, two(60, 61)}}, 3, []string{"0 tempo 60", "0 a beep 60", "0 b beep 40", "0.5 tempo 60", "1 a beep 61", "2 a beep 60"}},
		{"what plays outside a loop", "4.times { play 60; sleep 1 }", []then{{1.5, "4.times { play 70; sleep 1 }"}}, 4, []string{"0 tempo 60", "0 main beep 60", "1 main beep 60", "1.5 tempo 60", "1.5 main beep 70", "2.5 main beep 70", "3.5 main beep 70"}},
		{"one that goes wrong after a round", two(60, 61), []then{{0.5, "live_loop :a do\n  play 70\n  sleep 1\n  nil.sing if tick == 1\nend"}}, 6, []string{"0 tempo 60", "0 a beep 60", "0.5 tempo 60", "1 a beep 61", "2 a beep 70", "3 a beep 70", "4 a mistake: live_loop :a: NoMethodError: undefined method 'sing' for nil"}},
		{"a new one that goes wrong at once", two(60, 61), []then{{0.5, "live_loop :a do\n  nil.sing\n  play 70\n  sleep 1\nend"}}, 5, []string{"0 tempo 60", "0 a beep 60", "0.5 tempo 60", "1 a beep 61", "2 a mistake: live_loop :a: NoMethodError: undefined method 'sing' for nil", "2 a said: :a went back to the version that worked", "2 a beep 60", "3 a beep 61", "4 a beep 60"}},
		{"a new one that goes wrong", two(60, 61), []then{{0.5, "live_loop :a do\n  play 70\n  sleep 1\n  nil.sing\nend"}}, 6, []string{"0 tempo 60", "0 a beep 60", "0.5 tempo 60", "1 a beep 61", "2 a beep 70", "3 a mistake: live_loop :a: NoMethodError: undefined method 'sing' for nil", "3 a said: :a went back to the version that worked", "4 a beep 60", "5 a beep 61"}},
	} {
		r := open(t)
		run(t, r, lang.Run{Code: c.code, Tempo: 60})
		for _, n := range c.then {
			run(t, r, lang.Run{Code: n.code, Tempo: 60, At: n.at})
		}
		same(t, c.what, plays(t, r, c.to), c.want)
		if strings.Contains(c.then[0].code, "use_bpm") {
			continue
		}
		// the same where the set names no tempo, and so goes at 120: all of it in half the time
		r, twice := open(t), []string(nil)
		for _, l := range c.want {
			at, what, _ := strings.Cut(l, " ")
			sec, _ := strconv.ParseFloat(at, 64)
			twice = append(twice, strconv.FormatFloat(math.Round(sec*500)/1000, 'g', -1, 64)+" "+strings.Replace(what, "tempo 60", "tempo 120", 1))
		}
		for _, n := range append([]then{{0, c.code}}, c.then...) {
			if _, err := r.Run(lang.Run{Code: n.code, Tempo: 120, At: n.at / 2}); err != nil {
				t.Fatal(err)
			}
		}
		same(t, c.what+", with no tempo named", plays(t, r, c.to/2), twice)
		// and as it is, where a line of the program's has the tempo (# bpm 60)
		r = open(t)
		for _, n := range append([]then{{0, c.code}}, c.then...) {
			if _, err := r.Run(lang.Run{Code: n.code, Tempo: 60, At: n.at}); err != nil {
				t.Fatal(err)
			}
		}
		same(t, c.what+", with the program's tempo", plays(t, r, c.to), c.want)
	}
}

// A set that names no tempo goes at 120 from the moment it is run, however long another has played, and so does one that
// named a tempo and names none any more.
func TestASetWithNoTempoThatIsRunLater(t *testing.T) {
	loop := func(name string, note int) string {
		return fmt.Sprintf("live_loop :%s do\n  play %d\n  sleep 1\nend\n", name, note)
	}
	for _, c := range []struct {
		what, before, code string
		at, to             float64
		want               []string
	}{
		{"a loop is added", loop("a", 60), loop("a", 60) + loop("b", 70), 12.2, 13.4, []string{"12.2 tempo 120", "12.2 b beep 70", "12.5 a beep 60", "12.7 b beep 70", "13 a beep 60", "13.2 b beep 70"}},
		{"what is outside the loops", loop("a", 60), loop("a", 60) + "3.times { play 50; sleep 0.5 }", 4.29, 5.2, []string{"4.29 tempo 120", "4.29 main beep 50", "4.5 a beep 60", "4.54 main beep 50", "4.79 main beep 50", "5 a beep 60"}},
		{"nothing played before", "", loop("a", 60), 4.29, 5.5, []string{"4.29 tempo 120", "4.29 a beep 60", "4.79 a beep 60", "5.29 a beep 60"}},
		{"it named one before", "use_bpm 60\n" + loop("a", 60), loop("a", 60) + loop("b", 70), 4.3, 6.5, []string{"4.3 tempo 120", "4.3 b beep 70", "4.8 b beep 70", "5 a beep 60", "5.3 b beep 70", "5.5 a beep 60", "5.8 b beep 70", "6 a beep 60", "6.3 b beep 70"}},
		{"it names one now", loop("a", 60), "use_bpm 60\n" + loop("a", 60), 4.3, 7, []string{"4.3 tempo 60", "4.5 a beep 60", "5.5 a beep 60", "6.5 a beep 60"}},
	} {
		r := open(t)
		var played []string
		if c.before != "" {
			if _, err := r.Run(lang.Run{Code: c.before, Tempo: 120}); err != nil {
				t.Fatal(err)
			}
			played = plays(t, r, c.at)
		}
		if _, err := r.Run(lang.Run{Code: c.code, Tempo: 120, At: c.at}); err != nil {
			t.Fatal(err)
		}
		if c.before != "" && len(played) < 5 {
			t.Errorf("%s: before it %q played", c.what, played)
		}
		same(t, c.what, plays(t, r, c.to), c.want)
	}
}

// Sets that name no tempo, or name one later, and are changed as they play: at the 120 that such a set has, and at one that susynth
// gives (# bpm). The notes in testdata/run-later.json are those that Sonic Pi's own language (68a38d0) gives when it is run at the same
// moments, with what is on purpose otherwise here done to it: what is taken out ends, and a loop takes the set's new tempo at its next round.
// And what each is in the end, begun afresh at a later moment, is what it is from 0, so much later.
func TestSetsWithoutATempoAreAsInSonicPi(t *testing.T) {
	type run struct {
		At, Tempo float64
		Code      string
	}
	var sets []struct {
		run
		What, Notes string
		Then        []run
	}
	b, err := os.ReadFile("testdata/run-later.json")
	if err == nil {
		err = json.Unmarshal(b, &sets)
	}
	if err != nil || len(sets) == 0 {
		t.Fatal(len(sets), err)
	}
	type note struct{ at, pitch float64 }
	notes := func(r reader, from, to float64) (out []note) {
		for up := 0.0; up < to; {
			g, err := r.Until(to, 0)
			if err != nil {
				t.Fatal(err)
			}
			for up = g.UpTo; len(g.Events) > 0; g.Events = g.Events[1:] {
				if e := g.Events[0]; e.Kind == lang.EventNote && e.At < to-0.01 {
					out = append(out, note{e.At - from, e.Pitch})
				}
			}
		}
		return out
	}
	alike := func(what string, got, want []note) {
		t.Helper()
		for _, l := range [][]note{got, want} { // two at one moment are in no order
			slices.SortFunc(l, func(a, b note) int {
				return cmp.Or(cmp.Compare(math.Round(a.at*250), math.Round(b.at*250)), cmp.Compare(a.pitch, b.pitch))
			})
		}
		if !slices.EqualFunc(got, want, func(a, b note) bool { return math.Abs(a.at-b.at) < 0.0012 && a.pitch == b.pitch }) {
			t.Errorf("%s:\n  %.4v\nwant\n  %.4v", what, got, want)
		}
	}
	for _, s := range sets {
		r := open(t)
		for _, n := range append([]run{s.run}, s.Then...) {
			if _, err := r.Run(lang.Run{Code: n.Code, At: n.At, Tempo: n.Tempo}); err != nil {
				t.Fatal(err)
			}
		}
		var want []note
		for _, f := range strings.Fields(s.Notes) {
			var n note
			if _, err := fmt.Sscanf(f, "%g:%g", &n.at, &n.pitch); err != nil {
				t.Fatal(err)
			}
			want = append(want, n)
		}
		alike(s.What, notes(r, 0, 9), want)

		last := s.Then[len(s.Then)-1]
		var first []note
		for _, at := range []float64{0, 0.25, 4.29, 61.37} {
			r := open(t)
			if _, err := r.Run(lang.Run{Code: last.Code, At: at, Tempo: last.Tempo, Afresh: true}); err != nil {
				t.Fatal(err)
			}
			got := notes(r, at, at+5)
			if at == 0 {
				first = got
				continue
			}
			alike(fmt.Sprintf("%s, begun at %g", s.What, at), got, slices.Clone(first))
		}
	}
}

// Whether a sync is in time for the cue that comes as it does is, in Sonic Pi, a matter of the last bit of a time: four
// quarters of a beat end a little before or after one whole, by the tempo. Each of these is as Sonic Pi's own code has it.
func TestQuartersAndWholes(t *testing.T) {
	for _, c := range []struct {
		tempo, sleeps int
		want          int // notes in 11.95 seconds
	}{{60, 4, 24}, {60, 8, 48}, {75, 4, 28}, {75, 8, 112}, {90, 4, 36}, {90, 8, 136}, {100, 4, 40}, {100, 8, 80}, {125, 4, 96}, {125, 8, 192}, {130, 4, 100}, {130, 8, 200}, {140, 4, 56}, {140, 8, 112}, {180, 4, 140}, {180, 8, 143}} {
		r := open(t)
		run(t, r, lang.Run{Code: fmt.Sprintf("use_bpm %d\nlive_loop(:a) { sleep 1 }\nlive_loop :b do\n  sync :a\n  %d.times { play 60; sleep 1.0 / %d }\nend", c.tempo, c.sleeps, c.sleeps)})
		n := 0
		for _, l := range plays(t, r, 11.95) {
			if strings.HasSuffix(l, "beep 60") {
				n++
			}
		}
		if n != c.want {
			t.Errorf("at %d, %d to a beat: %d notes, and not %d", c.tempo, c.sleeps, n, c.want)
		}
	}
}

// Run afresh, nothing a set left behind is there: not what it defined, nor
// what it kept.
func TestAfreshForgets(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "define(:riff) { 1 }\ndef tune = 2\nKEY = 3\nset :kept, 4\nrequire 'json'\nJSON.generate(1)\nplay riff + tune + KEY + get(:kept)"})
	same(t, "first", plays(t, r, 1), []string{"0 tempo 60", "0 main beep 10"})
	for i, code := range []string{"play riff", "play tune", "play KEY", "play JSON.generate(1).to_i"} {
		run(t, r, lang.Run{Code: code, At: float64(i + 1), Afresh: true})
		if got := plays(t, r, float64(i+2)); len(got) != 2 || !strings.Contains(got[1], "NameError") {
			t.Errorf("%s afresh: %q", code, got)
		}
	}
	run(t, r, lang.Run{Code: "require 'json'\nplay JSON.generate(get(:kept) || 7).to_i", At: 5, Afresh: true})
	same(t, "afresh", plays(t, r, 6), []string{"5 tempo 60", "5 main beep 7"})
}

// A set that runs on stops itself, or the loop that does, and no more. What
// it does not find a bound for in Ruby (one long sum) is susynth's to end.
func TestWhatRunsOnIsStopped(t *testing.T) {
	const beside = "\nlive_loop :beside do\n  play 9\n  sleep 1\nend\n"
	for what, c := range map[string]struct{ code, says string }{
		"a loop with no sleep":       {"live_loop :a do\n  play 60\nend", "did not sleep"},
		"while true":                 {"live_loop :a do\n  while true; end\nend", "did not sleep"},
		"x while true":               {"live_loop :a do\n  x = 1; x = [x] while true\n  sleep 1\nend", "did not sleep"},
		"until, for and begin":       {"live_loop :a do\n  x = 0\n  begin; x += 1; end until x > 5\n  for y in 1..3 do x += y end\n  raise 'twelve' if x == 12\nend", "twelve"},
		"for ever":                   {"live_loop :a do\n  for y in 1..Float::INFINITY do\n  end\nend", "did not sleep"},
		"sleep 0":                    {"live_loop :a do\n  sleep 0\nend", "did not sleep"},
		"900 MB in a text":           {"live_loop :a do\n  x = 'a' * 900_000_000\n  sleep 1\nend", "memory is full"},
		"a list with no end":         {"live_loop :a do\n  x = []\n  loop { x << 1 }\nend", "did not sleep"},
		"a thread each millisecond":  {"live_loop :a do\n  in_thread { sleep 999 }\n  sleep 0.001\nend", "more than 300 threads"},
		"code in a text, no sleep":   {"live_loop :a do\n  eval 'loop { }'\nend", "did not sleep"},
		"a call that never comes up": {"def deep = deep\nlive_loop :a do\n  deep\n  sleep 1\nend", "a: "},
	} {
		r := open(t)
		run(t, r, lang.Run{Code: c.code + beside})
		got := plays(t, r, 3)
		wrong, on := 0, 0
		for _, l := range got {
			if strings.Contains(l, "mistake") && strings.Contains(l, c.says) {
				wrong++
			}
			if strings.HasSuffix(l, "beside beep 9") {
				on++
			}
		}
		if wrong == 0 || on != 3 {
			t.Errorf("%s: %d times said, and %d of the 3 notes beside it, in %.900q", what, wrong, on, got)
		}
	}
}

// A loop that does more in a second than there is time to work out is stopped,
// and said, with its line; the rest plays on in its time, and what is run after it
// plays from its moment. It goes by what the set does: the same however it is asked.
func TestALoopThatDoesTooMuchIsStopped(t *testing.T) {
	const beside = "live_loop :beside do\n  play 9\n  sleep 0.25\nend\n"
	const says = "it plays and sleeps more often than there is time to work out, so it is stopped: make its sleeps longer"
	for what, c := range map[string]struct {
		code, name string
		line       int
	}{
		"a very short sleep":     {"live_loop :a do\n  play 60, release: 0.1\n  sleep 0.0001\nend", "live_loop :a: ", 5},
		"many notes, no pause":   {"live_loop :a do\n  900.times { play 60 }\n  sleep 0.1\nend", "live_loop :a: ", 5},
		"a thread each time":     {"live_loop :a do\n  in_thread { 60.times { play 60; sleep 0.0001 } }\n  sleep 0.01\nend", "live_loop :a: ", 5},
		"not in a loop of its":   {"sleep 0.5\nloop do\n  play 60\n  sleep 0.0001\nend", "", 8},
		"beside its own threads": {"in_thread do\n  loop do\n    play 60\n    sleep 0.0001\n  end\nend\n8.times { play 50; sleep 0.5 }", "", 8},
		"threads that go on":     {"define :again do\n  play 60\n  in_thread { sleep 0.0005; again }\nend\nagain", "", 7},
		"a version that does so": {"live_loop :a do\n  9000.times { play 60; sleep 0.0001 }\nend", "live_loop :a: ", 5},
	} {
		r, shut := opens(t)
		if strings.Contains(what, "version") { // the one that worked comes back
			run(t, r, lang.Run{Code: beside + "live_loop :a do\n  play 50\n  sleep 0.5\nend"})
		}
		run(t, r, lang.Run{Code: beside + c.code, At: 0.1})
		wrong, on, back, most := 0, 0, 0, 0
		for at := 0.0; at < 4; {
			g, err := r.Until(4, 0)
			if err != nil {
				t.Fatal(what, err)
			}
			for _, e := range g.Events {
				switch {
				case e.Kind == lang.EventMistake && e.Text == c.name+says && e.Line == c.line:
					wrong++
				case e.Kind == lang.EventMistake:
					t.Errorf("%s: line %d: %s", what, e.Line, e.Text)
				case e.Kind == lang.EventNote && e.Part == "beside":
					on++
				case e.Kind == lang.EventNote && e.Pitch == 50 && e.At > 3:
					back++
				case e.Kind == lang.EventNote:
					most++
				}
			}
			at = g.UpTo
		}
		if wrong != 1 || on < 15 || most > 6000 || (back > 0) != (strings.Contains(what, "version") || strings.Contains(what, "beside")) {
			t.Errorf("%s: %d times said, %d notes beside it, %d of its own, %d of the version before", what, wrong, on, most, back)
		}
		run(t, r, lang.Run{Code: beside, At: 4})
		if got := plays(t, r, 5); len(got) != 5 {
			t.Errorf("%s: and a good set plays %q", what, got)
		}
		shut()
	}
	// eight at once are stopped together, and so are fifty threads: the drums do not
	// wait for each in turn
	for what, code := range map[string]string{
		"eight loops":   "8.times do |i|\n  live_loop \"a#{i}\" do\n    play 60\n    sleep 0.0001\n  end\nend",
		"fifty threads": "50.times { in_thread { loop { play 60; sleep 0.0001 } } }",
	} {
		r, shut := opens(t)
		run(t, r, lang.Run{Code: beside + code})
		wrong, last, most := 0, 0.0, 0
		for _, l := range plays(t, r, 4) {
			at, _ := strconv.ParseFloat(strings.Fields(l)[0], 64)
			if strings.Contains(l, says) {
				wrong, last = wrong+1, max(last, at)
			}
			if strings.Contains(l, " beep 60") {
				most++
			}
		}
		if wrong != map[string]int{"eight loops": 8, "fifty threads": 1}[what] || last > 0.1 || most > 6000 {
			t.Errorf("%s: %d are stopped, the last at %v, after %d notes", what, wrong, last, most)
		}
		shut()
	}
}

// What there is time for is not stopped, though it is much, and it plays the same
// whenever it is run: many bare sleeps, busy loops beside each other, many notes at
// one moment, and a new version of a loop that catches up with a long past.
func TestABusySetIsLeftAlone(t *testing.T) {
	const ramp = "in_thread do\n  550.times { play 60, amp: 0.1; sleep 0.001 }\nend\n"
	for what, code := range map[string]string{
		"bare sleeps":           "use_bpm 120\nlive_loop :a do\n  set :x, tick\n  sleep 0.002\nend\nlive_loop :b do\n  play 60\n  sleep 1\nend",
		"three loops":           "use_bpm 120\n3.times do |i|\n  live_loop \"a#{i}\" do\n    play 60 + i, release: 0.1\n    sleep 0.01\n  end\nend",
		"two ramps":             ramp + ramp,
		"900 notes at once":     "live_loop :a do\n  900.times { play 60 }\n  sleep 1\nend",
		"short threads":         "live_loop :a do\n  30.times { |i| in_thread { sleep i * 0.01; play 60; sleep 0.0001; play 61 } }\n  sleep 1\nend",
		"a pass of 2400 sleeps": "live_loop :a do\n  2400.times { play 60, amp: 0.1; sleep 0.0085 }\nend",
		"woken by one another":  "live_loop :a do\n  cue :x\n  sleep 0.005\nend\n8.times { |i| live_loop(\"b#{i}\") { sync :x; play 60 } }",
		"a hundred quiet loops": "100.times { |i| live_loop(\"a#{i}\") { play 60; sleep 0.25 } }",
	} {
		var first []string
		for _, from := range []float64{0, 0.25, 0.5, 0.75} {
			r, shut := opens(t)
			run(t, r, lang.Run{Code: "live_loop :beside do\n  play 9\n  sleep 0.25\nend"}) // a set plays already
			plays(t, r, 1)
			run(t, r, lang.Run{Code: code, At: 1 + from})
			notes := 0
			var got []string
			for _, l := range plays(t, r, 5+from) {
				if strings.Contains(l, "stopped") || strings.Contains(l, "mistake") {
					t.Errorf("%s, run at %v: %s", what, 1+from, l)
				}
				if at, rest, _ := strings.Cut(l, " "); strings.Contains(rest, " beep 6") {
					notes++
					x, _ := strconv.ParseFloat(at, 64)
					got = append(got, fmt.Sprintf("%.2f %s", x-from, rest))
				}
			}
			if notes == 0 {
				t.Errorf("%s: no notes", what)
			}
			if first == nil {
				first = got
			} else if len(got) != len(first) {
				t.Errorf("%s: %d notes run at %v, and %d run at 1", what, len(got), 1+from, len(first))
			}
			shut()
		}
	}
	// many notes at one moment, with a short sleep after them: every note there is is
	// told, run first, over itself, or over another
	sets := []busy{{{100, 0.25, 3.75}}, {{505, 0.125, 3.875}, {505, 0.125, 3.875}}, {{505, 0.25, 3.75}, {505, 0.5, 3.5}}}
	for range 10 {
		sets[0] = append(sets[0], sets[0][0])
	}
	rnd := rand.New(rand.NewPCG(48, 1))
	for range 12 {
		var set busy
		for room := 1000 + rnd.IntN(2000); room > 0; { // as many notes in two seconds, at the most
			l := pass{1 + rnd.IntN(min(room, 600)), []float64{0.01, 0.0625, 0.125, 0.25, 0.5}[rnd.IntN(5)], []float64{1.5, 2, 3.5}[rnd.IntN(3)]}
			set = append(set, l)
			room -= 2*l.notes + 40
		}
		sets = append(sets, set)
	}
	for i, set := range sets {
		r, shut := opens(t)
		for _, from := range []float64{0, 6, 9} {
			afresh := from == 6
			run(t, r, lang.Run{Code: set.code() + fmt.Sprintf("# %v\n", from), At: from, Afresh: afresh})
			to := map[float64]float64{0: 6, 6: 9, 9: 15}[from]
			notes := 0
			for _, l := range plays(t, r, to) {
				if strings.Contains(l, "stopped") || strings.Contains(l, "mistake") {
					t.Errorf("busy set %d: %s", i, l)
				}
				if strings.Contains(l, " beep ") {
					notes++
				}
			}
			began := from
			if from == 9 { // it goes on from where it was
				began = 6
			}
			if want := set.notes(from-began, to-began); notes != want {
				t.Errorf("busy set %d, %v: %d notes from %v to %v, and there are %d", i, set, notes, from, to, want)
			}
		}
		shut()
	}
	// a version that catches up with 20 seconds of its past
	r, shut := opens(t)
	defer shut()
	const long = "live_loop :a do\n  2400.times { play 60, amp: 0.1; sleep 0.0085 }\nend\n"
	run(t, r, lang.Run{Code: long})
	plays(t, r, 20)
	run(t, r, lang.Run{Code: long + "# again\n", At: 20})
	for _, l := range plays(t, r, 24) {
		if strings.Contains(l, "stopped") || strings.Contains(l, "version") {
			t.Error(l)
		}
	}
}

// busy is a set of loops that each play many notes at one moment, sleep a little,
// play one more and sleep long.
type busy []pass

type pass struct {
	notes       int
	short, long float64
}

func (b busy) code() string {
	var s strings.Builder
	for i, p := range b {
		fmt.Fprintf(&s, "live_loop :l%d do\n  %d.times { |j| play 40 + j * 0.01, amp: 0.005, release: 2 }\n  sleep %v\n  play 72\n  sleep %v\nend\n", i, p.notes, p.short, p.long)
	}
	return s.String()
}

// notes is how many it plays from one time of its own to another.
func (b busy) notes(from, to float64) (n int) {
	in := func(at float64) bool { return at >= from-1e-6 && at < to-1e-6 }
	for _, p := range b {
		for k := 0; float64(k)*(p.short+p.long) < to; k++ {
			at := float64(k) * (p.short + p.long)
			if in(at) {
				n += p.notes
			}
			if in(at + p.short) {
				n++
			}
		}
	}
	return n
}

// opens is open for one of many, that is let go as it is done with: each has
// some 150 MB.
func opens(t *testing.T) (reader, func()) {
	t.Helper()
	r, err := opened()
	if err != nil {
		t.Fatal(err)
	}
	return r, func() {
		r.Close()
		debug.FreeOSMemory()
	}
}

// Many notes come a part at a time, and each answer is quick to give.
func TestTooManyNotesStopShort(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "live_loop :a do\n  play 60\n  sleep 0.004\nend"})
	n, last := 0, 0.0
	for range 10 {
		g, err := r.Until(30, 0)
		if err != nil || len(g.Events) == 0 || len(g.Events) > 1000 || !(g.UpTo > last && g.UpTo < 30) {
			t.Fatalf("%d events, up to %v after %v (%v)", len(g.Events), g.UpTo, last, err)
		}
		n, last = n+len(g.Events), g.UpTo
	}
	if want := last / 0.004; math.Abs(float64(n)-want) > 3 {
		t.Errorf("%d events in %v s, and there are %v", n, last, want)
	}
}

// A set has nothing of the computer it plays on.
func TestASetIsShutIn(t *testing.T) {
	r := open(t)
	for i, code := range []string{"File.read('/etc/passwd')", "File.write('x', 'y')", "Dir.children('/')", "`ls`", "require 'socket'", "raise ENV.to_a.inspect if ENV.empty?"} {
		run(t, r, lang.Run{Code: code, At: float64(i), Afresh: true})
		if got := plays(t, r, float64(i+1)); len(got) != 2 || !strings.Contains(got[1], "mistake") {
			t.Errorf("%s: %q", code, got)
		}
	}
}

// What a synth has where the set does not say is what its design in Sonic Pi has.
func TestWhatASynthHasOfItsOwn(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "use_bpm 120\nsynth :prophet\nsynth :prophet, attack: 0\nsynth :rhodey\nsynth :winwood_lead\nsynth :bass_foundation\nsynth :chiplead\nsynth :organ_tonewheel\nsynth :sc808_congalo\nsynth :saw"})
	g, err := r.Until(1, 0)
	if err != nil || len(g.Events) != 10 {
		t.Fatalf("%+v %v", g, err)
	}
	for i, want := range []struct{ pitch, attack float64 }{{52, 0.005}, {52, 0}, {69, 0.0005}, {69, 0}, {40, 0}, {60, 0}, {60, 0.005}, {52, 0}, {52, 0}} {
		e, attack := g.Events[i+1], 0.0
		for _, o := range e.Options {
			if o.Name == "attack" {
				attack = o.Value
			}
		}
		if e.Pitch != want.pitch || attack != want.attack {
			t.Errorf("%s: %v with an attack of %v, and Sonic Pi has %v", e.Voice, e.Pitch, attack, want)
		}
	}
}

// What goes by a sample's length goes by that of the person's own file, as it was when the set was run, also where
// it has the name of a sample of Sonic Pi's.
func TestHowLongTheirOwnSamplesAre(t *testing.T) {
	r := open(t)
	const set = "use_bpm 120\nsample :mine, beat_stretch: 2\nsample :bd_tek, beat_stretch: 2\nsample :bd_zum, beat_stretch: 2\nsample :mine, pitch_stretch: 2\nsample :mine, slice: 1, num_slices: 4\nputs sample_duration(:mine), sample_duration(:mine, rate: 2)\nsample :odd, beat_stretch: 2\nputs sample_duration(:mine, beat_stretch: 3)"
	for i, long := range []float64{3, 5} {
		at := float64(i)
		run(t, r, lang.Run{Code: set, At: at, Afresh: true, Samples: []string{"mine", "bd_tek", "odd", "bd_tek", "bd_zum"}, Lengths: []float64{long, 8, 0}})
		g, err := r.Until(at+1, 0)
		if err != nil {
			t.Fatal(err)
		}
		var rates, starts, pitches []float64
		var said []string
		for _, e := range g.Events {
			if e.Kind == lang.EventSaid {
				said = append(said, e.Text)
			}
			if e.Kind != lang.EventNote {
				continue
			}
			o := map[string]float64{"start": 0, "finish": 1}
			for _, x := range e.Options {
				o[x.Name] = x.Value
			}
			rates, starts, pitches = append(rates, o["rate"]), append(starts, o["start"], o["finish"]), append(pitches, o["pitch"])
		}
		// two beats at 120 are a second, and bd_zum lasts 0.13159
		want := []float64{long, 8, 0.13159, long, 1, 1}
		if len(rates) != len(want) {
			t.Fatalf("%d samples, and not %d: %v", len(rates), len(want), said)
		}
		for k := range want {
			if math.Abs(rates[k]-want[k]) > 1e-5 {
				t.Errorf("%v s: sample %d plays at %v, and not %v", long, k, rates[k], want[k])
			}
		}
		if math.Abs(pitches[3]+12*math.Log2(long)) > 1e-3 || starts[8] != 0.25 || starts[9] != 0.5 {
			t.Errorf("%v s: pitch_stretch: moves the pitch by %v, and a slice is from %v to %v", long, pitches[3], starts[8], starts[9])
		}
		if len(said) != 3 || said[0] != fmt.Sprintf("%.1f %.1f", 2*long, long) || !strings.Contains(said[1], "how long the sample :odd is") || said[2] != "3.0" {
			t.Errorf("%v s: it says %q", long, said)
		}
	}
}

// What a sound's options are called, and that their times are in seconds.
func TestASoundsOptions(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "use_bpm 120\nuse_synth :tb303\nplay :e3, amp: 2, attack: 1, release: 2, cutoff: 80, note_slide: 1, wave: 1\nsample :loop_amen, beat_stretch: 4, sustain: 1, lpf: 90, lpf_slide: 1, lpf_slide_shape: 3, lpf_attack: 1, norm: true\nplay 60, amp: 0"})
	g, err := r.Until(1, 0)
	if err != nil || len(g.Events) != 4 {
		t.Fatalf("%+v %v", g, err)
	}
	of := func(e lang.Event) map[string]float64 {
		m := map[string]float64{}
		for _, o := range e.Options {
			m[o.Name] = o.Value
		}
		return m
	}
	synth, sample, soft := g.Events[1], g.Events[2], g.Events[3]
	if o := of(synth); synth.Voice != "tb303" || synth.Pitch != 52 || synth.Level != 1 || synth.Length != 1.5 || synth.Line != 3 ||
		o["amp"] != 2 || o["attack"] != 0.5 || o["release"] != 1 || o["cutoff"] != 80 || o["note_slide"] != 0.5 || o["wave"] != 1 {
		t.Errorf("a synth: %+v", synth)
	}
	if o := of(sample); sample.Voice != "loop_amen" || sample.Drum != "loop_amen" || sample.Length != 1 || math.Abs(o["rate"]-1.75331/2) > 1e-5 ||
		o["cutoff"] != 90 || o["lpf_slide"] != 1 || o["lpf_slide_shape"] != 3 || o["lpf_attack"] != 1 || o["norm"] != 1 {
		t.Errorf("a sample: %+v", sample)
	}
	// 0 would be a note that does not say how hard it is played
	if o := of(soft); soft.Level != 0.001 || o["amp"] != 0 {
		t.Errorf("a silent note: %+v", soft)
	}
}

// A set that gives no tempo is at 120, as in Sonic Pi from 5.1 on, and so is all that goes by the
// tempo: a thread, a loop, an effect, a sample that is fitted to beats.
func TestTheTempo(t *testing.T) {
	r := open(t)
	const set = `in_thread { sleep 1; play 61, release: 1 }
live_loop(:a) { sample :break, beat_stretch: 4; sleep 2; stop }
puts current_bpm, rt(1), bt(1), sample_duration(:break), current_beat_duration, current_bpm_mode
sleep 3
puts beat, vt`
	if _, err := r.Run(lang.Run{Code: set, Voices: []string{"beep"}, Samples: []string{"break"}, Lengths: []float64{4}}); err != nil {
		t.Fatal(err)
	}
	var got []string
	for upTo := 0.0; upTo < 3; {
		g, err := r.Until(3, 0)
		if err != nil {
			t.Fatal(err)
		}
		upTo = g.UpTo
		for _, e := range g.Events {
			line := fmt.Sprint(e.At, " ", e.Kind, " ", e.Voice, e.Text, " ", e.Tempo)
			for _, o := range e.Options {
				if o.Name == "release" || o.Name == "rate" {
					line += fmt.Sprint(" ", o.Name, " ", o.Value)
				}
			}
			got = append(got, line)
		}
	}
	same(t, "none given", got, []string{"0 tempo  120", "0 said 120.0 2.0 0.5 8.0 0.5 :link 0", "0 note break 0 rate 2", "0.5 note beep 0 release 0.5", "1.5 said 3.0 1.5 0"})
}

// The bars are counted at the tempo that a set's text says it is in, and the notes go by each use_bpm from where it stands. Where the
// two part it is said, once.
func TestTheTempoOfTheBarsAndOfTheNotes(t *testing.T) {
	const loop = "live_loop :a do\n  play 60\n  sleep 1\nend\n"
	const changes, worked = "the tempo changes as the set plays: the notes go by it, and the bars are counted at ", "the tempo is worked out as the set runs: the notes go by it, and the bars are counted at "
	const start = "120, or at what a # bpm line says"
	at120, at60 := []string{"0 tempo 120", "0 a beep 60", "0.5 a beep 60", "1 a beep 60"}, []string{"0 tempo 60", "0 a beep 60", "1 a beep 60"}
	for _, c := range []struct {
		what, code string
		tempo      float64
		said       string // with its line
		want       []string
	}{
		{"at the top", "use_bpm 60\n" + loop, 60, "", at60},
		{"two at the top", "use_bpm 90\nuse_bpm 60\n" + loop, 60, "", at60},
		{"in an effect", "with_fx(:reverb) do\n  use_bpm 90\nend\nuse_bpm 60\n" + loop, 60, "", nil},
		{"after notes", "play 50\nsleep 1\nplay 51\nuse_bpm 60\nsleep 0.5\nplay 52", 60, "4 " + changes + "60", []string{"0 tempo 120", "0 main beep 50", "0.5 main beep 51", "0.5 tempo 60", "1 main beep 52"}},
		{"after a loop", loop + "use_bpm 60", 60, "5 " + changes + "60", []string{"0 tempo 60", "0 a beep 60", "0.5 a beep 60", "1 a beep 60"}},
		{"another later", "use_bpm 60\n" + loop + "sleep 1\nuse_bpm 180", 60, "7 " + changes + "60", nil},
		{"the same later", "use_bpm 60\n" + loop + "sleep 1\nuse_bpm 60", 60, "", nil},
		{"never", "if false\n  use_bpm 60\nend\n" + loop, 0, "2 " + worked + start, at120},
		{"in a function nobody calls", "define :f do\n  use_bpm 60\nend\n" + loop, 0, "", at120},
		{"in one that is called", "define :f do\n  use_bpm 60\nend\nf\n" + loop, 0, "4 " + worked + start, at60},
		{"in a thread", "in_thread do\n  use_bpm 60\nend\n" + loop, 0, "", at120},
		{"from a name", "t = 60\nuse_bpm t\n" + loop, 0, "2 " + worked + start, at60},
	} {
		r := open(t)
		var said []string
		h, err := r.Ask(modwire.Question{Ask: modwire.AskHints, Code: c.code})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range h.Mistakes {
			said = append(said, fmt.Sprintf("%d %s", m.Line, m.Text))
		}
		if got := r.Read(c.code).Tempo; got != c.tempo || strings.Join(said, "; ") != c.said {
			t.Errorf("%s: it is read as at %v, and it is said %q; want %v and %q", c.what, got, said, c.tempo, c.said)
		}
		if c.want == nil {
			continue
		}
		if _, err := r.Run(lang.Run{Code: c.code, Tempo: cmp.Or(c.tempo, 120)}); err != nil {
			t.Fatal(err)
		}
		same(t, c.what, plays(t, r, 1.2), c.want)
	}
}

// A set that names no tempo goes by the program's, which a line of its own gives it (# bpm 90), or else starts at 120. What the code
// names comes before that, there and in its loops.
func TestTheProgramsTempo(t *testing.T) {
	const none = "live_loop :a do\n  play 60\n  sleep 1\nend\nlive_loop :b do\n  use_bpm 60\n  play 70\n  sleep 1\nend\nwith_bpm(240) { sleep 1 }\nsleep 1\nplay 80, attack: 1"
	for _, c := range []struct {
		what, code string
		tempo      float64
		then       []lang.Run
		to         float64
		want       []string
	}{
		{"at 90", none, 90, nil, 2, []string{"0 tempo 90", "0 a beep 60", "0 b beep 70", "0.667 a beep 60", "0.917 main beep 80", "1 b beep 70", "1.333 a beep 60"}},
		{"not said", none, 0, nil, 1, []string{"0 tempo 120", "0 a beep 60", "0 b beep 70", "0.5 a beep 60", "0.75 main beep 80"}},
		{"the code's own", "use_bpm 60\n" + none, 90, nil, 1.5, []string{"0 tempo 60", "0 a beep 60", "0 b beep 70", "1 a beep 60", "1 b beep 70", "1.25 main beep 80"}},
		{"another as it plays", none, 60, []lang.Run{{At: 1.5, Code: none + "\n", Tempo: 120}}, 3.5, []string{"0 tempo 60", "0 a beep 60", "0 b beep 70", "1 a beep 60", "1 b beep 70", "1.25 main beep 80", "1.5 tempo 120", "2 a beep 60", "2 b beep 70", "2.25 main beep 80", "2.5 a beep 60", "3 a beep 60", "3 b beep 70"}},
	} {
		r := open(t)
		ask := func(x lang.Run) {
			if m, err := r.Run(x); err != nil || len(m) > 0 {
				t.Fatalf("%s: %v, %v", c.what, m, err)
			}
		}
		ask(lang.Run{Code: c.code, Tempo: c.tempo})
		for _, x := range c.then {
			ask(x)
		}
		same(t, c.what, plays(t, r, c.to), c.want)
	}
	if d := open(t).Describe(); d.MinTempo != 10 {
		t.Errorf("%+v", d)
	}
	for code, want := range map[string]float64{none: 0, "use_bpm 90\nplay 60": 90, "# bpm 90\nplay 60": 0} {
		if got := open(t).Read(code).Tempo; got != want {
			t.Errorf("the tempo is read as %v, of\n%s", got, code)
		}
	}
}

// What is set within a density, or after use_bpm_mul, is what it says: the tempo that
// comes back is not multiplied again. Both go for the times of a sound as well.
func TestTheTempoWithinADensity(t *testing.T) {
	for _, c := range []struct {
		code string
		want []string
	}{
		{"density 2 do |i|\n  with_bpm(60) { play 60 + i; sleep 1 }\n  puts current_bpm\n  sleep 1\nend\nputs current_bpm, beat", []string{"0 main beep 60", "0.5 main said: 120.0", "1 main beep 61", "1.5 main said: 120.0", "2 main said: 60.0 2.0"}},
		{"use_bpm_mul 2\nwith_bpm(30) { play 60; sleep 1 }\nplay 61\nsleep 1\nuse_bpm 30\nplay 62\nsleep 1\nputs current_bpm", []string{"0 main beep 60", "1 main beep 61", "1.5 tempo 60", "1.5 main beep 62", "2.5 main said: 60.0"}},
		{"with_bpm_mul 0.5 do\n  sync :go\n  play 60\n  sleep 1\n  puts current_bpm\nend\nputs current_bpm", []string{"1 main beep 60", "3 main said: 30.0", "3 main said: 60.0"}},
		{"density 2 do\n  in_thread { sleep 1; play 70; puts current_bpm }\nend", []string{"0.5 main beep 70", "0.5 main said: 120.0", "0.5 main beep 70", "0.5 main said: 120.0"}},
		{"[1, 2].each { |i| density(2) { sleep 1; break } }\nputs current_bpm", []string{"1 main said: 60.0"}},
	} {
		r := open(t)
		run(t, r, lang.Run{Code: "in_thread { sleep 1; cue :go }\n" + c.code})
		same(t, c.code, plays(t, r, 4)[1:], c.want)
	}
}

// sync_bpm takes the tempo of what gave the cue; one from outside has the set's own.
func TestTheTempoOfACue(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: `use_bpm 90
in_thread { use_bpm 40; sync_bpm :fast; puts current_bpm, beat; sleep 2; play 60 }
in_thread(sync_bpm: :fast) { puts current_bpm }
live_loop(:l, sync_bpm: :fast) { puts current_bpm; stop }
in_thread { use_bpm 40; sync :fast; puts current_bpm, beat }
in_thread { use_bpm 40; sync_bpm "/go"; puts current_bpm }
in_thread { use_bpm 240; sleep 4; cue :fast }`})
	if err := r.Came(lang.Came{At: 2, Kind: lang.CameCue, Name: "/go"}); err != nil {
		t.Fatal(err)
	}
	same(t, "cues", plays(t, r, 3)[1:], []string{"1 main said: 240.0 4.0", "1 main said: 240.0", "1 l said: 240.0", "1 main said: 40.0 4.0", "1.5 main beep 60", "2 main said: 90.0"})
}

// A block of three, and what is read at the end of a ring; tuplets in the time of a beat.
func TestWhatSonicPiMended(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: `time_warp([0, 0.5], [7, 8]) { |d, x, i| puts d, x, i }
puts (ring 1, 2, 3, 4, 5)[2..3], (ring 1, 2, 3).take_last(3), (ring 1, 2, 3).take_last(9), (ring 1, 2, 3).take_last(2), (ring 1, 2, 3).take(-2), (ring 1, 2, 3).drop_last
tuplets([60, [61, 62], [63, 64, 65]], swing: 0.1) { |n| play n }`})
	same(t, "words", plays(t, r, 4)[1:], []string{"0 main said: 0 7 0", "0 main said: (ring 3, 4) (ring 1, 2, 3) (ring 1, 2, 3) (ring 2, 3) (ring 3, 2) (ring 1, 2)",
		"0 main beep 60", "0.5 main said: 0.5 8 1", "1 main beep 61", "1.6 main beep 62", "2 main beep 63", "2.333 main beep 64", "2.667 main beep 65"})
}

// said is a set's sounds with the options named, and what it prints.
func said(t *testing.T, code string, to float64, options ...string) (out []string) {
	t.Helper()
	r := open(t)
	run(t, r, lang.Run{Code: code, Voices: []string{"beep", "saw"}, Samples: []string{"break"}, Lengths: []float64{4}})
	for upTo := 0.0; upTo < to; {
		g, err := r.Until(to, 0)
		if err != nil {
			t.Fatal(err)
		}
		upTo = g.UpTo
		for _, e := range g.Events {
			if e.Kind == lang.EventTempo {
				continue
			}
			line := fmt.Sprintf("%v %s%s", math.Round(e.At*1000)/1000, e.Voice, e.Text)
			if e.Kind == lang.EventNote && e.Drum == "" {
				line += fmt.Sprint(" ", e.Pitch)
			}
			for _, o := range e.Options {
				if slices.Contains(options, o.Name) || e.Kind == lang.EventChange {
					line += fmt.Sprintf(" %s=%v", o.Name, math.Round(o.Value*1000)/1000)
				}
			}
			out = append(out, line)
		}
	}
	return out
}

// Each is as Sonic Pi's own code has it (lang/sound.rb, lang/core.rb, lang/western_theory.rb and core.rb at 68a38d0).
func TestTheWordsOfSonicPi(t *testing.T) {
	envelope := []string{"attack", "decay", "sustain", "release"}
	for _, c := range []struct {
		what, code string
		to         float64
		options    []string
		want       []string
	}{
		{"a pattern is held up to the next note", "play_pattern [60, 62]\nplay_pattern_timed [60, 62, 64], [0.5, 0.25], cutoff: 80", 4, envelope, []string{"0 beep 60 sustain=1 release=1", "1 beep 62 sustain=1 release=1", "2 beep 60 sustain=0.5 release=1", "2.5 beep 62 sustain=0.25 release=1", "2.75 beep 64 sustain=0.5 release=1"}},
		{"or as long as that with its fades", "play_pattern_timed [60, 62], 0.5, release: 0.1\nplay_pattern_timed [60], 1, { attack: 0.2 }\nplay_pattern_timed [60], 1, sustain: 0.3\nplay_pattern_timed [60, 61, 62], 0.1, amp: [1, 0.5], release: 0.05", 4, append(envelope, "amp"), []string{"0 beep 60 amp=1 sustain=0.4 release=0.1", "0.5 beep 62 amp=1 sustain=0.4 release=0.1", "1 beep 60 amp=1 attack=0.2 sustain=0 release=1", "2 beep 60 amp=1 sustain=0.3 release=1", "3 beep 60 amp=1 sustain=0.05 release=0.05", "3.1 beep 61 amp=0.5 sustain=0.05 release=0.05", "3.2 beep 62 amp=1 sustain=0.05 release=0.05"}},
		{"duration", "play 60, duration: 2\nplay 60, duration: 2, attack: 0.5, release: 0.1\nplay 60, duration: 0.5\nplay 60, duration: 3, sustain: 1\nsample :break, duration: 2, release: 0.5\nsample :break, release: nil", 1, envelope, []string{"0 beep 60 sustain=1 release=1", "0 beep 60 attack=0.5 sustain=1.4 release=0.1", "0 beep 60 sustain=0 release=1", "0 beep 60 sustain=1 release=1", "0 break sustain=1.5 release=0.5", "0 break"}},
		{"a chord shares its level", "play [60, 64, 67, :r]\nplay chord(:c4, :major), amp: 1.5\nsynth :saw, notes: [60, 62]", 1, []string{"amp"}, []string{"0 beep 60 amp=0.25", "0 beep 64 amp=0.25", "0 beep 67 amp=0.25", "0 beep 60 amp=0.5", "0 beep 64 amp=0.5", "0 beep 67 amp=0.5", "0 saw 60 amp=0.5", "0 saw 62 amp=0.5"}},
		{"a chord is changed to another", "c = play [60, 64, 67], amp: 3\nsleep 1\ncontrol c, notes: [50, 52], amp: 1.5\ncontrol c, note: 40\ncontrol c, amp: 2", 2, nil, []string{"0 beep 60", "0 beep 64", "0 beep 67", "1.005  amp=0.5 note=50", "1.005  amp=0.5 note=52", "1.005  amp=0.5 note=50", "1.01  note=40", "1.01  note=40", "1.01  note=40", "1.015  amp=2", "1.015  amp=2", "1.015  amp=2"}},
		{"the last sound is changed", "play 60\nsleep 1\ncontrol note: 62\nplay(70) { |s| sleep 1; control s, note: 71 }\nsleep 0.5\nplay 50", 3, nil, []string{"0 beep 60", "1 beep 70", "1.005  note=62", "1.5 beep 50", "2.005  note=71"}},
		{"every option is told", "synth :saw, note: 60, note_slide: 1, note_slide_shape: 3, note_slide_curve: 2, phase_offset: 0.5, amp_slide_shape: 5", 1,
			[]string{"note_slide", "note_slide_shape", "note_slide_curve", "phase_offset", "amp_slide_shape"}, []string{"0 saw 60 note_slide=1 note_slide_shape=3 note_slide_curve=2 phase_offset=0.5 amp_slide_shape=5"}},
		{"degrees", "puts chord_degree(:i, :c4, :major), chord_degree(6, :c4, :major, 7), chord_degree(:ix, :c4, :major, 3), chord_degree(1, :c4, :major, 3, invert: 1)\nputs degree(:aiv, :c4, :major), degree(:ix, :c4, :major), degree('3', :c4, :minor), degree('dd5', :c4, :major), chord_invert([60, 64, 67], -1), note(:c4, octave: 2)", 1, nil, []string{"0 (ring 60, 64, 67, 71) (ring 69, 72, 76, 79, 83, 86, 89) (ring 74, 77, 81) (ring 64, 67, 72)", "0 66 74 63 65 (ring 55, 60, 64) 36"}},
		{"what is made of a ring", "r = (ring 1, 2, 3)\nputs r.map { |x| x * 2 }, r.map { |x| x }[4], r.select(&:odd?), r + 1, r * 2, r.reflect(2), r.mirror(2), (ramp 1, 2).map { |x| x }[9]\nputs [:c4, :e4, nil].ring.invert_around(:c4), r.sort_by { |x| -x }, r.take(5), r.empty?", 1, nil, []string{"0 (ring 2, 4, 6) 2 (ring 1, 3) (ring 2.0, 3.0, 4.0) (ring 1, 2, 3, 1, 2, 3) (ring 1, 2, 3, 2, 1, 2, 3, 2, 1) (ring 1, 2, 3, 3, 2, 1, 1, 2, 3, 3, 2, 1) 2", "0 (ring 60, 56, nil) (ring 3, 2, 1) (ring 1, 2, 3, 1, 2) false"}},
		{"a loop is given what it gave", "live_loop :a, init: 5 do |x|\n  puts x\n  sleep 1\n  x * 2\nend\nlive_loop(:b, auto_cue: false) { |x| puts x; sleep 2 }\nin_thread { sync :b; puts :never }", 2.5, nil, []string{"0 5", "0 0", "1 10", "2 20", "2 nil"}},
		{"swing", "4.times { with_swing(shift: 0.1, pulse: 2) { play 60 }; sleep 0.25 }\nwith_swing(0.2, 1, :other) { play 61 }", 2, nil, []string{"0.1 beep 60", "0.25 beep 60", "0.6 beep 60", "0.75 beep 60", "1.2 beep 61"}},
		{"settings", "use_cent_tuning 50\nplay 60\nuse_arg_bpm_scaling false\nwith_bpm(120) { play 60, release: 1; puts sample_duration(:break) }\nclear\nplay 60\nset_control_delta! 0.1\ns = play 60\ncontrol s, note: 61\nin_thread { use_synth :saw; reset; play 63 }", 1, envelope, []string{"0 beep 60.5 release=1", "0 beep 60.5 release=1", "0 4.0", "0 beep 60 release=1", "0 beep 60 release=1", "0 beep 63 release=1", "0.1  note=61"}},
		{"tunings", "use_tuning :just, :c\nplay :e4\nplay 64.5\nwith_tuning(:equal) { play :e4 }\nset_cent_tuning! 100\nwith_tuning(:equal) { play :e4 }", 1, nil, []string{"0 beep 63.86313713864835", "0 beep 64.43080571598863", "0 beep 64", "0 beep 65"}},
		{"a level before the compressor", "sample :break, pre_amp: 3, amp: 2, compress: 1", 1, []string{"amp", "pre_amp"}, []string{"0 break amp=2 pre_amp=3"}},
		{"how long a block goes on", "puts \"\u00e9\", block_slept? { sleep 1 }, block_slept? { play 60 }, block_duration { with_bpm(120) { sleep 1 } }", 2, nil, []string{"1 beep 60", `1.5 "é" true false 0.5`}},
		{"ticks", "tick_set 5\nputs tick, look, tick(offset: 10), tick, look(offset: 1), (ring :a, :b, :c).tick(:x, step: 2), (ring :a, :b, :c).look(:x, offset: 1)", 1, nil, []string{"0 5 5 16 7 8 :b :c"}},
		{"on:", "with_fx(:echo, on: false) { play 60 }\nwith_fx(:none) { play 61 }\nplay 62, on: 0\nplay 63, on: -> { true }\nsample :break, on: nil", 1, nil, []string{"0 beep 60", "0 beep 61", "0 beep 63", "0 break"}},
		{"a sample that is picked", "3.times { sample :break, slice: ->(l) { l[2] } }\nsample :break, slice: pick\nsample(/BRE/i)\nsample \"bre\", 1\nsample(/x$/)", 1, []string{"start", "finish"}, []string{"0 break start=0.125 finish=0.188", "0 break start=0.125 finish=0.188", "0 break start=0.125 finish=0.188", "0 what is left to chance is not as in Sonic Pi: this module's own tables of random numbers play. Its page says how to have Sonic Pi's", "0 break start=0.688 finish=0.75", "0 break", "0 the sample :loop_breakbeat isn't in this module; it is silent", "0 loop_breakbeat", "0 no sample matches /x$/; it is skipped"}},
		{"ranges", "puts range(1, 5), range(0, 1, step: 0.3), range(5, 1, 2), range(1, 3, inclusive: true), range(1, 1), line(0, 4, steps: 5, inclusive: true), line(60, 60)", 1, nil, []string{"0 (ring 1.0, 2.0, 3.0, 4.0) (ring 0.0, 0.3, 0.6, 0.9) (ring 5.0, 3.0) (ring 1.0, 2.0, 3.0) (ring) (ring 0.0, 1.0, 2.0, 3.0, 4.0) (ring)"}},
		{"options in a hash", "o = {mix: 0.5}\nwith_fx(:reverb, o) { play 60, {release: 0.5}, \"attack\" => 0.25 }\nsample :break, {release: 0.5}, attack: 1\nsynth :saw, {note: 61}\nuse_synth_defaults({release: 2})\nplay 62", 1,
			append(envelope, "mix"), []string{"0 reverb mix=0.5", "0 beep 60 attack=0.25 release=0.5", "0 ", "0 break attack=1 release=0.5", "0 saw 61 release=1", "0 beep 62 release=2"}},
		{"lambdas and yes and no", "play -> { 61 }, release: -> { 0.5 }\nplay 62, amp: true, on: nil\nsample :break, amp: false\nplay [63, 64], amp: -> { 0.5 }\ns = play 65\ncontrol s, amp: -> { 0.2 }", 1, []string{"amp", "release"}, []string{"0 beep 61 amp=1 release=0.5", "0 beep 62 amp=1 release=1", "0 break amp=0", "0 beep 63 amp=0.25 release=1", "0 beep 64 amp=0.25 release=1", "0 beep 65 amp=1 release=1", "0.005  amp=0.2"}},
		{"the tempo stays", "use_bpm 90\nuse_synth :saw\nclear\nplay 60\nin_thread { use_bpm 30; use_synth :saw; reset; play 61 }\ndensity(2) { reset; play 62 }", 1, []string{"release"}, []string{"0 beep 60 release=0.667", "0 beep 62 release=0.667", "0 beep 62 release=0.667", "0 beep 61 release=2"}},
		{"a change goes by the tempo", "use_arg_bpm_scaling false\ns = play 60\ncontrol s, note_slide: 1\nwith_fx(:echo, phase: 1) { |e| control e, phase: 1 }", 1, []string{"phase"}, []string{"0 beep 60", "0 echo phase=1", "0 ", "0.005  note_slide=1", "0.005  phase=1"}},
		{"delay: is before sync:", "live_loop(:a) { sleep 1 }\nlive_loop(:b, sync: :a, delay: 0.25) { play 61; sleep 8 }\nin_thread(sync: :a, delay: 0.25) { play 62 }", 2, nil, []string{"1 beep 61", "1 beep 62"}},
		{"names that are no sample together", "sample [:break, :other], 1\nsample :break, :other\nplay 60", 1, nil, []string{"0 no sample matches :break, :other, 1; it is skipped", "0 no sample matches :break, :other; it is skipped", "0 beep 60"}},
		{"a tick by a text", "puts tick('a'), tick(:a), look('a')\ntick_reset 'a'\nputs look(:a)", 1, nil, []string{"0 0 1 1", "0 0"}},
		{"a sync with no name", "in_thread { sync; play 60 }\nsleep 1\ncue :a\nplay 61", 2, nil, []string{"0 sync has no name to wait for: it waits for ever, as in Sonic Pi", "1 beep 61"}},
		{"as long as its synth goes on", "use_synth :kalimba\nplay 60, duration: 2", 1, envelope, []string{"0 kalimba 60 sustain=1 release=1"}},
		{"tracks", "with_send(:a) { play 60 }\nwith_track(:b) { play 61 }\nputs tracks.size", 1, nil, []string{"0 with_send needs Sonic Pi's app or a device; the block plays without it", "0 beep 60", "0 with_track needs Sonic Pi's app or a device; the block plays without it", "0 beep 61", "0 tracks needs Sonic Pi's app or a device; it does nothing in susynth", "0 0"}},
		{"an effect round a sound that is asked for before it", "with_fx :reverb do\n  sleep 1\n  with_fx :echo do\n    with_fx :compressor do\n      sleep -0.1\n      with_fx(:lpf) { play 60 }\n    end\n  end\nend", 2, []string{"mix"}, []string{"0 reverb", "0.9 echo", "0.9 compressor", "0.9 lpf", "0.9 beep 60", "0.9 ", "0.9 ", "0.9 ", "0.9 "}},
		{"what is no number", "play 60, pan: 0.0 / 0\nuse_synth :mod_saw\nplay 61, mod_wave: 0.0 / 0, amp: 0.5\nplay 0.0 / 0\nplay_chord [62, 63], {amp: 0.5}", 1, []string{"amp"}, []string{"0 pan: NaN is no number that can be played, and is left out", "0 beep 60 amp=1", "0 mod_wave: NaN is no number that can be played, and is left out", "0 mod_saw 61 amp=0.5", "0 a note of NaN has no pitch, and is silent", "0 mod_saw 62 amp=0.25", "0 mod_saw 63 amp=0.25"}},
		{"which samples are loaded", "puts sample_loaded?(:break)\nsample :break\nputs sample_loaded?(:break)\nsleep 1\nputs sample_loaded?(:break), sample_loaded?(:other)\nload_sample :other\nputs sample_loaded?(:other)", 2, nil, []string{"0 false", "0 break", "0 false", "1 true false", "1 true"}},
		{"threads by a name", "in_thread { 2.times { play 50; sleep 1 } }\nin_thread(name: :main) { play 60; sleep 1 }\nin_thread(name: :thread) { play 61; sleep 1 }\nin_thread(name: :a) { play 62; sleep 1 }\nin_thread(name: :a) { play 63 }\nlive_loop(:a) { play 64; sleep 2 }", 1.5, nil, []string{"0 beep 50", "0 beep 60", "0 beep 61", "0 beep 62", "0 beep 64", "1 beep 50"}},
		{"a loop in a density", "density 2 do\n  live_loop(:a) { play 60; sleep 1 }\nend", 1, []string{"release"}, []string{"0 beep 60 release=0.5", "0.5 beep 60 release=0.5"}},
		{"what is made once", "defonce(:x) { use_synth :saw; sleep 2; 5 }\nplay 60 + x\ndefonce(:x) { 6 }\nplay 60 + x", 1, nil, []string{"0 beep 65", "0 beep 65"}},
		{"a sound that is held", "s = play 60, sustain: 3\nwith_bpm(120) { s = play 61, sustain: 3 }\nputs s.args[:sustain], s.args[:note]\nkill s\ncontrol s, note: 70", 1, nil, []string{"0 beep 60", "0 beep 61", "0 1.5 61.0", "0.005  kill=1"}},
		{"out of its range", "2.times { play 60, pan: 2 }\nsample :break, rate: 0.5, start: 2\nwith_fx(:reverb, room: 1.5) { |f| control f, mix: -1 }\ns = play 61\ncontrol s, attack: 1\nwith_arg_checks(false) { play 60, pan: 3, res: 1 }", 1, nil, []string{"0 pan: 2 for :beep is out of its range, which is from -1 to 1. Sonic Pi ends the loop there; here it plays on", "0 beep 60", "0 beep 60", "0 start: 2 for the sample break is out of its range, which is from 0 to 1. Sonic Pi ends the loop there; here it plays on", "0 break", "0 room: 1.5 for the effect :reverb is out of its range, which is from 0 to 1. Sonic Pi ends the loop there; here it plays on", "0 reverb", "0 mix: -1.0 for the effect :reverb is out of its range, which is from 0 to 1. Sonic Pi ends the loop there; here it plays on", "0 ", "0 beep 61", "0 attack: of :beep cannot be changed while it sounds. Sonic Pi ends the loop there; here it plays on", "0 beep 60", "0.005  mix=-1", "0.005  attack=1"}},
		{"of a sample", "s = sample :break\ncontrol s, start: 0.5, attack: 1\nt = sample :break, pitch: 1\ncontrol t, start: 0.5\nsample :break, beat_stretch: 0, num_slices: 0\nsample :break, slice: 1, num_slices: 0", 1, nil, []string{"0 break", "0 break", "0 start: of the sample break cannot be changed while it sounds. Sonic Pi ends the loop there; here it plays on", "0 beat_stretch: 0 for the sample break is out of its range, which is above 0. Sonic Pi ends the loop there; here it plays on", "0 break", "0 num_slices: 0 for the sample break is out of its range, which is above 0. Sonic Pi ends the loop there; here it plays on", "0 break", "0.005  start=0.5 attack=1", "0.005  start=0.5"}},
		{"and refused", "use_arg_checks true\nplay 60, amp_slide: -1", 1, nil, []string{"0 ArgumentError: amp_slide: -1 for :beep is out of its range, which is 0 or above"}},
		{"what is not here", "use_bpm :midi, 'x', quantum: 8\nputs sample_buffer(:break).onset_slices[0][:finish], sample_buffer(:break).slices(4)[1][:start]\nplay 60", 1, nil, []string{"0 the tempo of a MIDI clock (use_bpm :midi) is not followed here: the set's own goes on", "0 onset: and onset_slices are not here: where the beats of a sample are is not worked out", "0 1.0 0.25", "0 beep 60"}},
	} {
		same(t, c.what, said(t, c.code, c.to, c.options...), c.want)
	}
}

// Which cue a sync hears, of those at one time as well, is as Sonic Pi has it (cueevent.rb): a loop's round is
// before all else of its time, so what comes to a sync then waits for the next one; then by who was started first.
// Each of these sets was played by Sonic Pi's own code too, and gave the same.
func TestWhichCueIsHeard(t *testing.T) {
	for _, c := range []struct {
		what, code string
		to         float64
		want       []string
	}{
		{"a loop's round", "live_loop(:a) { sleep 1 }\nlive_loop(:b) { sync :a; play 70 }", 2.5, []string{"1 b beep 70", "2 b beep 70"}},
		{"the round of the time a thread comes to", "live_loop(:a) { sleep 1 }\nin_thread { sleep 1; sync :a; play 70 }", 2.5, []string{"2 main beep 70"}},
		{"by who was started first", "in_thread { sleep 1; cue :x }\nin_thread { sleep 1; sync :x; play 60 }\nin_thread { sleep 1; sync :y; play 61 }\nin_thread { sleep 1; cue :y }", 2, []string{"1 main beep 61"}},
		{"one's own", "in_thread { cue :x; sync :x; play 60 }\nsleep 2\ncue :x", 3, []string{"2 main beep 60"}},
		{"one sent ahead", "in_thread { time_warp(0.5) { cue :x, 7 }; sleep 1; cue :x, 8 }\nin_thread { v = sync(:x); play 60 + v[0]; v = sync :x; play 60 + v[0] }", 2, []string{"0.5 main beep 67", "1 main beep 68"}},
		{"one after another", "in_thread { sleep 1; cue :x, 1; cue :x, 2; cue :x, 3 }\nin_thread { 3.times { puts sync(:x) } }", 2, []string{"1 main said: [1]", "1 main said: [2]", "1 main said: [3]"}},
		{"set and get", "in_thread { set :v, 5; sleep 1; set :v, 6; time_warp(0.5) { set :v, 7 } }\nin_thread { puts get[:v]; sleep 1; puts get(:v); sleep 0.25; puts get(:v); sleep 0.5; puts get(:v) }\nin_thread { sync :v; play 60 }\nputs get(:nix, 3), get[:v]", 2, []string{"0 main said: 3 nil", "0 main said: 5", "1 main said: 6", "1 main beep 60", "1.25 main said: 6", "1.75 main said: 7"}},
		{"patterns", "in_thread { sleep 1; cue 'ab', 1; cue '/z/one', 2; cue :c3, 3 }\n['/cue/a*', '/z/{one,two}', '/cue/c[0-9]', '/cue/a?', '/**/one', 'ab'].each { |n| in_thread { v = sync n; puts n, v } }", 2, []string{`1 main said: "/cue/a*" [1]`, `1 main said: "/z/{one,two}" [2]`, `1 main said: "/cue/c[0-9]" [3]`, `1 main said: "/cue/a?" [1]`, `1 main said: "/**/one" [2]`, `1 main said: "ab" [1]`}},
		{"values", "in_thread { sleep 1; cue :a; cue :b, 1, 2; cue :d, x: 3; cue :f, 64, amp: 1; set :e, [1, 2] }\nin_thread { puts sync(:a) }\nin_thread { puts sync(:b) }\nin_thread { puts sync(:d)[:x] }\nin_thread { puts sync(:e) }\nin_thread { puts sync(:f) }", 2, []string{"1 main said: []", "1 main said: [1, 2]", "1 main said: 3", "1 main said: [1, 2]", "1 main said: [64, {amp: 1}]"}},
		{"two that wait for each other", "live_loop(:a) { cue :x; sync :y; play 60 }\nlive_loop(:b) { cue :y; sync :x; play 61 }", 2, []string{"0 a beep 60"}},
		{"a loop that tells nobody", "live_loop(:a, auto_cue: false) { play 60; sleep 1 }\nin_thread { sync :a; play 70 }\nwait :b", 1.5, []string{"0 a beep 60", "1 a beep 60"}},
	} {
		r := open(t)
		run(t, r, lang.Run{Code: c.code})
		same(t, c.what, plays(t, r, c.to)[1:], c.want)
	}
}

// What is not here, and a word nobody knows, are said before the set is played.
func TestWhatIsForeseen(t *testing.T) {
	r := open(t)
	for _, c := range []struct {
		code string
		want []string
	}{
		{"use_bpm :midi, 'x'\nlive_loop :a do\n  sync '/gamepad*/a'\n  sample :x, onset: 1\nend", []string{"1 true the tempo of a MIDI clock (use_bpm :midi) is not followed here: the set's own goes on", "3 true nothing comes in from a gamepad here: this waits for ever", "4 true onset: and onset_slices are not here: where the beats of a sample are is not worked out; the whole sample plays"}},
		{"with_track :a do\n  use_track :b\nend\nputs tracks\nlive_audio :mic\nuse_synth :sound_in", []string{"1 true with_track needs Sonic Pi's app or a device; the block plays without it", "2 true use_track needs Sonic Pi's app or a device; it does nothing in susynth", "4 true tracks needs Sonic Pi's app or a device; it does nothing in susynth", "5 true what comes in from outside is not heard here: live_audio and the synth :sound_in are silent", "6 true what comes in from outside is not heard here: live_audio and the synth :sound_in are silent"}},
		{"define(:mine) { play 60 }\ndef other = 1\nmine\nother\nplay notte\nplai 60\nx = 5\nplay x", []string{"5 true there is no word notte here: what comes to it ends with a mistake", "6 true there is no word plai here: what comes to it ends with a mistake"}},
		{"class A\n  attr_reader :b\n  def c = b\nend\nnobody", nil},
		{"use_synth :saw\nplay 60, pan: 2, amp: 0.5\nplay 60, res: 1.5\nsynth :tb303, wave: 5\nsample :break, rate: 0\nwith_fx(:echo, mix: 1.2) { }\nplay 60, cutoff: 120, pan: -1", []string{"2 true pan: 2 for a note is out of its range, which is from -1 to 1. Sonic Pi ends the loop there; here it plays on", "3 true res: 1.5 for a note is out of its range, which is below 1. Sonic Pi ends the loop there; here it plays on", "4 true wave: 5 for :tb303 is out of its range, which is one of 0, 1, 2. Sonic Pi ends the loop there; here it plays on", "5 true rate: 0 for a sample is out of its range, which is not 0. Sonic Pi ends the loop there; here it plays on", "6 true mix: 1.2 for the effect :echo is out of its range, which is from 0 to 1. Sonic Pi ends the loop there; here it plays on"}},
		{"use_synth_defaults amp: -1\ncontrol s, pan: 2, attack: 1\nsample :break, cutoff: 140, lpf_min: 1\nuse_sample_defaults beat_stretch: 0\nsample :break, slice: 1, num_slices: 0", []string{"1 true amp: -1 for a note is out of its range, which is 0 or above. Sonic Pi ends the loop there; here it plays on", "2 true pan: 2 for a sound is out of its range, which is from -1 to 1. Sonic Pi ends the loop there; here it plays on", "2 true there is no word s here: what comes to it ends with a mistake", "3 true cutoff: 140 for a sample is out of its range, which is below 131. Sonic Pi ends the loop there; here it plays on", "4 true beat_stretch: 0 for a sample is out of its range, which is above 0. Sonic Pi ends the loop there; here it plays on", "5 true num_slices: 0 for a sample is out of its range, which is above 0. Sonic Pi ends the loop there; here it plays on"}},
		{"with_arg_checks(false) { play 60, pan: 2 }", nil},
		{"play_chord [1]\nputs rand, line(1, 2), it\nloop { sleep 1 }\n[1].each { puts it }", nil},
	} {
		var got []string
		h, err := r.Ask(modwire.Question{Ask: modwire.AskHints, Code: c.code})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range h.Mistakes {
			got = append(got, fmt.Sprintf("%d %v %s", m.Line, m.Warning, m.Text))
		}
		same(t, c.code, got, c.want)
	}
}

// A set can go back in time, and what it plays then is at that time, however it
// is asked for (songs_test.go has such sets too).
func TestASleepBelowZero(t *testing.T) {
	for _, step := range []float64{3, 0.01} {
		r := open(t)
		run(t, r, lang.Run{Code: "back = 0.05\nlive_loop :a do\n  sleep -back\n  play 60\n  sleep 1 + back\nend\nlive_loop :b do\n  play 50\n  sleep 0.5\nend\nsleep 1\ntime_warp(-0.2) { play 70 }"})
		var got []string
		for to := step; to < 3+step/2; to += step {
			got = append(got, plays(t, r, to)...)
		}
		same(t, fmt.Sprintf("in steps of %g", step), got, []string{"0 tempo 60",
			// there is nothing before the start of a set
			"0 a said: a sound is asked for 50 ms before the time that has been played (a sleep or a time_warp below 0): it plays now",
			"0 a beep 60", "0 b beep 50", "0.5 b beep 50", "0.8 main beep 70", "0.95 a beep 60", "1 b beep 50", "1.5 b beep 50",
			"1.95 a beep 60", "2 b beep 50", "2.5 b beep 50", "2.95 a beep 60"})
	}
}

// Where nothing in its text says that a set goes back, the first sound that does
// is late, which is said, and there is room for the rest. There is room for half
// a second, as in Sonic Pi; further back than that a sound is late each time.
func TestASleepBelowZeroThatIsNotSeen(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "back = 0 - 0.1\n3.times do\n  sleep 1\n  sleep back\n  play 60\nend"})
	same(t, "not seen", plays(t, r, 4), []string{"0 tempo 60",
		"1 main said: a sound is asked for 100 ms before the time that has been played (a sleep or a time_warp below 0): it plays now",
		"1 main beep 60", "1.8 main beep 60", "2.7 main beep 60"})
	// twice as far as there was room for: the second time there is more
	r = open(t)
	run(t, r, lang.Run{Code: "back = 0 - 0.4\n3.times do\n  sleep 1\n  sleep back\n  play 60\nend"})
	same(t, "far, and not seen", plays(t, r, 4), []string{"0 tempo 60",
		"1 main said: a sound is asked for 400 ms before the time that has been played (a sleep or a time_warp below 0): it plays now",
		"1 main beep 60", "1.2 main beep 60", "1.8 main beep 60"})
	for _, code := range []string{"sleep 1\nsleep -0.5\nplay 60\nsleep 0.6\nplay 61", "use_bpm 120\nsleep 2\nsleep -1\nplay 60\nsleep 1.2\nplay 61"} {
		r = open(t)
		run(t, r, lang.Run{Code: code})
		same(t, "half a second", plays(t, r, 3)[1:], []string{"0.5 main beep 60", "1.1 main beep 61"})
	}
	r = open(t)
	run(t, r, lang.Run{Code: "sleep 1\nsleep -0.7\nplay 60\nsleep 0.5\nplay 61"})
	same(t, "too far", plays(t, r, 3), []string{"0 tempo 60",
		"0.5 main said: a sound is asked for 200 ms before the time that has been played (a sleep or a time_warp below 0): it plays now",
		"0.5 main beep 60", "0.8 main beep 61"})
}

// What is told of a set that goes back takes hold a quarter of a second after
// its time, as the set was worked out up to there; stopping does not wait.
func TestWhatIsToldOfASetThatGoesBack(t *testing.T) {
	const back = "live_loop :a do\n  play 60\n  sleep 0.2\nend\nsleep 9\nsleep -0.1"
	r := open(t)
	run(t, r, lang.Run{Code: back})
	run(t, r, lang.Run{At: 1, Code: "live_loop :a do\n  play 70\n  sleep 0.2\nend"})
	run(t, r, lang.Run{At: 2, Code: "live_loop :a do\n  play 80\n  sleep 0.2\nend"})
	var at []string
	for _, l := range plays(t, r, 3) {
		if f := strings.Fields(l); f[1] != "tempo" && (len(at) == 0 || !strings.HasSuffix(at[len(at)-1], f[len(f)-1])) {
			at = append(at, f[0]+" "+f[len(f)-1])
		}
	}
	same(t, "changes", at, []string{"0 60", "1.4 70", "2 80"})
	r = open(t)
	run(t, r, lang.Run{Code: back})
	if err := r.Stop(1, ""); err != nil {
		t.Fatal(err)
	}
	same(t, "a stop", plays(t, r, 3), []string{"0 tempo 60", "0 a beep 60", "0.2 a beep 60", "0.4 a beep 60", "0.6 a beep 60", "0.8 a beep 60"})
}

// told is what a set opens, ends and changes before a time, and the notes with the
// effect that each plays into, as one line for each.
func told(t *testing.T, r reader, to float64) (out []string) {
	t.Helper()
	for upTo := 0.0; upTo < to; {
		g, err := r.Until(to, 0)
		if err != nil {
			t.Fatal(err)
		}
		upTo = g.UpTo
		for _, e := range g.Events {
			options := ""
			if e.Kind == lang.EventEffect || e.Kind == lang.EventChange {
				for _, o := range e.Options {
					options += fmt.Sprintf(" %s=%v", o.Name, math.Round(o.Value*1000)/1000)
				}
			}
			at := math.Round(e.At*1000) / 1000
			switch e.Kind {
			case lang.EventNote:
				out = append(out, fmt.Sprintf("%v %s %v into %d", at, e.Part, e.Pitch, e.Into))
			case lang.EventEffect:
				out = append(out, fmt.Sprintf("%v %s %d into %d%s", at, e.Voice, e.ID, e.Into, options))
			case lang.EventEffectEnd, lang.EventChange:
				out = append(out, fmt.Sprintf("%v %s %d%s", at, e.Kind, e.ID, options))
			case lang.EventMistake, lang.EventSaid:
				out = append(out, fmt.Sprintf("%v %s", at, e.Text))
			}
		}
	}
	return out
}

// An effect is told of as it opens, with its times in seconds, what plays into it,
// and when it ends: after the last loop that began in it, as in Sonic Pi, whoever
// ended that. A change is of the note or the effect that the code keeps.
func TestTheEffectsOfASet(t *testing.T) {
	voices := []string{"beep"}
	for _, c := range []struct {
		what, code string
		to         float64
		want       []string
	}{
		{"one in another, round notes", "use_bpm 120\nwith_fx :echo, phase: 0.5, decay: 4, mix: 0.3 do\n  play 60\n  with_fx :lpf, cutoff: 80 do\n    play 61\n    sleep 1\n  end\n  play 62\nend\nplay 63", 2, []string{
			"0 echo 1 into 0 decay=2 max_phase=1 phase=0.25 mix=0.3", "0 main 60 into 1", "0 lpf 3 into 1 cutoff=80", "0 main 61 into 3",
			"0.5 effect-end 3", "0.5 main 62 into 1", "0.5 effect-end 1", "0.5 main 63 into 0"}},
		{"round loops, that end", "with_fx :reverb do\n  live_loop :a do\n    play 60\n    sleep 1\n    stop if tick == 1\n  end\n  in_thread do\n    sleep 0.5\n    play 61\n  end\nend", 4, []string{
			"0 reverb 1 into 0", "0 a 60 into 1", "0.5 main 61 into 1", "1 a 60 into 1", "2 effect-end 1"}},
		{"changes", "use_bpm 30\nwith_fx :reverb do |r|\n  s = play 60, sustain: 4\n  sleep 0.5\n  control s, note: 65, note_slide: 1, cutoff: 90\n  control r, mix: 0.2, mix_slide: 0.5\n  control s, note: 70\n  sleep 0.5\n  kill s\nend", 4, []string{
			"0 reverb 1 into 0", "0 main 60 into 1", "1.005 change 2 cutoff=90 note_slide=2 note=65", "1.005 change 1 mix=0.2 mix_slide=1", "1.01 change 2 note=70", "2 effect-end 1", "2.005 change 2 kill=1"}},
		{"one that is none, and one that needs more", "with_fx :nosuch do\n  play 60\nend\nwith_fx :record do\n  play 61\nend", 1, []string{
			"0 with_fx :nosuch isn't available in susynth; the block plays without it", "0 main 60 into 0",
			"0 with_fx :record isn't available in susynth; the block plays without it", "0 main 61 into 0"}},
		{"loops in one that goes by how loud they are", "with_fx :distortion do\n  with_fx :lpf do\n    live_loop(:a) { play 60; sleep 2 }\n    live_loop(:b) { play 61; sleep 2 }\n  end\nend", 1, []string{
			"0 distortion 1 into 0", "0 lpf 2 into 1", "0 a 60 into 2",
			"0 with_fx :distortion is each loop's own here: :a and :b go through one each, and not through one together as in Sonic Pi", "0 b 61 into 2"}},
	} {
		r := open(t)
		run(t, r, lang.Run{Code: c.code, Voices: voices})
		same(t, c.what, told(t, r, c.to), c.want)
	}

	// changed as it plays: the loop plays on in the effect that it began in, and the one round its new version is over as it
	// opens. What a round opens is of that round. A version that fails goes back to the one before, in the same effect.
	r := open(t)
	const set = "with_fx :echo, mix: %s do\n  live_loop :a do\n    with_fx :hpf do\n      play 60\n      sleep 0.5\n      play 61\n      sleep 0.5%s\n    end\n  end\nend"
	open := map[string]bool{}
	notes, echo := 0, ""
	hear := func(to float64) {
		for _, l := range told(t, r, to) {
			switch f := strings.Fields(l); f[1] {
			case "echo":
				if open[f[2]] = true; echo == "" {
					echo = f[2]
				}
			case "hpf":
				if open[f[2]] = true; f[4] != echo {
					t.Errorf("%s, and the loop began in %s", l, echo)
				}
			case "effect-end":
				if !open[f[2]] {
					t.Error(l)
				}
				delete(open, f[2])
			case "a":
				if notes++; !open[f[4]] {
					t.Errorf("%s, into what is not open", l)
				}
			}
		}
	}
	run(t, r, lang.Run{Code: fmt.Sprintf(set, "0.1", ""), Voices: voices})
	hear(1.25)
	run(t, r, lang.Run{Code: fmt.Sprintf(set, "0.2", ""), Voices: voices, At: 1.25})
	hear(2)
	run(t, r, lang.Run{Code: fmt.Sprintf(set, "0.3", "\n nil.sing"), Voices: voices, At: 2})
	hear(6)
	if notes != 12 || !open[echo] || len(open) > 3 {
		t.Errorf("changed twice: %d notes, and open are %v", notes, open)
	}
	if err := r.Stop(6, ""); err != nil {
		t.Fatal(err)
	}
	for _, l := range told(t, r, 7) {
		if f := strings.Fields(l); f[1] != "effect-end" {
			t.Errorf("stopped: %s", l)
		} else {
			delete(open, f[2])
		}
	}
	if len(open) != 0 {
		t.Errorf("stopped, %v are open", open)
	}
}

// Whatever plays into an effect does so while it is open: it is told of before the first, and ends after the last, where a set
// goes back in time or ahead of it too.
func TestWhatPlaysIntoAnEffectFindsItOpen(t *testing.T) {
	for _, code := range []string{
		"live_loop :a do\n  with_fx :level, amp: 0 do\n    time_warp 0.25 do\n      play 60\n    end\n  end\n  sleep 1\nend",
		"live_loop :a do\n  with_fx(:reverb) { with_fx(:echo) { time_warp([0.5, 1.25, 0.1]) { play 60 } } }\n  sleep 0.5\nend",
		"with_fx :reverb do\n  play 50\n  time_warp(-0.1) { play 60 }\n  with_fx(:echo) { time_warp(-0.1) { play 61 } }\nend\nsleep 2",
		"live_loop :a do\n  with_fx :reverb do\n    play 50\n    sleep -0.1\n    with_fx(:echo) { play 60; sleep 1 }\n  end\n  sleep 0.1\nend",
		"with_fx(:reverb) { at([0.5, 1]) { play 60 } }\nwith_fx(:echo) { in_thread { sleep 1; play 61 } }\nsleep 3",
		"live_loop :a do\n  with_fx(:reverb) { with_swing(0.1, pulse: 1) { play 60 }; play_pattern_timed [60, 62], 0.25 }\nend",
	} {
		r := open(t)
		run(t, r, lang.Run{Code: code, Voices: []string{"beep"}})
		open, notes := map[int64]bool{0: true}, 0
		for upTo := 0.0; upTo < 4; {
			g, err := r.Until(4, 0)
			if err != nil {
				t.Fatal(err)
			}
			upTo = g.UpTo
			for _, e := range g.Events {
				switch e.Kind {
				case lang.EventEffectEnd:
					delete(open, e.ID)
				case lang.EventEffect, lang.EventNote:
					if !open[e.Into] {
						t.Errorf("at %.2f a %s plays into what is not open, of\n%s", e.At, e.Kind, code)
					}
					if e.Kind == lang.EventEffect {
						open[e.ID] = true
					} else {
						notes++
					}
				}
			}
		}
		if notes == 0 {
			t.Errorf("no notes, of\n%s", code)
		}
	}
}

// A name that is nobody's is said at its line, and is silent: nothing else plays in
// its place. A sample of the person's own is one.
func TestANameThatIsNobodysIsSilent(t *testing.T) {
	r := open(t)
	const set = "use_synth :saww\nplay 60\nsynth [:nosynth].first\nsample :mykick\nsample :nosuch\nuse_synth :beep\nplay 61"
	var told []string
	for _, m := range run(t, r, lang.Run{Code: set, Voices: []string{"beep"}, Samples: []string{"mykick"}}) {
		told = append(told, fmt.Sprintf("%d %v %s", m.Line, m.Warning, m.Text))
	}
	same(t, "as it is run", told, []string{"5 true there is no sample :nosuch", "1 true there is no synth :saww: it is silent"})
	same(t, "as it plays", plays(t, r, 1), []string{"0 tempo 60", "0 main said: there is no synth :nosynth: it is silent", "0 main mykick 60", "0 main beep 61"})
}

// A sample by its file's path is the person's own of that name in susynth's samples
// folder, as susynth names a file. One that is not there is silent, and said: a sample
// of Sonic Pi's that has the name does not stand in for it.
func TestASampleByItsPath(t *testing.T) {
	r := open(t)
	const set = "sample \"~/loops/break.wav\"\nputs sample_duration(\"/x/break.wav\")\nsample \"C:\\\\my loops\\\\My Break#2.FLAC\", 2\n" +
		"2.times { sample \"~/loops/nosuch.wav\" }\nsample \"~/loops/\"\nsample \"/x/samples\", \"kick\"\nsample \"/x/bd_tek.wav\"\n" +
		"with_sample_bpm(\"/x/break.wav\") { puts current_bpm }\nwith_sample_bpm(\"/x/bd_tek.wav\") { puts current_bpm }\nplay 61"
	run(t, r, lang.Run{Code: set, Voices: []string{"beep"}, Samples: []string{"break", "my_break_sharp_2", "bd_tek"}, Lengths: []float64{2.5, 1}})
	why := func(path, name string) string {
		return `0 main said: sample "` + path + `": a set reads no files: put it in susynth's samples folder, and it plays as :` + name + ". It is silent"
	}
	same(t, "by its path", plays(t, r, 1), []string{"0 tempo 60", "0 main break 60", "0 main said: 2.5", "0 main my_break_sharp_2 60",
		why("~/loops/nosuch.wav", "nosuch"), why("~/loops/", "loops"), why("/x/samples", "samples"), why("/x/bd_tek.wav", "bd_tek"),
		"0 main said: 24.0", "0 main said: 60.0", "0 main beep 61"})
	// a file in a folder of the samples folder, and names that susynth cannot give
	r = open(t)
	run(t, r, lang.Run{Code: "sample '/s/My Kicks/a.wav'\nsample '/s/Snare (1).wav'\nsample '/s/hat.v2.wav'\nsample :my_kicks, 1", Samples: []string{"my_kicks"}, Lengths: []float64{1}})
	same(t, "names", plays(t, r, 1)[1:], []string{
		`0 main said: sample "/s/My Kicks/a.wav": a set reads no files: susynth has the folder my_kicks as one sample, whose files are by their numbers: sample :my_kicks, 0 and so on. It is silent`,
		`0 main said: sample "/s/Snare (1).wav": a set reads no files: put it in susynth's samples folder by a name it can take, as snare_1, and it plays as :snare_1. It is silent`,
		`0 main said: sample "/s/hat.v2.wav": a set reads no files: put it in susynth's samples folder by a name it can take, as hat_v2, and it plays as :hat_v2. It is silent`,
		"0 main my_kicks 60"})
	h, err := r.Ask(modwire.Question{Ask: modwire.AskHints, Code: "sample '/x/My Break.wav'\nsample :break\nsample '/x', 'kick'\nuse_sample_bpm 'a/b.wav'\nsample '/s/hat.v2.wav'"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range h.Mistakes {
		got = append(got, fmt.Sprintf("%d %v %s", m.Line, m.Warning, m.Text))
	}
	same(t, "foreseen", got, []string{
		`1 true sample "/x/My Break.wav": a set reads no files. This plays the one named my_break in susynth's samples folder, and is silent where there is none`,
		`3 true sample "/x": a set reads no folders. Put the files in susynth's samples folder, and name the one that is to play`,
		`4 true sample "a/b.wav": a set reads no files. This plays the one named b in susynth's samples folder, and is silent where there is none`,
		`5 true sample "/s/hat.v2.wav": a set reads no files, and susynth can give no sample this name: put it in the samples folder by a name it can take, as hat_v2, and play :hat_v2`,
	})
}

// The groups of samples, and a word that is shuffled: as in Sonic Pi.
func TestAsSonicPiDoes(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "puts sample_names(:bd).size, sample_names(:bd)[0]\nputs \"abc\".shuffle.chars.sort.join, :abc.shuffle.class, shuffle(\"zz\")\nputs (chord :e3, :minor), (scale 60, :major).to_a.last"})
	same(t, "words", plays(t, r, 1), []string{"0 tempo 60", "0 main said: 15 :bd_808",
		"0 main said: what is left to chance is not as in Sonic Pi: this module's own tables of random numbers play. Its page says how to have Sonic Pi's", `0 main said: "abc" Symbol "zz"`, "0 main said: (ring 52, 55, 59) 72"})
}

// Words of Sonic Pi's whose answers can be told by reading its code: what a block is
// handed, what counts as yes, and what comes back.
func TestWhatWordsAnswer(t *testing.T) {
	for what, c := range map[string]struct {
		code string
		want []string
	}{
		"at, one thing":         {`at([0, 0.5], [:x, :y]) { |v| puts v }`, []string{"0 main said: :x", "0.25 main said: :y"}},
		"at, two":               {`at([0, 0.5], [:x]) { |t, v| puts t, v }`, []string{"0 main said: 0 :x", "0.25 main said: 0.5 :x"}},
		"at, two and no values": {`at([0, 0.5]) { |t, n| puts t, n }`, []string{"0 main said: 0 0", "0.25 main said: 0.5 1"}},
		"at, three":             {`at([0, 0.5], [:x, :y]) { |t, v, n| puts t, v, n }`, []string{"0 main said: 0 :x 0", "0.25 main said: 0.5 :y 1"}},
		"at, a time alone":      {`at(0.5) { |v| puts v }`, []string{"0.25 main said: 0.5"}},
		"on":                    {`[0, 0.0, 2, nil, false, true, -> { 0 }, -> { 3 }, -> { -> { true } }].each_with_index { |c, i| on(c) { puts i } }`, []string{"0 main said: 2", "0 main said: 5", "0 main said: 7", "0 main said: 8"}},
		"halves, doubles":       {`puts halves(48, -3), doubles(48, -3), halves(48, 3), doubles(48, 3), halves(48), doubles(48, 0)`, []string{"0 main said: (ring 48.0, 96.0, 192.0) (ring 48.0, 24.0, 12.0) (ring 48.0, 24.0, 12.0) (ring 48.0, 96.0, 192.0) (ring 48.0) (ring)"}},
		"no root":               {`puts chord(:dim), chord(:sus4, num_octaves: 2), chord(:major, invert: 1), scale(:hex_major6), scale(:major_pentatonic, num_octaves: 2)`, []string{"0 main said: (ring 0, 3, 6) (ring 0, 5, 7, 12, 17, 19) (ring 4, 7, 12) (ring 0, 2, 4, 5, 7, 9, 12) (ring 0, 2, 4, 7, 9, 12, 14, 16, 19, 21, 24)"}},
		"with a root":           {`puts chord(:g3, :dim), chord("g3", "dim"), scale(:g3, :major_pentatonic)`, []string{"0 main said: (ring 55, 58, 61) (ring 55, 58, 61) (ring 55, 57, 59, 62, 64, 67)"}},
		"names in order":        {`puts chord_names.to_a == chord_names.sort, chord_names[0], chord_names.include?("minor"), scale_names.to_a == scale_names.sort, scale_names[0]`, []string{`0 main said: true "+5" true true :acem_asiran`}},
		"version":               {`puts version, version.major, version.minor, version.patch`, []string{"0 main said: v5.1 5 1 0"}},
		"block_duration":        {`use_bpm 240; puts block_duration { sleep 2 }, block_duration { with_bpm(30) { sleep 1 } }`, []string{"2.5 main said: 0.5 2.0"}},
		"buffer":                {`use_bpm 240; puts buffer(:loop_a).duration, buffer(:loop_b, 2).duration`, []string{"0 main said: 2.0 0.5"}},
		"spark":                 {`spark 3, 1, 2; spark [5, 5]; spark (ring 0, true, 6); puts spark_graph, spark_graph([1, [2]])`, []string{`0 main said: "▇▁▄"`, `0 main said: "▁▁"`, `0 main said: "▁▂▇"`, `0 main said: "" "spark error: can't use nested arrays"`}},
		"there and back":        {`puts (ring 7, 8, 9).reflect(3), (ring 7, 8).mirror(2), (ring 7, 8, 9).reflect, (ring 7, 8).mirror`, []string{"0 main said: (ring 7, 8, 9, 8, 7, 8, 9, 8, 7, 8, 9, 8, 7) (ring 7, 8, 8, 7, 7, 8, 8, 7) (ring 7, 8, 9, 8, 7) (ring 7, 8, 8, 7)"}},
		"from a number to it":   {`puts line(70, 70), range(3, 3), range(3, 3, inclusive: true), line(70, 71, steps: 1)`, []string{"0 main said: (ring) (ring) (ring) (ring 70.0)"}},
		"not whole numbers":     {`puts range(8, 5), range(2, 7, 2), range(0, 0.9, step: 0.3), range(3, 1, inclusive: true), (ring 7, 8) + 2, (ring 7, 8) - 2, (ring 7, 8).scale(2), (ring 7) + (ring 8)`, []string{"0 main said: (ring 8.0, 7.0, 6.0) (ring 2.0, 4.0, 6.0) (ring 0.0, 0.3, 0.6) (ring 3.0, 2.0, 1.0) (ring 9.0, 10.0) (ring 5.0, 6.0) (ring 14.0, 16.0) (ring 7, 8)"}},
	} {
		r := open(t)
		run(t, r, lang.Run{Code: "use_bpm 120\n" + c.code})
		got := slices.DeleteFunc(plays(t, r, 4), func(l string) bool { return strings.HasPrefix(l, "0 tempo ") })
		same(t, what, got, c.want)
	}
}

// Which options go by the tempo is Sonic Pi's own list, for each synth and effect by itself. All others are in
// seconds at any tempo, a sample's envelope too. (240 beats a minute: a beat is a quarter of a second.)
func TestWhatGoesByTheTempo(t *testing.T) {
	type is map[string]float64
	for what, c := range map[string]struct {
		code string
		want []is // of each sound and change, what is looked at; -1 is not told
	}{
		"a synth":                   {`synth :prophet, attack: 1, cutoff_slide: 2, res_slide: 4`, []is{{"attack": 0.25, "cutoff_slide": 0.5, "res_slide": 1}}},
		"one of the plain synths":   {`synth :fm, divisor_slide: 2, amp_slide_shape: 3`, []is{{"divisor_slide": 0.5, "amp_slide_shape": 3}}},
		"what is not in the list":   {`synth :bass_highend, drive_slide: 2, amp_slide: 2`, []is{{"drive_slide": 2, "amp_slide": 0.5}}},
		"a time that is no slide":   {`synth :organ_tonewheel, rs_delay: 2, bass_slide: 2`, []is{{"rs_delay": 0.5, "bass_slide": 2}}},
		"where a set gives none":    {`synth :zawa; synth :winwood_lead; synth :zawa, phase: 2`, []is{{"phase": 0.25}, {"ramp_length": 0.05}, {"phase": 0.5}}},
		"slide: as a sound starts":  {`synth :prophet, slide: 2, amp_slide: 2`, []is{{"note_slide": 2, "res_slide": 2, "amp_slide": 0.5, "rate_slide": -1, "slide": -1}}},
		"slide: in control":         {`s = synth :prophet; control s, slide: 2, amp: 2, amp_slide: 1`, []is{{}, {"note_slide": 0.5, "res_slide": 0.5, "amp_slide": 0.25, "rate_slide": -1}}},
		"any option in control":     {`s = synth :zawa; control s, phase: 2, range: 2`, []is{{}, {"phase": 0.5, "range": 2}}},
		"a sample":                  {`sample :loop_amen, attack: 1, decay: 2, sustain: 3, release: 4, pan_slide: 2, rate_slide: 2, hpf_slide: 2`, []is{{"attack": 1, "decay": 2, "sustain": 3, "release": 4, "pan_slide": 0.5, "rate_slide": 2, "hpf_slide": 2}}},
		"slide: of a sample":        {`s = sample :loop_amen, slide: 2; control s, slide: 2, lpf: 90`, []is{{"amp_slide": 2, "pan_slide": 2, "cutoff_slide": -1, "threshold_slide": -1}, {"amp_slide": 0.5, "cutoff_slide": -1}}},
		"slide: of one with more":   {`sample :loop_amen, slide: 2, compress: 1`, []is{{"amp_slide": 2, "threshold_slide": 2, "note_slide": -1}}},
		"an effect":                 {`with_fx(:gverb, mix_slide: 2, damp_slide: 2) { |f| play 60; control f, slide: 2, dry_slide: 2 }`, []is{{"mix_slide": 0.5, "damp_slide": 2}, {}, {"mix_slide": 0.5, "dry_slide": 2, "damp_slide": -1}}},
		"an effect with none given": {`with_fx(:echo, slide: 2, decay: 4) { play 60 }`, []is{{"phase": 0.0625, "max_phase": 0.5, "decay": 1, "phase_slide": 2, "slide": -1}, {}}},
		"one whose decay is none":   {`with_fx(:flanger, decay: 4) { play 60 }`, []is{{"phase": 1, "decay": 4}, {}}},
	} {
		r := open(t)
		run(t, r, lang.Run{Code: "use_bpm 240\n" + c.code, Voices: []string{"beep"}})
		g, err := r.Until(1, 0)
		if err != nil {
			t.Fatal(what, err)
		}
		var got []is
		for _, e := range g.Events {
			if e.Kind != lang.EventNote && e.Kind != lang.EventChange && e.Kind != lang.EventEffect {
				continue
			}
			m := is{}
			for _, o := range e.Options {
				m[o.Name] = o.Value
			}
			got = append(got, m)
		}
		if len(got) != len(c.want) {
			t.Errorf("%s: %d sounds and changes: %+v", what, len(got), g.Events)
			continue
		}
		for i, want := range c.want {
			for o, x := range want {
				if v, told := got[i][o]; told != (x != -1) || told && math.Abs(v-x) > 1e-9 {
					t.Errorf("%s: %d: %s is %v (told: %v), and should be %v", what, i+1, o, v, told, x)
				}
			}
		}
	}
}

// Each synth and effect that a set can name has its line in Sonic Pi's list.
func TestEverySoundIsInTheTempoList(t *testing.T) {
	b, err := os.ReadFile("names.txt")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for l := range strings.Lines(string(b)) {
		if !strings.HasPrefix(l, "#") {
			lines = append(lines, strings.TrimSpace(l))
		}
	}
	if len(lines) != 4 {
		t.Fatalf("%d lines", len(lines))
	}
	has := map[string]bool{}
	for s := range strings.SplitSeq(lines[2], ",") {
		name, _, _ := strings.Cut(s, ":")
		has[name] = true
	}
	for _, name := range strings.Split(lines[0], ",") {
		if !has[name] {
			t.Errorf("the synth %s is not in it", name)
		}
	}
	for _, name := range strings.Split(lines[1][strings.LastIndex(lines[1], "~")+1:], ",") {
		if !has["fx_"+name] {
			t.Errorf("the effect %s is not in it", name)
		}
	}
}

// A list in brackets with its name first is one however it is written: with its bracket right behind a
// word, its line ending anywhere, and texts in it.
func TestAListInBrackets(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: `play(ring
  60, 64, 67).tick, release: 0.1
play_chord(chord
  :c4, :minor)
play(
  ring 72, 74).tick
x = [1, 2].zip(ring # two
  3, 4)
puts x, (ring "a", "b, (ring c", 'd'), (knit "x", 2, "y", 1), (ring "one"), ( ring 5 ), "(ring 1, 2)"
sample (ring "bd_tek", "elec_blip").tick
(
  ring 80, 81).each { |n| play n }`, Voices: []string{"beep"}, Samples: []string{"bd_tek"}})
	same(t, "lists", plays(t, r, 1), []string{"0 tempo 60", "0 main beep 60", "0 main beep 60", "0 main beep 63", "0 main beep 67", "0 main beep 74",
		`0 main said: [[1, 3], [2, 4]] (ring "a", "b, (ring c", "d") (ring "x", "x", "y") (ring "one") (ring 5) "(ring 1, 2)"`,
		"0 main bd_tek 60", "0 main beep 80", "0 main beep 81"})
}

// Ruby's converters whose tables state no licence are not there, nor are the
// tables: made to load one, Ruby has nothing to convert with. Those a set might
// use are.
func TestWhatIsLeftOutIsNotThere(t *testing.T) {
	const try = `names.each do |n, letter|
  begin
    puts "#{n} converts" if letter.encode(n)
  rescue EncodingError => e
    puts "#{n} #{e.class.name.split("::").last}"
  end
end
`
	r := open(t)
	run(t, r, lang.Run{Code: `names = { "Big5" => "\u4e00", "Shift_JIS" => "\u4e00", "EUC-JP" => "\u4e00", "GB2312" => "\u4e00", "GBK" => "\u4e00", "EUC-KR" => "\u4e00", "GB18030" => "\u4e00", "UTF8-MAC" => "\u00e9", "ISO-8859-1" => "\u00e9", "UTF-16LE" => "\u4e00" }
` + try})
	same(t, "as it is", plays(t, r, 1)[1:], []string{
		`0 main said: "Big5 ConverterNotFoundError"`, `0 main said: "Shift_JIS ConverterNotFoundError"`, `0 main said: "EUC-JP ConverterNotFoundError"`,
		`0 main said: "GB2312 ConverterNotFoundError"`, `0 main said: "GBK ConverterNotFoundError"`, `0 main said: "EUC-KR ConverterNotFoundError"`,
		`0 main said: "GB18030 ConverterNotFoundError"`, `0 main said: "UTF8-MAC ConverterNotFoundError"`,
		`0 main said: "ISO-8859-1 converts"`, `0 main said: "UTF-16LE converts"`,
	})
	r = open(t)
	run(t, r, lang.Run{Code: "$LOADED_FEATURES.reject! { |f| f.start_with?(\"enc/trans/\") }\nnames = { \"Big5\" => \"\\u4e00\", \"Shift_JIS\" => \"\\u4e00\", \"GB2312\" => \"\\u4e00\" }\n" + try})
	for _, l := range plays(t, r, 1)[1:] {
		if strings.Contains(l, "converts") {
			t.Errorf("made to load it: %s", l)
		}
	}
}

// The gems that npm's Ruby has beside its own files are not there: the folder
// they were in is empty, and what is at their places is no file. Ruby's own
// file is there, so that it is not this test that finds none.
func TestTheGemsAreNotThere(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: `puts Dir.children("/bundle").inspect, File.size("/usr/local/lib/ruby/4.0.0/wasm32-wasi/rbconfig.rb") > 1000
%w[/bundle/setup.rb /bundle/gems/test-unit-3.6.2/lib/test-unit.rb /bundle/gems/js-2.10.1/lib/js.rb].each do |f|
  begin
    require f
    puts "#{f} is there"
  rescue LoadError
    puts "none"
  end
end
puts require("logger")
`})
	same(t, "the gems", plays(t, r, 1)[1:], []string{`0 main said: "[]" true`, `0 main said: "none"`, `0 main said: "none"`, `0 main said: "none"`, "0 main said: true"})
}
