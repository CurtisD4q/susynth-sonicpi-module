package effects

import (
	"maps"
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/CurtisD4q/susynth/kit/fpu"
)

// loudest is the most an effect gives, of quiet and then sound, over and over.
func loudest(f FX, seconds float64, sound func(i int) float64) (most float64) {
	const block = 240
	in, out := make([]float32, 2*block), make([]float32, 2*block)
	for b := range int(seconds * 48000 / block) {
		for i := range block {
			x := 0.0
			if b/50%2 == 1 { // a quarter of a second of each
				x = sound(b*block + i)
			}
			in[2*i], in[2*i+1] = float32(x), float32(x)
		}
		f.Process(out, in)
		for _, x := range out {
			if a := math.Abs(float64(x)); !(a <= most) {
				most = a
			}
		}
	}
	return most
}

// Whatever the options are, at their ends and past them, no effect ever gives what is no number, and none is stuck with it.
func TestNoEffectGivesWhatIsNoNumber(t *testing.T) {
	defer fpu.NoDenormals()()
	known := map[string][]string{"echo": {"phase", "max_phase", "decay"}, "ping_pong": {"phase", "max_phase", "feedback", "pan_start"}, "reverb": {"mix", "room", "damp"}}
	ends := []float64{0, -1, 1, 0.001, 0.01, 0.99, 2, 10, 130, 1e4, -1e4}
	for _, name := range FXUnits() {
		dice := rand.New(rand.NewSource(1))
		options := known[name]
		if f, ok := NewFX(name, 48000, nil).(*simpleFX); ok {
			options = slices.Sorted(maps.Keys(f.o))
		}
		for range 60 {
			o := map[string]float64{}
			for _, k := range options {
				if dice.Intn(2) == 0 {
					o[k] = ends[dice.Intn(len(ends))]
				}
			}
			most := loudest(NewFX(name, 48000, o), 0.5, func(i int) float64 { return 0.5*math.Sin(float64(i)/9) + 0.3*(dice.Float64()-0.5) })
			if !(most <= tooLoud) {
				t.Errorf("%s %v gives %g", name, o, most)
			}
		}
		if f, ok := NewFX(name, 48000, nil).(*simpleFX); ok { // nor what comes in broken
			bad := make([]float32, 512)
			for i := range bad {
				bad[i] = float32(math.NaN())
			}
			f.Process(make([]float32, 512), bad)
			if most := loudest(f, 0.6, func(i int) float64 { return 0.5 * math.Sin(float64(i)/9) }); !(most <= tooLoud) || most == 0 {
				t.Errorf("%s gives %g after what was no number", name, most)
			}
		}
	}
}

// A cutoff that goes up and down a hundred times a second does not make the sound grow without end.
func TestAQuickWobbleDoesNotRunAway(t *testing.T) {
	sound := func(i int) float64 { return 0.5 * math.Sin(float64(i)/9) }
	f := NewFX("wobble", 48000, map[string]float64{"phase": 0.01, "res": 0.99, "cutoff_min": 0, "cutoff_max": 130})
	if most := loudest(f, 4, sound); !(most <= 101) { // 0.5, twice, over an rq of 0.01
		t.Errorf("it comes to %g", most)
	}
}

// A sound that begins after quiet does not burst out of the compressor, however slow its clamp is: it is never at more
// than twice what it was, or twice the threshold.
func TestTheCompressorNeverBursts(t *testing.T) {
	for _, o := range []map[string]float64{
		{"clamp_time": 0.5, "slope_below": 0},
		{"clamp_time": 0.5, "slope_below": 0.5},
		{"clamp_time": 2, "slope_below": 0, "relax_time": 0},
		{"threshold": 1, "slope_above": 1, "slope_below": 0, "clamp_time": 0.5, "relax_time": 0},
	} {
		for _, amp := range []float64{1, 0.3} {
			most := loudest(NewFX("compressor", 48000, o), 4, func(i int) float64 { return amp * math.Sin(float64(i)/70) })
			if limit := 2.001 * max(amp, 0.2, o["threshold"]); most > limit {
				t.Errorf("%v: a sound of %g comes to %g", o, amp, most)
			}
		}
	}
}

// Grains that are laid over one another a thousand times are held: they are only louder, and slow to work out.
func TestTheAutotunersGrainsAreHeld(t *testing.T) {
	f := NewFX("autotuner", 48000, map[string]float64{"grains_period": 1000, "transpose": 48})
	most := loudest(f, 4, func(i int) float64 { return 0.5 * math.Sin(float64(i)/20) })
	if n := len(f.(*simpleFX).st.(*autotune).grains); most > 40 || n > 80 {
		t.Errorf("%d grains at once, at %g", n, most)
	}
}
