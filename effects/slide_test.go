package effects

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
)

// noisy is a second and a half of sound.
func noisy() []float32 {
	x := make([]float32, 2*72000)
	var seed uint32 = 7
	for i := range x {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		x[i] = float32(0.3*math.Sin(float64(i/2)*0.02) + 0.1*(float64(seed)/math.MaxUint32*2-1))
	}
	return x
}

func played(f FX, in []float32, by int, at map[int]func()) []float32 {
	out := make([]float32, len(in))
	for i := 0; i < len(in); {
		j := min(i+2*by, len(in))
		for k := range at {
			if k > i && k < j {
				j = k
			}
		}
		if do := at[i]; do != nil {
			do()
		}
		f.Process(out[i:j], in[i:j])
		i = j
	}
	return out
}

// Every option that slides is, once it has come, what it was asked to be, and on the way it is not there yet.
// It is the same sound however many frames at a time are asked for.
func TestEachOptionOfAnEffectSlides(t *testing.T) {
	in := noisy()
	for name := range fxMakers {
		for _, k := range strings.Fields(slid[name]) {
			t.Run(name+" "+k, func(t *testing.T) {
				var sounds [2][]float32
				for i, by := range []int{480, 37} {
					f := NewFX(name, 48000, map[string]float64{"phase": 0.2})
					is := func() float64 {
						switch f := f.(type) {
						case *simpleFX:
							return f.o[k]
						case *reverbFX:
							return map[string]float64{"mix": f.z.mix, "room": f.z.room, "damp": f.z.damp}[k]
						case *echoFX:
							return map[string]float64{"phase": f.phase, "decay": f.decay}[k]
						case *pingPongFX:
							return map[string]float64{"phase": f.phase, "feedback": f.fb}[k]
						}
						return math.NaN()
					}
					from := is()
					to := from*0.6 + 0.1
					var half float64
					sounds[i] = played(f, in, by, map[int]func(){
						2 * 9600: func() {
							f.(Slider).Change([]lang.Option{{Name: k, Value: to}, {Name: k + "_slide", Value: 0.5}})
						},
						2 * 21600: func() { half = is() },
					})
					if low, high := min(from, to), max(from, to); !(half > low && half < high) {
						t.Errorf("from %g to %g, half way it is %g", from, to, half)
					}
					if math.Abs(is()-to) > 1e-6 {
						t.Errorf("it comes to %g, and not to %g", is(), to)
					}
				}
				if !slices.Equal(sounds[0], sounds[1]) {
					t.Error("it is another sound with another number of frames at a time")
				}
			})
		}
	}
}

// A slide that an effect begins with is that of the changes after it, a comment's Set is at once as it was, and what makes no
// sense is passed over.
func TestHowAnEffectIsChanged(t *testing.T) {
	in := noisy()[:2*9600]
	f := NewFX("lpf", 48000, map[string]float64{"cutoff": 60, "cutoff_slide": 1}).(*simpleFX)
	out := make([]float32, len(in))
	f.Change([]lang.Option{{Name: "cutoff", Value: 100}, {Name: "nothing", Value: 1}, {Name: "cutoff_slide_shape", Value: math.NaN()}})
	f.Process(out, in)
	if x := f.o["cutoff"]; x < 66 || x > 70 {
		t.Errorf("after a fifth of the slide it is %g", x)
	}
	f = NewFX("lpf", 48000, map[string]float64{"cutoff": 60}).(*simpleFX)
	f.Change([]lang.Option{{Name: "cutoff", Value: math.Inf(1)}})
	f.Process(out, in)
	if f.o["cutoff"] != 60 {
		t.Errorf("it is %g", f.o["cutoff"])
	}
	f.Set(map[string]float64{"cutoff": 80})
	f.Change([]lang.Option{{Name: "cutoff", Value: 90}, {Name: "cutoff_slide", Value: 0.4}})
	f.Process(out, in)
	if x := f.o["cutoff"]; x < 84 || x > 86 {
		t.Errorf("half way from 80 to 90 it is %g", x)
	}
	if !testing.Short() {
		n := testing.AllocsPerRun(20, func() { f.Process(out[:960], in[:960]) })
		if n > 4 {
			t.Errorf("a block while it slides makes %g things", n)
		}
	}
}
