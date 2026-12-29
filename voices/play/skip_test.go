package play_test

import (
	"math"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
)

// loud is how loud each side is over some frames.
func loud(x []float32) (l, r float64) {
	for i := 0; i+1 < len(x); i += 2 {
		l += float64(x[i]) * float64(x[i])
		r += float64(x[i+1]) * float64(x[i+1])
	}
	n := float64(len(x) / 2)
	return math.Sqrt(l / n), math.Sqrt(r / n)
}

// A note, or an effect, that is taken on is as loud from there on, on each side, as one that was made all the way, and is over
// with it.
func TestWhatIsTakenOnIsWhereItWouldBe(t *testing.T) {
	const gap = 48000 // a second
	near := func(a, b float64) bool { return math.Abs(a-b) < 0.01+0.06*max(a, b) }
	compare := func(name string, a, b func(frames int) []float32) {
		t.Helper()
		for tenth := range 20 {
			al, ar := loud(a(4800))
			bl, br := loud(b(4800))
			if !near(al, bl) || !near(ar, br) {
				t.Errorf("%s: at tenth %d after it is %.3f and %.3f loud, and should be %.3f and %.3f", name, tenth, bl, br, al, ar)
				return
			}
		}
	}
	for _, synth := range []string{"beep", "saw", "mod_saw", "square", "tri"} {
		v := play.New(nil).Open(rate)
		begin := func() voicehelp.Voice {
			x, err := v.Start(note(synth, "attack", 0.8, "sustain", 0.6, "release", 1.0, "pan", -1.0, "amp", 0.5))
			if err != nil {
				t.Fatal(err)
			}
			x.Make(make([]float32, 2*4800))
			x.(voicehelp.Changer).Change([]lang.Option{{Name: "pan", Value: 1}, {Name: "pan_slide", Value: 1.5}})
			return x
		}
		all, on := begin(), begin()
		all.Make(make([]float32, 2*gap))
		if !on.(voicehelp.Skipper).Skip(gap) {
			t.Fatalf("%s is over", synth)
		}
		next := func(x voicehelp.Voice) func(int) []float32 {
			return func(frames int) []float32 { out := make([]float32, 2*frames); x.Make(out); return out }
		}
		compare(synth, next(all), next(on))
		// and one that is begun part-way, of which nothing was made
		fresh := func() voicehelp.Voice {
			x, err := v.Start(note(synth, "attack", 0.8, "sustain", 1.6, "release", 1.0, "pan", -0.5, "amp", 0.5))
			if err != nil {
				t.Fatal(err)
			}
			return x
		}
		all, on = fresh(), fresh()
		all.Make(make([]float32, 2*gap))
		if !on.(voicehelp.Skipper).Skip(gap) {
			t.Fatalf("%s is over as it is begun part-way", synth)
		}
		// its filter and what smooths its level begin with it: that takes it a tenth of a second at most, and no click
		l, _ := loud(next(all)(4800))
		if m, _ := loud(next(on)(4800)); m > 1.05*l || m < 0.6*l {
			t.Errorf("%s begun part-way is %.3f loud at first, and should be near %.3f", synth, m, l)
		}
		compare(synth+" begun part-way", next(all), next(on))
		if on := begin(); on.(voicehelp.Skipper).Skip(3 * gap) {
			t.Errorf("%s sounds yet when it is over", synth)
		}
	}
	for _, name := range []string{"slicer", "level", "tremolo"} {
		begin := func() voicehelp.Effect {
			e := effect(t, 0, name, "phase", 0.7, "amp", 1.0)
			e.Process(steady(4800, 0.5))
			e.Change([]lang.Option{{Name: "amp", Value: 0.2}, {Name: "amp_slide", Value: 2}})
			return e
		}
		all, on := begin(), begin()
		through(all, steady(gap, 0), 128)
		on.(interface{ Skip(int) }).Skip(gap)
		next := func(e voicehelp.Effect) func(int) []float32 {
			return func(frames int) []float32 { return through(e, steady(frames, 0.5), 128) }
		}
		compare(name, next(all), next(on))
	}
}
