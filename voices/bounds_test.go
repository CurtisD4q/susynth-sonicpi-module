package voices_test

import (
	"math"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// No synth runs away, whatever the sample rate and however high or low the note: above half the sample rate a
// wave is silent, a string's delay is never less than two samples, and a room fits.
func TestNoSynthRunsAway(t *testing.T) {
	try := func(name string, rate int, seconds, note float64, opt map[string]float64) {
		v, err := voices.New(name, rate, 0, rate/10, voices.Params{Note: note, Amp: 1, Release: 0.1, EnvShape: 1, Opt: opt}, 1)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; float64(i) < seconds*float64(rate) && !v.Done(); i++ {
			if l, r := v.Next(); !(math.Abs(float64(l)) < 10 && math.Abs(float64(r)) < 10) {
				t.Errorf("%s at %d, note %g, %v: %g and %g", name, rate, note, opt, l, r)
				return
			}
		}
	}
	for _, rate := range []int{8000, 44100, 48000, 96000, 192000} {
		for _, name := range voices.Names() {
			for _, note := range []float64{0, 60, 139} {
				try(name, rate, 0.2, note, nil)
			}
		}
		for _, note := range []float64{36, 48, 60, 72} {
			try("bass_highend", rate, 0.2, note, map[string]float64{"cutoff": 30})
		}
	}
	for _, rate := range []int{176400, 192000} {
		for _, room := range []float64{200, 299, 1000} {
			try("dark_ambience", rate, 0.2, 60, map[string]float64{"room": room})
		}
	}
}
