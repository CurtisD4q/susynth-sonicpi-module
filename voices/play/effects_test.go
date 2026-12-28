package play_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
)

func effect(t *testing.T, after int64, name string, options ...any) voicehelp.Effect {
	t.Helper()
	ev := note(name, options...)
	ev.Kind = lang.EventEffect
	e, err := play.New(nil).Open(rate).(voicehelp.Effects).Effect(ev, after)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// tone is a sound for an effect to work on: other on the left than on the right.
func tone(frames int) []float32 {
	x := make([]float32, 2*frames)
	for i := range frames {
		x[2*i], x[2*i+1] = float32(0.5*math.Sin(float64(i)/20)), float32(0.3*math.Sin(float64(i)/31))
	}
	return x
}

// steady is a sound that does not move.
func steady(frames int, level float32) []float32 { return slices.Repeat([]float32{level}, 2*frames) }

// through is a sound put through an effect, so many frames at a time.
func through(e voicehelp.Effect, x []float32, frames int) []float32 {
	out := slices.Clone(x)
	for i := 0; i < len(out); i += 2 * frames {
		e.Process(out[i:min(len(out), i+2*frames)])
	}
	return out
}

// Every effect has round it what Sonic Pi has: pre_amp: before it, pre_mix: as how much of
// that it hears, the rest going round it, mix: at equal power, and amp: after.
func TestAnEffectHasWhatIsRoundItInSonicPi(t *testing.T) {
	x := tone(rate / 2)
	for _, name := range effects.Source.Names() {
		opt := map[string]float64{"seed": 3, "pre_amp": 0.8, "pre_mix": 0.75, "mix": 0.4, "amp": 0.5}
		unit := effects.Source.New(name, rate, opt)
		dry, wet := slices.Clone(x), make([]float32, len(x))
		for i := range dry {
			dry[i] = dry[i] * 0.8
			dry[i] *= 0.75
		}
		for i := 0; i < len(x); i += 2 * voicehelp.Block {
			to := min(len(x), i+2*voicehelp.Block)
			unit.Process(wet[i:to], dry[i:to])
		}
		held := 0
		if l, ok := unit.(interface{ Latency() int }); ok {
			held = l.Latency()
		}
		got := through(effect(t, 0, name, "seed", 3.0, "pre_amp", 0.8, "pre_mix", 0.75, "mix", 0.4, "amp", 0.5), x, voicehelp.Block)
		sin, cos := math.Sincos(0.4 * math.Pi / 2)
		for i := range got {
			in := 0.0
			if i >= 2*held {
				in = 0.8 * float64(x[i-2*held])
			}
			want := 0.5 * (in*cos + (float64(wet[i])+in*0.25)*sin)
			if math.Abs(float64(got[i])-want) > 1e-5*max(1, math.Abs(want)) {
				t.Errorf("%s: frame %d is %v, want %v", name, i/2, got[i], want)
				break
			}
		}
	}
	// a reverb's own mix: is 0.4, and with mix: 0 there is only what came in
	if got := through(effect(t, 0, "reverb", "mix", 0.0), x, 100); !slices.Equal(got, x) {
		t.Error("with mix: 0 it is not what came in")
	}
	if a, b := through(effect(t, 0, "reverb"), x, 128), through(effect(t, 0, "reverb", "mix", 0.4), x, 128); !slices.Equal(a, b) {
		t.Error("a reverb's mix: is not 0.4")
	}
}

// A change with no slide is there after a control block or two of 64 frames, and does not jump; one
// with a slide takes that long.
func TestAnEffectIsChanged(t *testing.T) {
	x := steady(400, 1)
	e := effect(t, 0, "level")
	first := through(e, x, 128)
	e.Change([]lang.Option{{Name: "amp", Value: 0.5}})
	then := through(e, x, 100)
	if first[799] != 1 || math.Abs(float64(then[2*200])-0.5) > 1e-6 || then[799] != 0.5 {
		t.Errorf("it is %v, then %v half way, and %v", first[799], then[128], then[400])
	}
	for i := 2; i < len(then); i += 2 {
		if d := then[i-2] - then[i]; d < 0 || d > 0.01 {
			t.Fatalf("it jumps by %v at frame %d", d, i/2)
		}
	}
	e.Change([]lang.Option{{Name: "amp", Value: 1}, {Name: "amp_slide", Value: 0.1}})
	if slid := through(e, steady(4800, 1), 128); math.Abs(float64(slid[4800])-0.75) > 0.02 || slid[9599] < 0.97 {
		t.Errorf("half way through its slide it is %v, and %v at the end", slid[4800], slid[9599])
	}
	// an option of the effect's own
	e = effect(t, 0, "lpf", "cutoff", 130.0)
	loud := slices.Max(through(e, tone(4800), 128)[4800:])
	e.Change([]lang.Option{{Name: "cutoff", Value: 30}})
	if soft := slices.Max(through(e, tone(48000), 128)[48000:]); soft > loud/2 {
		t.Errorf("shut, it is %v, and %v open", soft, loud)
	}
}

// A part that begins later inside an effect that moves by itself hears it where it is.
func TestAnEffectThatMovesIsWhereItIs(t *testing.T) {
	x := tone(rate / 2)
	for _, name := range []string{"slicer", "panslicer", "wobble", "tremolo", "ixi_techno", "flanger"} {
		const after = 9 * rate / 4 / 64 * 64
		whole := effect(t, 0, name, "phase", 0.5)
		through(whole, make([]float32, 2*after), 128)
		want, got := through(whole, x, 128), through(effect(t, after, name, "phase", 0.5), x, 128)
		off, all := 0.0, 0.0
		for i := range got[4800:] { // a filter has to get there
			d, w := float64(got[4800+i]-want[4800+i]), float64(want[4800+i])
			off, all = off+d*d, all+w*w
		}
		if db := 10 * math.Log10(off/all+1e-30); db > -40 {
			t.Errorf("%s is off by %.0f dB", name, db)
		}
	}
}

func TestAnEffectThatIsNotThere(t *testing.T) {
	ev := note("nosuch")
	if _, err := play.New(nil).Open(rate).(voicehelp.Effects).Effect(ev, 0); err == nil || !strings.Contains(err.Error(), "no effect :nosuch") {
		t.Errorf("it says %v", err)
	}
}

// A note is changed as it sounds, from there on, and one that is killed stops.
func TestANoteIsChanged(t *testing.T) {
	v, err := play.New(nil).Open(rate).Start(note("beep", "sustain", 1.0))
	if err != nil {
		t.Fatal(err)
	}
	loudest := func(frames int) float32 {
		x := make([]float32, 2*frames)
		v.Make(x)
		return slices.Max(x[frames:])
	}
	c, ok := v.(voicehelp.Changer)
	if !ok {
		t.Fatal("it cannot be changed")
	}
	was := loudest(4800)
	c.Change([]lang.Option{{Name: "amp", Value: 0.25}})
	if now := loudest(4800); math.Abs(float64(now/was)-0.25) > 0.01 {
		t.Errorf("at amp: 0.25 it is %v of what it was", now/was)
	}
	c.Change([]lang.Option{{Name: "kill", Value: 1}})
	loudest(480) // it is let go in 5 ms
	if x := make([]float32, 960); v.Make(x) || slices.Max(x) != 0 {
		t.Error("killed, it goes on")
	}
}

// What a second of every effect costs, in blocks of 64 and of 128 frames.
func BenchmarkEffects(b *testing.B) {
	for _, frames := range []int{64, 128} {
		b.Run(fmt.Sprint(frames), func(b *testing.B) {
			x := tone(rate)
			for _, name := range effects.Source.Names() {
				ev := note(name)
				e, err := play.New(nil).Open(rate).(voicehelp.Effects).Effect(ev, 0)
				if err != nil {
					b.Fatal(err)
				}
				b.Run(name, func(b *testing.B) {
					for b.Loop() {
						through(e, x, frames)
					}
				})
			}
		})
	}
}
