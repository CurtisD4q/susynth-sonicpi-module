package language_test

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/langhelp"
	"github.com/CurtisD4q/susynth/kit/modwire"

	"github.com/CurtisD4q/susynth-sonicpi-module/language/chance"
	"github.com/CurtisD4q/susynth-sonicpi-module/language/shut"
)

// steps are five tables in which each number is a step up from the last, whatever is asked for: 0 to 9 of 10, round and round.
func steps(t *testing.T) *chance.Tables {
	t.Helper()
	five := map[string][]byte{}
	for _, name := range chance.Names {
		b := make([]byte, 0, 2*chance.Len)
		for i := range chance.Len {
			v := 1600 + 3276*(i%10)
			b = append(b, byte(v), byte(v>>8))
		}
		five[name] = b
	}
	got, err := chance.Of(five)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// openWith opens a copy as the helper does, with a person's tables.
func openWith(t *testing.T, tables *chance.Tables) reader {
	t.Helper()
	sum, err := os.ReadFile("shut/reader.sha256")
	if err != nil {
		t.Fatal(err)
	}
	open := shut.Open(func() (string, error) { return readerFile, nil }, strings.TrimSpace(string(sum)), tables)
	var c langhelp.Language
	for range 2 { // the second is given them where the first was
		if c, err = open(t.Context(), ""); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(c.Close)
	}
	ask := func(q []byte) ([]byte, error) { return c.Ask(t.Context(), q) }
	return reader{Asked: modwire.Asked{Ask: modwire.Asker(ask)}, call: ask}
}

const byChance = "use_random_seed 0\n12.times do\n  play rrand_i(60, 69)\n  sleep 0.125\nend"

func pitches(t *testing.T, r reader, at float64, code string) (out []float64, said []string) {
	t.Helper()
	run(t, r, lang.Run{Code: code, At: at, Afresh: true})
	g, err := r.Until(at+4, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range g.Events {
		switch e.Kind {
		case lang.EventNote:
			out = append(out, e.Pitch)
		case lang.EventSaid:
			said = append(said, e.Text)
		}
	}
	return out, said
}

// With tables put in, a set's choices are by them, and it is said once which tables play. Without, they are the module's own, and
// that is said. A set that leaves nothing to chance says nothing of it.
func TestTheTablesThatArePutInPlay(t *testing.T) {
	r := open(t)
	own, said := pitches(t, r, 0, byChance)
	if len(own) != 12 || len(said) != 1 || !strings.Contains(said[0], "is not as in Sonic Pi") {
		t.Errorf("with its own it plays %v and says %q", own, said)
	}
	if notes, said := pitches(t, r, 4, "play 60"); len(notes) != 1 || len(said) != 0 {
		t.Errorf("of a set with no chance in it: %q", said)
	}
	if a, err := r.call([]byte("tables\tsonic-pi")); err != nil || !strings.Contains(string(a), "a set has been run") {
		t.Errorf("after a set: %.80s (%v)", a, err)
	}

	r = openWith(t, steps(t))
	got, said := pitches(t, r, 0, byChance)
	for i, p := range got {
		if want := 60 + float64((i+1)%10); p != want { // the first number is passed over, as in Sonic Pi
			t.Fatalf("note %d is %g and not %g: %v", i, p, want, got)
		}
	}
	if len(got) != 12 || slices.Equal(got, own) || len(said) != 1 || !strings.Contains(said[0], "sonicpi-tables, which are not Sonic Pi's") {
		t.Errorf("it plays %v and says %q", got, said)
	}
	again, _ := pitches(t, r, 4, byChance)
	if !slices.Equal(got, again) {
		t.Errorf("and then %v", again)
	}
}

// Whose tables play is said in the language's own words too, for modules check.
func TestWhoseTablesAreSaidOfTheLanguage(t *testing.T) {
	for _, whose := range []string{chance.SonicPis, chance.Faulty, ""} {
		r := open(t)
		if whose != "" {
			if a, err := r.call([]byte("tables\t" + whose)); err != nil || string(a) != "{}" {
				t.Fatalf("%s: %s (%v)", whose, a, err)
			}
		}
		a, err := r.Ask(modwire.Question{Ask: modwire.AskDescribe})
		if err != nil {
			t.Fatal(err)
		}
		if cannot := fmt.Sprint(a.Description); strings.Contains(cannot, "choose by chance as Sonic Pi does") != (whose != chance.SonicPis) {
			t.Errorf("%q: %s", whose, cannot)
		}
	}
	for _, bad := range []string{"tables\t", "tables\tsomebody", "tables\tothers\tmore"} {
		if a, err := open(t).call([]byte(bad)); err != nil || !strings.Contains(string(a), `"error"`) {
			t.Errorf("%q: %s (%v)", bad, a, err)
		}
	}
}
