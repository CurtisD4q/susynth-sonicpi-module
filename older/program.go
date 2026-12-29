package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/modwire"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// The older program has tests of its own. What each came to in this module is on the page
// testsPage, which this writes: those of the language are asked here again of the language of this tree, with the sets they
// have there, and the rest have a word on where they went.

const testsPage = "TESTS.md"

// What became of a test.
const (
	again   = "asked again" // here, below (oldTests)
	held    = "held"        // by a test of this module's, which is named
	changed = "otherwise"   // on purpose: this module goes by Sonic Pi, and the older program did not
	hosts   = "susynth's"   // it is of what susynth does with any language
	gone    = "no meaning"  // it is of how the older program was made, and nothing here is made so
	without = "not here"    // what it asks for is not in this module
)

// An oldTest is a test of the older program's, or all of a file's or a folder's that no line of their own have.
type oldTest struct {
	where string // the file under internal/, or a folder, and the test after a colon
	what  string
	word  string
	ask   func(*asking) // asked again: what is to come of it
	// why it does not come of it here, where that is known: then it is a fault of this command if it does
	why string
}

// An asking is one test, asked of a copy of the language of its own.
type asking struct {
	l     modwire.Asked
	lines []string         // what it gave until now, and the last answer's
	ids   map[int64]string // what each sound and each effect is called here
	fx    int
	wrong []string
	err   error
}

func (a *asking) no(format string, args ...any) {
	a.wrong = append(a.wrong, fmt.Sprintf(format, args...))
}

var sampleNames = []string{"bd_haus", "drum_snare_hard", "loop_amen"}

// run has a set play from a time, and says what is said of it at once. The older program begins a set at 60 beats a minute, and the language
// here at 120, as Sonic Pi does now: a set that names no tempo is given 60, in its first line, so that the lines stay as they are.
func (a *asking) run(at float64, set string) []lang.Mistake {
	if !strings.Contains(set, "use_bpm") {
		set = "use_bpm 60; " + set
	}
	m, err := a.l.Run(lang.Run{Code: set, At: at, Voices: voices.Names(), Samples: sampleNames})
	a.err = errors.Join(a.err, err)
	for _, x := range m {
		a.lines = append(a.lines, fmt.Sprintf("at-once %d %s", x.Line, x.Text))
	}
	return m
}

// until has it go on to a time, and keeps what it gives as lines of words.
func (a *asking) until(to float64) {
	for from := -1.0; a.err == nil; {
		g, err := a.l.Until(to, 0)
		if err != nil {
			a.err = err
			return
		}
		for _, e := range g.Events {
			a.lines = append(a.lines, a.line(e))
		}
		if g.UpTo >= to {
			return
		}
		if g.UpTo <= from && len(g.Events) == 0 {
			a.err = fmt.Errorf("it stands still at %g s", from)
		}
		from = g.UpTo
	}
}

func (a *asking) play(to float64, set string) { a.run(0, set); a.until(to) }

// named is what a sound (id=1) or an effect (fx=1) is called, each counted from 1 as they come.
func (a *asking) named(n int64, effect bool) string {
	if a.ids[n] == "" {
		if a.ids[n] = fmt.Sprintf("id=%d", len(a.ids)-a.fx+1); effect {
			a.fx++
			a.ids[n] = fmt.Sprintf("fx=%d", a.fx)
		}
	}
	return a.ids[n]
}

func (a *asking) line(e lang.Event) string {
	f := []string{strconv.FormatFloat(e.At, 'f', 3, 64), e.Part}
	switch e.Kind {
	case lang.EventNote:
		if f = append(f, "note", e.Voice); e.Drum == "" {
			f = append(f, "n="+num(e.Pitch))
		}
	case lang.EventSaid:
		return strings.Join(append(f, "said", e.Text), " ")
	case lang.EventMistake:
		return strings.Join(append(f, "mistake", fmt.Sprintf("line=%d", e.Line), e.Text), " ")
	case lang.EventMIDI:
		return strings.Join(append(f, "midi", strings.Trim(fmt.Sprint(e.Bytes), "[]")), " ")
	case lang.EventOSC:
		f = append(f, "osc", e.Text)
		for _, v := range e.Values {
			f = append(f, num(v.Number)+v.Text)
		}
		return strings.Join(f, " ")
	case lang.EventTempo:
		return strings.Join(append(f, "tempo", num(e.Tempo)), " ")
	default:
		f = append(f, e.Kind, e.Voice)
	}
	if e.ID != 0 {
		f = append(f, a.named(e.ID, e.Kind == lang.EventEffect))
	}
	if e.Into != 0 {
		f = append(f, "in-"+a.named(e.Into, true))
	}
	for _, o := range e.Options {
		f = append(f, o.Name+"="+num(o.Value))
	}
	return strings.Join(f, " ")
}

func num(v float64) string { return strconv.FormatFloat(rounded(v), 'f', -1, 64) }

// count is how many lines have all these words in them, in their order.
func (a *asking) count(words string) (n int) {
	for _, l := range a.lines {
		rest, all := " "+l+" ", true
		for _, w := range strings.Fields(words) {
			_, after, ok := strings.Cut(rest, " "+w+" ")
			if all = all && ok; !all {
				break
			}
			rest = " " + after
		}
		if all {
			n++
		}
	}
	return n
}

func (a *asking) has(lines ...string) {
	for _, l := range lines {
		if a.count(l) == 0 {
			a.no("it gives no %q", l)
		}
	}
}

func (a *asking) hasnt(lines ...string) {
	for _, l := range lines {
		if a.count(l) > 0 {
			a.no("it gives %q", l)
		}
	}
}

// says is that these stand in what it said, or in what went wrong.
func (a *asking) says(texts ...string) {
	all := strings.Join(a.lines, "\n")
	for _, t := range texts {
		if !strings.Contains(all, t) {
			a.no("it does not say %q", t)
		}
	}
}

func (a *asking) saysNot(texts ...string) {
	all := strings.Join(a.lines, "\n")
	for _, t := range texts {
		if strings.Contains(all, t) {
			a.no("it says %q", t)
		}
	}
}

// change is the test of a change: a set, another at a time, and on to the end.
func (a *asking) change(first, then string, at, end float64) {
	a.run(0, first)
	a.until(at)
	a.run(at, then)
	a.until(end)
}

// testName finds the tests in a file.
var testName = regexp.MustCompile(`(?m)^func (Test\w+)\(t \*testing\.T\)`)

// testsOf are the older program's tests, as file:name, the files from internal/ or cmd/ on.
func testsOf(src string) (out []string, err error) {
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(src, top), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, "_test.go") {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			file, err := filepath.Rel(filepath.Join(src, "internal"), p)
			if err != nil {
				return err
			}
			for _, m := range testName.FindAllSubmatch(b, -1) {
				if name := string(m[1]); name != "TestMain" {
					out = append(out, filepath.ToSlash(file)+":"+name)
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(out)
	return out, nil
}

// wordOn is the line that is for a test: its own, its file's, or its folder's.
func wordOn(test string) (int, bool) {
	file, _, _ := strings.Cut(test, ":")
	for _, where := range []string{test, file} {
		if i := slices.IndexFunc(oldTests, func(o oldTest) bool { return o.where == where }); i >= 0 {
			return i, true
		}
	}
	for dir := filepath.ToSlash(filepath.Dir(file)); dir != "."; dir = filepath.ToSlash(filepath.Dir(dir)) {
		if i := slices.IndexFunc(oldTests, func(o oldTest) bool { return o.where == dir+"/" }); i >= 0 {
			return i, true
		}
	}
	return 0, false
}

// againstTests asks the older program's tests again, and holds the page of them to what comes of it.
func againstTests(work string, rewrite bool) error {
	s, err := prepare(work)
	if err != nil {
		return err
	}
	all, err := testsOf(s.src)
	if err != nil {
		return err
	}
	say, err := sayerOf(s, work)
	if err != nil {
		return err
	}
	n := make([]int, len(oldTests))
	for _, t := range all {
		i, ok := wordOn(t)
		if !ok {
			return fmt.Errorf("nobody has said anything of the older program's test %s", t)
		}
		n[i]++
	}
	came := make([]string, len(oldTests))
	bad := 0
	for i, o := range oldTests {
		if n[i] == 0 {
			return fmt.Errorf("%s is no test of the older program's", o.where)
		}
		if o.ask == nil {
			continue
		}
		wrong, err := say.ask(o)
		if err != nil {
			return fmt.Errorf("%s: %w", o.where, err)
		}
		switch {
		case len(wrong) == 0 && o.why == "":
			came[i] = "yes"
		case len(wrong) > 0 && o.why != "":
			came[i] = "**no**: " + o.why
		case len(wrong) == 0:
			came[i], bad = "yes", bad+1
			fmt.Printf("%s: it passes, and %q is said of it\n", o.where, o.why)
		default:
			came[i], bad = "**no**: "+strings.Join(wrong, "; "), bad+1
			fmt.Printf("%s:\n  %s\n", o.where, strings.Join(wrong, "\n  "))
		}
	}
	page := pageOfTests(len(all), n, came)
	if work, err := os.ReadFile(filepath.Join(kept, testsPage)); rewrite {
		if err := write(filepath.Join(kept, testsPage), page); err != nil {
			return err
		}
	} else if err != nil || string(work) != string(page) {
		bad++
		fmt.Printf("%s is not what comes of it\n", testsPage)
	}
	if bad > 0 {
		return fmt.Errorf("%d things are not as they were said to be", bad)
	}
	fmt.Println("what comes of the older program's tests is what the page says")
	return nil
}

// ask asks one test of a new copy of the language.
func (s sayer) ask(o oldTest) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	c, err := s.open(ctx, "")
	if err != nil {
		return nil, err
	}
	defer c.Close()
	a := &asking{l: modwire.Asked{Ask: modwire.Asker(func(q []byte) ([]byte, error) { return c.Ask(ctx, q) })}, ids: map[int64]string{}}
	o.ask(a)
	if len(a.wrong) > 0 && o.why == "" && os.Getenv("OLDER_TESTS_SAY") != "" { // to see why
		fmt.Printf("%s gives\n  %s\n", o.where, strings.Join(a.lines, "\n  "))
	}
	return a.wrong, a.err
}

// pageOfTests is the page: how many there are of each kind, what was asked again, and where the others went.
func pageOfTests(all int, n []int, came []string) []byte {
	var b strings.Builder
	count, passed := map[string]int{}, 0
	for i, o := range oldTests {
		if count[o.word] += n[i]; came[i] == "yes" {
			passed += n[i]
		}
	}
	fmt.Fprintf(&b, `# What became of the older program's tests

Written by `+"`go run ./older tests -write`"+`, not by hand; `+"`go run ./older tests`"+` makes it again and says what is not as here. The tests are
those of `+"`susynth-sonicpi`"+` 1.4.1, %d of them, read at the commit that [README.md](README.md) names.

| | How many |
| --- | --- |
| **asked again** of the language here, with the sets they have there | %d, of which %d pass |
| **held** by a test of this module | %d |
| **otherwise** here, on purpose: this module goes by Sonic Pi, and the older program did not | %d |
| **not here**: what they ask for is not in this module | %d |
| **susynth's**: what it does with a set in any language, and has its own tests of | %d |
| **no meaning** here: of how the older program was made inside | %d |

## Asked again

Each has a new copy of the language, in the sandbox the helper runs it in, with Sonic Pi's tables of random numbers put in. What is
to come of it is what the older test wants, in this module's words for it. A set that names no tempo is given the 60 beats a minute that the older program
begins at; the language here begins at 120, as Sonic Pi does now.

| Test | What it holds | Passes |
| --- | --- | --- |
`, all, count[again], passed, count[held], count[changed], count[without], count[hosts], count[gone])
	for i, o := range oldTests {
		if o.word == again {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", o.where, o.what, came[i])
		}
	}
	for _, part := range []struct{ word, title, head string }{
		{held, "Held by a test of this module", "What holds it here"}, {changed, "Otherwise here, on purpose", "What is so here"},
		{without, "Not here", "What there is"}, {hosts, "susynth's", "What they are of"}, {gone, "No meaning here", "Why"},
	} {
		fmt.Fprintf(&b, "\n## %s\n\n| Test | How many | %s |\n| --- | --- | --- |\n", part.title, part.head)
		for i, o := range oldTests {
			if o.word == part.word {
				fmt.Fprintf(&b, "| `%s` | %d | %s |\n", o.where, n[i], o.what)
			}
		}
	}
	return []byte(b.String())
}
