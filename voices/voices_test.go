package voices_test

import (
	"flag"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

var record = flag.Bool("record-sound", false, "write testdata/sound.txt anew: only where following Sonic Pi changes a sound")

// Every synth sounds as it did, for 40 notes with their options and control changes, to the bit.
// testdata/sound.txt has the sum of each. How far they are from Sonic Pi's own is another matter:
// TestEverySynthIsAsLoudAsSonicPis, and go run ./against synths.
func TestTheSoundOfEverySynthIsAsItWas(t *testing.T) {
	if *record {
		var out strings.Builder
		for _, name := range voices.Names() {
			sum, _, err := voicetest.Sum(name, voicetest.Note.Start)
			if err != nil {
				t.Fatal(err)
			}
			out.WriteString(name + " " + sum + "\n")
		}
		if err := os.WriteFile("testdata/sound.txt", []byte(out.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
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
	for _, name := range []string{"rhodey", "sc808_snare", "saww", ""} {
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

// Every synth is as loud as Sonic Pi's own, to a dB, with nothing said but its note. testdata/sonicpi.tsv
// has how loud its compiled designs are when SuperCollider plays them (go run ./against synths).
func TestEverySynthIsAsLoudAsSonicPis(t *testing.T) {
	b, err := os.ReadFile("testdata/sonicpi.tsv")
	if err != nil {
		t.Fatal(err)
	}
	type sort struct{ synth, kind string }
	want := map[sort]float64{}
	for i, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(line, "\t")
		if i == 0 {
			continue
		}
		x, err := strconv.ParseFloat(f[3], 64)
		if err != nil {
			t.Fatal(err)
		}
		want[sort{f[0], f[1]}] += x / float64(len(voicetest.LoudNotes))
	}
	for _, name := range voices.Names() {
		for _, kind := range voicetest.Kinds {
			if !kind.For(name) {
				continue
			}
			t.Run(name+" "+kind.Name, func(t *testing.T) {
				if kind.Mended(name) {
					t.Skip("Sonic Pi's bursts")
				}
				t.Parallel()
				if _, ok := want[sort{name, kind.Name}]; !ok {
					t.Fatal("testdata/sonicpi.tsv has no level of it")
				}
				var is float64
				for _, note := range voicetest.LoudNotes {
					x, err := kind.Play(name, note)
					if err != nil {
						t.Fatal(err)
					}
					l, _ := voicetest.Levels(x, kind.Times(name))
					is += l / float64(len(voicetest.LoudNotes))
				}
				if d := is - want[sort{name, kind.Name}]; math.Abs(d) > kind.Most(name) {
					t.Errorf("%.2f dB louder than Sonic Pi's", d)
				} else {
					t.Logf("%.2f dB louder than Sonic Pi's", d)
				}
			})
		}
	}
}

// What a synth has of its own for the envelope is what the language gives it.
func TestAPlainNoteHasTheLanguagesOptions(t *testing.T) {
	entries, _, _ := strings.Cut(namesTxt(t)[1], "~")
	for e := range strings.SplitSeq(entries, ",") {
		f := strings.Split(e, "|")
		if !voices.Has(f[0]) {
			continue
		}
		own := map[string]float64{}
		for kv := range strings.SplitSeq(f[2], ";") {
			if k, v, ok := strings.Cut(kv, "="); ok {
				x, err := strconv.ParseFloat(v, 64)
				if err != nil {
					t.Fatal(err)
				}
				own[k] = x
			}
		}
		if !maps.Equal(own, voicetest.Own[f[0]]) {
			t.Errorf("%s has %v, and the language gives it %v", f[0], voicetest.Own[f[0]], own)
		}
	}
}

// A voice that is loud is not cut or held down here: what is over 1 goes on as it is, to
// the limiter after the run's level, as in Sonic Pi.
func TestALoudVoiceIsNotCut(t *testing.T) {
	const amp = 8
	for _, name := range []string{"beep", "saw", "zawa"} {
		play := func(amp float64) []float64 {
			v, err := voices.New(name, voicetest.Rate, 0, 0, voices.Params{Note: 60, Amp: amp, Release: 1, EnvShape: 1}, 1)
			if err != nil {
				t.Fatal(err)
			}
			var x []float64
			for !v.Done() {
				l, _ := v.Next()
				x = append(x, float64(l))
			}
			return x
		}
		one, loud := play(1), play(amp)
		if peak(loud) < 4 {
			t.Errorf("%s with amp: %d comes to %g at most", name, amp, peak(loud))
		}
		for i := range one {
			if math.Abs(loud[i]-amp*one[i]) > 1e-5 {
				t.Fatalf("%s with amp: %d is not %d times what it is with 1: %g and %g", name, amp, amp, loud[i], one[i])
			}
		}
	}
}

// rodeo has its compressor off, and its chorus with it, unless a set turns it on: Sonic Pi
// sends a synth what the set names and no more, and its compiled design has it off.
func TestRodeoIsPlain(t *testing.T) {
	plain, off, on := held(t, "rodeo", 60, nil), held(t, "rodeo", 60, map[string]float64{"use_compressor": 0}), held(t, "rodeo", 60, map[string]float64{"use_compressor": 1})
	if !slices.Equal(plain, off) {
		t.Error("plain is not as with use_compressor: 0")
	}
	if peak(on) < 1.5*peak(plain) {
		t.Errorf("with use_compressor: 1 it comes to %g, and without to %g", peak(on), peak(plain))
	}
}

// A wave of SuperCollider's Saw or Pulse sinks where it is held: the flat of a low square falls to
// what a leak of 0.999 a sample leaves of it.
func TestAHeldLevelSinks(t *testing.T) {
	low := held(t, "square", 24, map[string]float64{"cutoff": 130}) // a half is 734 frames
	from := 0
	for i := voicetest.Rate / 2; i < len(low); i++ { // where a half begins
		if low[i-1] < 0 && low[i] >= 0 {
			from = i
			break
		}
	}
	a, b := low[from+100], low[from+600]
	if want := math.Pow(0.999, 500); math.Abs(b/a-want) > 0.03 {
		t.Errorf("after 500 frames there is %.3f of it, and not %.3f", b/a, want)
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
