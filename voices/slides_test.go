package voices_test

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// Each option that can be changed as a note sounds goes to its new value as in Sonic Pi: over the same time, by the
// same shape, and by the same way of what is made of it. testdata/sonicpi-slides.tsv has how loud its compiled designs are
// then, a tenth of a second at a time (go run ./against slides, which compares the sounds themselves).
func TestAnOptionSlidesAsInSonicPi(t *testing.T) {
	b, err := os.ReadFile("testdata/sonicpi-slides.tsv")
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
	if len(want) != len(voicetest.SlideSettings) {
		t.Errorf("%d settings, and the levels of %d", len(voicetest.SlideSettings), len(want))
	}
	for _, p := range voicetest.SlideSettings {
		t.Run(p.String(), func(t *testing.T) {
			t.Parallel()
			x, err := p.Play()
			if err != nil {
				t.Fatal(err)
			}
			is, was := p.Levels(x), want[p.String()]
			if len(is) != len(was) {
				t.Fatalf("%d levels, and not %d", len(is), len(was))
			}
			for i, w := range was {
				if d := is[i] - w; math.Abs(d) > p.Most() && max(is[i], w) > sound.Quiet+15 {
					t.Errorf("%+.2f dB from Sonic Pi's at %.1f s, side %d", d, float64(i/2)/10, i%2)
				}
			}
		})
	}
}

// What a change says that is no number, or that the synth has not, changes nothing, and what is out of bounds
// does no harm.
func TestAChangeThatMakesNoSense(t *testing.T) {
	for _, name := range voices.Names() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v, err := voices.New(name, voicetest.Rate, 0, 24000, voices.Params{Note: 60, Amp: 1}, 1)
			if err != nil {
				t.Fatal(err)
			}
			var peak float64
			for i := range 24000 {
				switch i {
				case 3000:
					v.Change([]lang.Option{{Name: "note", Value: math.NaN()}, {Name: "nothing", Value: 3}, {Name: "amp", Value: math.Inf(1)}})
				case 6000:
					for _, k := range []string{"note", "cutoff", "res", "pan", "detune", "pulse_width", "mod_phase", "mod_range", "divisor", "depth", "phase", "range",
						"rq", "coef", "pluck_decay", "note_resolution", "freq_band", "width", "wave", "rs_freq", "ring", "lfo_rate"} {
						v.Change([]lang.Option{{Name: k, Value: -1e9}, {Name: k + "_slide", Value: 0.1}, {Name: k + "_slide_shape", Value: float64(i%9 + len(k)%9)}, {Name: k + "_slide_curve", Value: 1e6}})
					}
				case 12000:
					for _, l := range voicetest.SlideSettings {
						v.Change([]lang.Option{{Name: l.Option, Value: 1e9}, {Name: l.Option + "_slide", Value: -4}})
					}
					v.Change([]lang.Option{{Name: "amp", Value: 1}})
				}
				l, r := v.Next()
				for _, x := range []float64{float64(l), float64(r)} {
					if math.IsNaN(x) || math.IsInf(x, 0) {
						t.Fatalf("frame %d is %g", i, x)
					}
					peak = max(peak, math.Abs(x))
				}
			}
			if peak > 100 {
				t.Errorf("it is %g at its loudest", peak)
			}
		})
	}
}
