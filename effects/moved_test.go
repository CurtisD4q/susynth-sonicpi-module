package effects

import (
	"math"
	"testing"
)

// Tests of single effects that were among susynth's other tests, and came
// here with the effects.

// The filter effect cuts what is below its low cut and above its high cut,
// and leaves what is between.
func TestTheFilter(t *testing.T) {
	through := func(o map[string]float64, hz float64) float64 {
		f := NewFX("filter", 48000.0, o)
		in, out := make([]float32, 2*24000), make([]float32, 2*24000)
		for i := range 24000 {
			v := float32(0.5 * math.Sin(2*math.Pi*hz*float64(i)/48000.0))
			in[2*i], in[2*i+1] = v, v
		}
		f.Process(out, in)
		var a, b float64
		for i := 24000; i < 48000; i++ {
			a, b = a+float64(in[i])*float64(in[i]), b+float64(out[i])*float64(out[i])
		}
		return 10 * math.Log10(b/a)
	}
	for _, c := range []struct {
		o        map[string]float64
		hz, want float64
	}{
		{nil, 1000, 0},
		{map[string]float64{"high_cut": 1000}, 100, 0},
		{map[string]float64{"high_cut": 1000}, 1000, -3},
		{map[string]float64{"high_cut": 1000}, 4000, -48.6},
		{map[string]float64{"low_cut": 1000}, 8000, 0},
		{map[string]float64{"low_cut": 1000}, 250, -48.2},
		{map[string]float64{"high_cut": 1000, "res": 0.6}, 1000, 11.3},
	} {
		if g := through(c.o, c.hz); math.Abs(g-c.want) > 1 {
			t.Errorf("%v at %g Hz: %.1f dB, want %.1f", c.o, c.hz, g, c.want)
		}
	}
}

// The vowel effect's voice picks the voice's own formants: the bass's ah
// (first formant 600 Hz) and not, as it did, the soprano's oo (325 Hz).
func TestVowelEffectVoice(t *testing.T) {
	level := func(o map[string]float64, hz float64) float64 {
		f := NewFX("vowel", 48000, o)
		in := make([]float32, 2*48000)
		for i := 0; i < len(in); i += 2 { // a 100 Hz saw, both sides
			x := float32(2*math.Mod(float64(i/2)*100/48000, 1) - 1)
			in[i], in[i+1] = x, x
		}
		out := make([]float32, len(in))
		f.Process(out, in)
		var re, im float64
		for i := 24000; i < 48000; i++ {
			w := 2 * math.Pi * hz * float64(i) / 48000
			re += float64(out[2*i]) * math.Cos(w)
			im += float64(out[2*i]) * math.Sin(w)
		}
		return math.Hypot(re, im)
	}
	bass := map[string]float64{"voice": 4, "vowel_sound": 1}
	if a, b := level(bass, 600), level(bass, 300); a < b {
		t.Errorf("bass ah: 600 Hz %g should be over 300 Hz %g", a, b)
	}
}
