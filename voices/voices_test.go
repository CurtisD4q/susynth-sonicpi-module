package voices_test

import (
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// Every synth sounds as it did in the older program, for 40 notes with their
// options and control changes, to the bit. testdata/sound.txt has the sums of
// what the older program's own code gives for them ("go run ./older voices" has it
// give them again), and for those that were changed since (voicetest.Changed) of
// what this code gave then. It is not written anew without the owner's word.
func TestTheSoundOfEverySynthIsAsItWas(t *testing.T) {
	b, err := os.ReadFile("testdata/sound.txt")
	if err != nil {
		t.Fatal(err)
	}
	was := map[string]string{}
	for line := range strings.Lines(string(b)) {
		name, sum, _ := strings.Cut(strings.TrimSpace(line), " ")
		was[name] = sum
	}
	if len(was) != len(voices.Names()) {
		t.Errorf("%d synths, and the sums of %d", len(voices.Names()), len(was))
	}
	for _, name := range voices.Names() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sum, peak, err := voicetest.Sum(name, voicetest.Note.Start)
			if err != nil {
				t.Fatal(err)
			}
			if sum != was[name] {
				t.Error("does not sound as it did")
			}
			if peak < 0.01 {
				t.Errorf("is all but silent: %g at its loudest", peak)
			}
		})
	}
}

// A synth that is not here does not play as another: it is an error.
func TestASynthThatIsNotHere(t *testing.T) {
	for _, name := range []string{"rhodey", "sc808_snare", "piano", "saww", ""} {
		_, err := voices.New(name, voicetest.Rate, 0, 0, voices.Params{Note: 60, Amp: 1}, 1)
		if err == nil || err.Error() != "the synth :"+name+" does not exist" {
			t.Errorf("%q: %v", name, err)
		}
	}
}

// Each of Sonic Pi's synths, as the language knows them, is in the list of
// licences: with the synths that are here, or with those that are not.
func TestEverySynthHasItsEntry(t *testing.T) {
	b, err := os.ReadFile("THIRD-PARTY.md")
	if err != nil {
		t.Fatal(err)
	}
	in, out, ok := strings.Cut(string(b), "\n## Not here\n")
	if !ok {
		t.Fatal("no list of what is not here")
	}
	first := func(text string) (names []string) { // what the first cell of each row names
		for line := range strings.Lines(text) {
			if !strings.HasPrefix(line, "| `") {
				continue
			}
			for i, s := range strings.Split(strings.Split(line, "|")[1], "`") {
				if i%2 == 1 && !strings.HasSuffix(s, ".go") {
					names = append(names, s)
				}
			}
		}
		slices.Sort(names)
		return names
	}
	if got := first(in); !slices.Equal(got, voices.Names()) {
		t.Errorf("the list has %v, and there are %v", got, voices.Names())
	}
	all := strings.Split(namesTxt(t)[0], ",")
	slices.Sort(all)
	both := append(first(in), first(out)...)
	slices.Sort(both)
	if !slices.Equal(both, all) {
		t.Errorf("the lists have %v, and Sonic Pi has %v", both, all)
	}
}

// namesTxt is what the language knows of the synths: the lines of its names.txt.
func namesTxt(t *testing.T) (lines []string) {
	t.Helper()
	b, err := os.ReadFile("../language/names.txt")
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(b)) {
		if !strings.HasPrefix(line, "#") {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}

// Every synth is as loud as beep, to a dB, with nothing said but its note:
// changing the synth does not change the mix.
func TestTheSynthsAreEvenlyLoud(t *testing.T) {
	own := map[string]map[string]float64{} // what the language gives of a synth's own, where the set gives none
	entries, _, _ := strings.Cut(namesTxt(t)[1], "~")
	for e := range strings.SplitSeq(entries, ",") {
		f := strings.Split(e, "|")
		own[f[0]] = map[string]float64{}
		for kv := range strings.SplitSeq(f[2], ";") {
			if k, v, ok := strings.Cut(kv, "="); ok {
				x, err := strconv.ParseFloat(v, 64)
				if err != nil {
					t.Fatal(err)
				}
				own[f[0]][k] = x
			}
		}
	}
	beep, err := voicetest.Loudness("beep", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range voices.Names() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			l, err := voicetest.Loudness(name, own[name])
			if err != nil {
				t.Fatal(err)
			}
			if d := l - beep; math.Abs(d) > 1 {
				t.Errorf("%.2f dB from beep", d)
			} else {
				t.Logf("%.2f dB from beep", d)
			}
		})
	}
}

// A note takes no memory as it plays: it is made on the thread that must not wait.
func TestAVoiceTakesNoMemoryAsItPlays(t *testing.T) {
	for _, name := range voices.Names() {
		v, err := voices.New(name, voicetest.Rate, 0, 0, voices.Params{Note: 60, Amp: 1, Release: 10}, 1)
		if err != nil {
			t.Fatal(err)
		}
		v.Next()
		if n := testing.AllocsPerRun(1000, func() { v.Next() }); n > 0 {
			t.Errorf("%s: %g times a frame", name, n)
		}
	}
}
