package voices_test

import (
	"math"
	"slices"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// held is a note held for a second and a half, without its first tenth.
func held(t *testing.T, name string, note float64, opt map[string]float64) []float64 {
	t.Helper()
	const n = voicetest.Rate * 3 / 2
	v, err := voices.New(name, voicetest.Rate, 0, n, voices.Params{Note: note, Amp: 1, Release: 0.1, EnvShape: 1, Opt: opt}, 1)
	if err != nil {
		t.Fatal(err)
	}
	var out []float64
	for i := range n {
		l, _ := v.Next()
		if i >= voicetest.Rate/10 {
			out = append(out, float64(l))
		}
	}
	return out
}

func peak(x []float64) (p float64) {
	for _, v := range x {
		p = max(p, math.Abs(v))
	}
	return p
}

// A plain synth goes through a normaliser after its filter, as in Sonic Pi's
// design: with the cutoff low it is as loud as with it high. fm has none.
func TestAPlainSynthKeepsItsLevel(t *testing.T) {
	for _, name := range []string{"saw", "square", "pulse", "dpulse", "tri", "dtri", "dsaw", "mod_saw", "mod_pulse", "mod_tri", "mod_sine"} {
		high := peak(held(t, name, 52, map[string]float64{"cutoff": 130}))
		for _, cutoff := range []float64{50, 70, 100} {
			if db := 20 * math.Log10(peak(held(t, name, 52, map[string]float64{"cutoff": cutoff}))/high); math.Abs(db) > 1.5 {
				t.Errorf("%s with cutoff: %g is %.1f dB from what it is with 130", name, cutoff, db)
			}
		}
	}
	swing := func(cutoff float64) float64 { // it leans to one side, in Sonic Pi too
		x := held(t, "fm", 52, map[string]float64{"cutoff": cutoff})
		return slices.Max(x) - slices.Min(x)
	}
	low, high := swing(40), swing(130)
	if low > 0.6*high { // Sonic Pi's design: 0.578 and 1.131
		t.Errorf("fm is as loud with cutoff: 40 (%g) as with 130 (%g)", low, high)
	}
}

// Where a set names no cutoff:, there is one at 100 all the same.
func TestAPlainSynthsCutoffIs100(t *testing.T) {
	for _, name := range []string{"saw", "square", "pulse", "dpulse", "tri", "dtri", "fm", "mod_saw", "mod_pulse", "mod_tri", "mod_sine", "mod_fm"} {
		a, b := held(t, name, 60, nil), held(t, name, 60, map[string]float64{"cutoff": 100})
		for i := range a {
			if a[i] != b[i] {
				t.Errorf("%s: not as with cutoff: 100", name)
				break
			}
		}
	}
}

// The note of a mod_ synth starts from the top of its range, whatever moves it,
// and is back at the note at the bottom.
func TestWhereTheSweepIs(t *testing.T) {
	hz := func(x []float64) float64 { // by where it crosses zero
		n, first, last := 0, 0.0, 0.0
		for i := 1; i < len(x); i++ {
			if x[i-1] < 0 && x[i] >= 0 {
				at := float64(i-1) - x[i-1]/(x[i]-x[i-1])
				if n == 0 {
					first = at
				}
				n, last = n+1, at
			}
		}
		return float64(n-1) / (last - first) * voicetest.Rate
	}
	for wave := range 4 {
		// a sweep of 40 seconds, of which the tenth to the half second is as good as its start
		opt := map[string]float64{"mod_phase": 40, "mod_range": 12, "mod_wave": float64(wave), "cutoff": 130}
		if f := hz(held(t, "mod_sine", 69, opt)[:19200]); math.Abs(f-880) > 25 {
			t.Errorf("mod_wave: %d starts at %.0f Hz, and not at 880", wave, f)
		}
		opt["mod_invert_wave"] = 1
		if f := hz(held(t, "mod_sine", 69, opt)[:19200]); math.Abs(f-440) > 13 {
			t.Errorf("mod_wave: %d upside down starts at %.0f Hz, and not at 440", wave, f)
		}
	}
}

// beep starts where phase_offset: says, and has no filter.
func TestBeep(t *testing.T) {
	if x := held(t, "beep", 60, map[string]float64{"cutoff": 40}); peak(x) < 0.9*peak(held(t, "beep", 60, nil)) {
		t.Error("a cutoff: takes something from it")
	}
	first := func(offset float64) float64 { // once the envelope is up, how far the wave has come, in cycles
		x := held(t, "beep", 60, map[string]float64{"phase_offset": offset})
		top := peak(x)
		return math.Asin(max(-1, min(1, x[0]/top))) / (2 * math.Pi)
	}
	if a, b := first(0), first(1); math.Abs(a-b) > 0.001 {
		t.Errorf("a whole cycle on it is %g, and not %g", b, a)
	}
	if a, b := first(0), first(0.5); math.Abs(a+b) > 0.001 {
		t.Errorf("half a cycle on it is %g, and not %g", b, -a)
	}
}
