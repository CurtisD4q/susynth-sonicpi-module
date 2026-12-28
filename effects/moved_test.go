package effects

import (
	"math"
	"slices"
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

// The vowel effect moves on a vowel for each voice, as Sonic Pi's design does: voice: 1 with
// the first vowel is voice: 0 with the second.
func TestVowelEffectVoice(t *testing.T) {
	in := noiseOf(48000, 0.1)
	for voice := range 5 {
		a := throughFX("vowel", map[string]float64{"voice": float64(voice), "vowel_sound": 1}, in, 0)
		b := throughFX("vowel", map[string]float64{"voice": 0, "vowel_sound": float64(1 + voice)}, in, 0)
		if !slices.Equal(a, b) {
			t.Errorf("voice: %d is not the first voice's vowel %d", voice, voice+1)
		}
	}
}
