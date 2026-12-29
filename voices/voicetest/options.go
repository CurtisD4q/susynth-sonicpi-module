package voicetest

import (
	"math"
	"strings"
)

// optionWith is what a note starts with besides, where an option is only heard so.
var optionWith = map[string]map[string]float64{
	"tb303 pulse_width": {"wave": 1}, "zawa pulse_width": {"wave": 1}, "zawa invert_wave": {"wave": 0},
	"dark_ambience res": {"cutoff": 60}, "growl res": {"cutoff": 55}, "organ_tonewheel rs_freq": {"rs_freq_var": 0, "rs_amplitude_depth": 1},
	"organ_tonewheel fundamental": oneBar, "organ_tonewheel tierce": oneBar,
	"winwood_lead lfo_rate": {"lfo_width": 0.1}, "subpulse sub_detune": {"sub_amp": 1},
}

// oneBar is an organ with one drawbar out, besides the one that is changed.
var oneBar = map[string]float64{"bass": 1, "quint": 0, "oct": 0}

// OptionSettings are the options that Sonic Pi lets control change, each on each synth that has it: list is
// testdata/sonicpi-options.txt. Each goes to its new value at once.
func OptionSettings(list string) (out []SlideSetting) {
	for line := range strings.Lines(list) {
		f := strings.Fields(line)
		for _, option := range f[1:] {
			is := fromTo[option]
			if option == "note_resolution" {
				is = [2]float64{0, 5}
			}
			out = append(out, SlideSetting{Synth: f[0], Option: option, From: is[0], To: is[1], Slide: -1, With: optionWith[f[0]+" "+option]})
		}
	}
	return out
}

// Unchanged is the setting with nothing changed.
func (s SlideSetting) Unchanged() SlideSetting { s.To = s.From; return s }

// Changed is how far a sound is from the same without the change, in dB, from a twentieth of a second after the change to
// a second after it: where the two are the same but for that, by what is left as one is taken from the other, over what was there (chance
// false); and where chance is in the synth, by how loud they are, how bright,
// and, for a note, how much does not come round with the first one's period, on the side that is further.
func (s SlideSetting) Changed(x, same [][2]float32, chance bool) float64 {
	const from, to = int((SlideAt + 0.05) * Rate), int((SlideAt + 1) * Rate)
	n := int(math.Round(SlideSeconds * Rate))
	period := 1
	if s.Option == "note" {
		period = int(math.Round(Rate / (440 * math.Pow(2, (s.From-69)/12))))
	}
	var is, was [2][3]float64 // of each side: its power, that of what goes from frame to frame, and from period to period
	var left, all float64
	for i := range s.Times() {
		for f := i*n + from; f < min(i*n+to, len(x), len(same)); f++ {
			for c := range 2 {
				a, b := float64(x[f][c]), float64(same[f][c])
				left, all = left+(a-b)*(a-b), all+b*b
				da, db := a-float64(x[f-1][c]), b-float64(same[f-1][c])
				is[c][0], was[c][0] = is[c][0]+a*a, was[c][0]+b*b
				is[c][1], was[c][1] = is[c][1]+da*da, was[c][1]+db*db
				da, db = a-float64(x[f-period][c]), b-float64(same[f-period][c])
				is[c][2], was[c][2] = is[c][2]+da*da, was[c][2]+db*db
			}
		}
	}
	if !chance {
		return 10 * math.Log10(left/max(all, 1e-30)+1e-20) // -200 where they are the same
	}
	most := 0.0
	for c := range 2 {
		for k := range 3 {
			if was[c][k] > 1e-9 || is[c][k] > 1e-9 {
				most = max(most, math.Abs(10*math.Log10((is[c][k]+1e-12)/(was[c][k]+1e-12))))
			}
		}
	}
	return most
}

// IsChanged reports whether Changed is more than chance, or the last bits of a sum, comes to.
func IsChanged(by float64, chance bool) bool {
	if chance {
		return by > 1
	}
	return by > -50
}
