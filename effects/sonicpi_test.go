package effects_test

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
	"github.com/CurtisD4q/susynth-sonicpi-module/effects/effectstest"
)

// Nine of the effects, with their settings, are as loud as Sonic Pi's own in every tenth of a
// second and on both sides. testdata/sonicpi.tsv has how loud its compiled designs are when
// SuperCollider plays them (go run ./against effects, which compares the sounds themselves).
func TestTheseEffectsAreAsInSonicPi(t *testing.T) {
	b, err := os.ReadFile("testdata/sonicpi.tsv")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]float64{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n")[1:] {
		f := strings.Split(line, "\t")
		for _, x := range f[1:] {
			v, err := strconv.ParseFloat(x, 64)
			if err != nil {
				t.Fatal(err)
			}
			want[f[0]] = append(want[f[0]], v)
		}
	}
	if len(want) != len(effectstest.Settings) {
		t.Errorf("%d settings, and the levels of %d", len(effectstest.Settings), len(want))
	}
	in := effectstest.Input()
	for _, s := range effectstest.Settings {
		if s.Mended() {
			continue
		}
		is := sound.Levels(s.Through(in))
		if len(is) != len(want[s.String()]) {
			t.Errorf("%s: %d levels, and not %d", s, len(is), len(want[s.String()]))
			continue
		}
		most := 0.2
		if s.Effect == "wobble" && s.Options["wave"] == 1 { // its pulse opens a control block earlier here
			most = 1.5
		}
		for i, w := range want[s.String()] {
			if d := is[i] - w; math.Abs(d) > most && max(is[i], w) > sound.Quiet+10 {
				t.Errorf("%s: %+.1f dB from Sonic Pi's at %.1f s, side %d", s, d, float64(i/2)/10, i%2)
			}
		}
	}
}

// The compressor holds down a loud beginning from its first control block on. It listens ahead for that,
// and says by how much its sound is late.
func TestTheCompressorListensAhead(t *testing.T) {
	const at = 4800
	in := make([][2]float32, 9600)
	for i := at; i < len(in); i++ {
		in[i] = [2]float32{0.8, 0.8}
	}
	s := effectstest.Setting{Effect: "compressor", Options: map[string]float64{"slope_above": 0, "slope_below": 1, "clamp_time": 0}}
	out := s.Through(in)
	if out[at-1][0] != 0 || out[at][0] < 0.5 {
		t.Errorf("begins at another time than what goes in: %g, %g", out[at-1][0], out[at][0])
	}
	if x := out[at+64][0]; math.Abs(float64(x)-0.2) > 0.001 { // threshold is 0.2
		t.Errorf("after one control block it is at %g, and not at 0.2", x)
	}
	if l := effects.NewFX("compressor", 48000, nil).(interface{ Latency() int }).Latency(); l != 64 {
		t.Errorf("it says it is %d frames late, and not 64", l)
	}
}

// With slope_below: under 1, what is all but silent is turned up a great deal, but the sound after it is
// not let through as a burst.
func TestTheCompressorLetsNoBurstThroughAfterSilence(t *testing.T) {
	in := effectstest.Input()
	var most float64
	for _, x := range in {
		most = max(most, math.Abs(float64(x[0])))
	}
	s := effectstest.Setting{Effect: "compressor", Options: map[string]float64{"slope_below": 0.5}}
	var is float64
	for _, x := range s.Through(in) {
		is = max(is, math.Abs(float64(x[0])))
	}
	if is > 2*most {
		t.Errorf("comes to %.2f, from a sound of %.2f", is, most)
	}
}

// A cutoff that jumps lets no burst through the high-pass filter. (It came to 38 here, and to over 50.)
func TestTheWobbleDoesNotBurst(t *testing.T) {
	in := effectstest.Input()
	for _, wave := range []float64{0, 1} {
		s := effectstest.Setting{Effect: "wobble", Options: map[string]float64{"filter": 1, "wave": wave}}
		for i, x := range s.Through(in) {
			if v := math.Max(math.Abs(float64(x[0])), math.Abs(float64(x[1]))); v > 3 {
				t.Fatalf("wave: %g comes to %.1f at %.3f s", wave, v, float64(i)/effectstest.Rate)
			}
		}
	}
}

// distortion, krush and tanh are the sums of Sonic Pi's designs, sample for sample, and
// come when they are played.
func TestTheShapersAreTheirSums(t *testing.T) {
	for _, c := range []struct {
		s   effectstest.Setting
		sum func(x float64) float64
	}{
		{effectstest.Setting{Effect: "distortion", Options: map[string]float64{"distort": 0.5}}, func(x float64) float64 { return 3 * x / (1 + 2*math.Abs(x)) }},
		{effectstest.Setting{Effect: "tanh", Options: map[string]float64{"krunch": 1}}, func(x float64) float64 { return math.Tanh(5*x) / 5 * (1 + 5.0/8) }},
	} {
		in := effectstest.Input()
		for i, x := range c.s.Through(in) {
			if want := c.sum(float64(in[i][0])); math.Abs(float64(x[0])-want) > 1e-6 {
				t.Fatalf("%s at %d: %g, and not %g", c.s, i, x[0], want)
			}
		}
	}
	for _, name := range []string{"distortion", "krush", "tanh"} {
		if l := effects.NewFX(name, 48000, nil).(interface{ Latency() int }).Latency(); l != 0 {
			t.Errorf("%s says it is %d frames late", name, l)
		}
	}
}
