package language_test

import (
	"fmt"
	"math"
	"math/rand/v2"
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

func run(t *testing.T, r reader, x lang.Run) []lang.Mistake {
	t.Helper()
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
		{"play 60", "main 1-1", "", "tempo 60"},
		{"use_bpm 120\nuse_synth :saw\n", "", "", "tempo 120"},
		{"# one\nlive_loop :a do\n  # two\n  sample :bd_haus\n  sleep 1\nend\n\nplay 1\nplay 2\nlive_loop :b do sleep 1 end\n", "a 2-6, main 8-9, b 10-10", "1 one, 3 two", "tempo 60, bd_haus"},
		{"in_thread name: :named do\n  sleep 1\nend\nin_thread do\n  play 1\nend\nlive_loop(:x, sync: :y) { sleep 1 }\n", "named 1-3, main 4-5, x 7-7", "", "tempo 60"},
		{"live_loop :out do\n  play 1\n  live_loop :in do\n    sleep 1\n  end\n  sleep 1\nend\n", "out 1-2, in 3-5", "", "tempo 60"},
		{"live_loop :a do\n sleep 1\nend\nlive_loop :a do\n sleep 2\nend\n", "a 4-6", "", "tempo 60"},
		{"x = <<~T\n  # not a comment\nT\n# a comment\nputs \"# nor this\"", "", "4 a comment", "tempo 60"},
		{"live_loop :\"a b\" do\n  play \"#{1 + 1}\".to_i\n  sleep 1\nend", "a b 1-4", "", "tempo 60"},
		{"with_fx :echo do\n  live_loop :far do\n    sleep 1\n  end\nend", "far 2-4, main 1-1", "", "tempo 60"},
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
	const set = "use_synth :saww\nsample :bd_house\nwith_fx :reverb do\n  play 60\nend\nsample :bd_haus\nmidi 60"
	if got := ask(modwire.AskMistakes, set); got != "1 true there is no synth :saww: :beep plays instead\n2 true there is no sample :bd_house" &&
		got != "2 true there is no sample :bd_house\n1 true there is no synth :saww: :beep plays instead" {
		t.Errorf("mistakes:\n%s", got)
	}
	if got := ask(modwire.AskHints, set); got != "3 true with_fx is not heard yet: its block plays without the effect. A comment such as # drums through reverb puts a whole loop through one\n7 true midi is not sent yet" {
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
		"2.5 tempo 120", "2.5 a beep 83", "2.5 new beep 3",
		"3 a beep 84", "3 new beep 3", "3.5 a beep 85", "3.5 new beep 3",
	})
	// a version that fails as it is taken in: the one that plays goes on, and
	// what is wrong is said
	run(t, r, lang.Run{At: 4, Code: "use_bpm 120\nlive_loop :a do\n  play 40\n  sleep 0.5\n  nil.sing\nend"})
	same(t, "a version that fails at once", plays(t, r, 5.1), []string{"4 tempo 120",
		"4 a mistake: live_loop :a: NoMethodError: undefined method 'sing' for nil", "4 a said: :a kept the old version",
		"4 a beep 86", "4.5 a beep 87", "5 a beep 88"})
	// and one that fails later: the last that worked comes back, in its place
	run(t, r, lang.Run{At: 5.25, Code: "use_bpm 120\nlive_loop :a do\n  play 20 + tick\n  sleep 0.75\n  nil.sing\n  sleep 0.25\nend"})
	same(t, "a version that fails later", plays(t, r, 6.6), []string{"5.25 tempo 120",
		"5.375 a mistake: live_loop :a: NoMethodError: undefined method 'sing' for nil",
		"5.375 a said: :a went back to the version that worked", "5.5 a beep 89", "6 a beep 90", "6.5 a beep 91"})
	// stopped, it plays again with the next run, as new
	if err := r.Stop(7, "a"); err != nil {
		t.Fatal(err)
	}
	run(t, r, lang.Run{At: 8, Code: "live_loop :a do\n  play 60 + tick\n  sleep 1\nend"})
	same(t, "stopped and run again", plays(t, r, 10), []string{"8 tempo 60", "8 a beep 60", "9 a beep 61"})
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
		"two that wake each other":   {"live_loop :a do\n  cue :x\n  sync :y\nend\nlive_loop :b do\n  cue :y\n  sync :x\nend", "did not sleep"},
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

// What a sound's options are called, and that their times are in seconds.
func TestASoundsOptions(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "use_bpm 120\nuse_synth :tb303\nplay :e3, amp: 2, attack: 1, release: 2, cutoff: 80, note_slide: 1, wave: 1\nsample :loop_amen, beat_stretch: 4, sustain: 1\nplay 60, amp: 0"})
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
	if o := of(sample); sample.Voice != "loop_amen" || sample.Drum != "loop_amen" || sample.Length != 0.5 || math.Abs(o["rate"]-1.75331/2) > 1e-9 {
		t.Errorf("a sample: %+v", sample)
	}
	// 0 would be a note that does not say how hard it is played
	if o := of(soft); soft.Level != 0.001 || o["amp"] != 0 {
		t.Errorf("a silent note: %+v", soft)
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
// is late, which is said, and there is room for the rest. Further back than there
// is room for, a sound is late each time.
func TestASleepBelowZeroThatIsNotSeen(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "back = 0 - 0.1\n3.times do\n  sleep 1\n  sleep back\n  play 60\nend"})
	same(t, "not seen", plays(t, r, 4), []string{"0 tempo 60",
		"1 main said: a sound is asked for 100 ms before the time that has been played (a sleep or a time_warp below 0): it plays now",
		"1 main beep 60", "1.8 main beep 60", "2.7 main beep 60"})
	r = open(t)
	run(t, r, lang.Run{Code: "sleep 1\nsleep -0.4\nplay 60\nsleep 0.5\nplay 61"})
	same(t, "too far", plays(t, r, 3), []string{"0 tempo 60",
		"0.75 main said: a sound is asked for 150 ms before the time that has been played (a sleep or a time_warp below 0): it plays now",
		"0.75 main beep 60", "1.1 main beep 61"})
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

// The groups of samples, and a word that is shuffled: as in Sonic Pi.
func TestAsSonicPiDoes(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "puts sample_names(:bd).size, sample_names(:bd)[0]\nputs \"abc\".shuffle.chars.sort.join, :abc.shuffle.class, shuffle(\"zz\")\nputs (chord :e3, :minor), (scale 60, :major).to_a.last"})
	same(t, "words", plays(t, r, 1), []string{"0 tempo 60", "0 main said: 15 bd_808", "0 main said: abc Symbol zz", "0 main said: (ring 52, 55, 59) 72"})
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
		"0 main said: Big5 ConverterNotFoundError", "0 main said: Shift_JIS ConverterNotFoundError", "0 main said: EUC-JP ConverterNotFoundError",
		"0 main said: GB2312 ConverterNotFoundError", "0 main said: GBK ConverterNotFoundError", "0 main said: EUC-KR ConverterNotFoundError",
		"0 main said: GB18030 ConverterNotFoundError", "0 main said: UTF8-MAC ConverterNotFoundError",
		"0 main said: ISO-8859-1 converts", "0 main said: UTF-16LE converts",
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
	same(t, "the gems", plays(t, r, 1)[1:], []string{"0 main said: [] true", "0 main said: none", "0 main said: none", "0 main said: none", "0 main said: true"})
}
