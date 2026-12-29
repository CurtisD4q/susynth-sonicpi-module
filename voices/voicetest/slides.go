package voicetest

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// A SlideSetting is a note of a synth, one of whose options is changed as it sounds.
type SlideSetting struct {
	Synth, Option string
	From, To      float64
	Slide         float64 // in seconds; under 0: none is said
	Shape         int
	Curve         float64
	Then          map[string]float64 // what is changed besides, at SlideAt + 0.1 seconds
	With          map[string]float64 // what else the note starts with, for the option to be heard
}

// SlideAt is when it is changed, as a control block begins, and SlideSeconds how long the whole is.
const (
	SlideAt      = 0.4
	SlideSeconds = 1.5
)

func (s SlideSetting) String() string {
	out := fmt.Sprintf("%s %s:%g to %g", s.Synth, s.Option, s.From, s.To)
	if s.Slide >= 0 {
		out += fmt.Sprintf(" in %g shape %d", s.Slide, s.Shape)
	}
	if s.Shape == 5 {
		out += fmt.Sprintf(" curve %g", s.Curve)
	}
	for _, k := range slices.Sorted(maps.Keys(s.Then)) {
		out += fmt.Sprintf(" then %s:%g", k, s.Then[k])
	}
	for _, k := range slices.Sorted(maps.Keys(s.With)) {
		out += fmt.Sprintf(" with %s:%g", k, s.With[k])
	}
	return out
}

// First are the options that the note starts with, and Change those that it is changed by.
func (s SlideSetting) First() map[string]float64 {
	o := map[string]float64{"note": 52, "amp": 1, "pan": 0, "attack": 0.01, "decay": 0, "decay_level": 1, "sustain": 1.2, "release": 0.2, "env_curve": 1}
	o[s.Option] = s.From
	switch {
	case s.Option == "mod_pulse_width" || strings.HasPrefix(s.Option, "mod_"):
		o["mod_phase"] = 0.1
	case s.Synth == "bass_highend" && s.Option == "cutoff": // from lower down Sonic Pi's lets a burst through, and this one does not
		o["cutoff"] = 80
	case s.Option == "cutoff_min":
		o["cutoff"] = 60
	}
	if s.Option == "mod_phase" {
		o["mod_phase"] = s.From
	}
	maps.Copy(o, s.With)
	return o
}

func (s SlideSetting) Change() map[string]float64 {
	o := map[string]float64{s.Option: s.To}
	if s.Slide >= 0 {
		o[s.Option+"_slide"], o[s.Option+"_slide_shape"], o[s.Option+"_slide_curve"] = s.Slide, float64(s.Shape), s.Curve
	}
	return o
}

// Times is how many notes are played, one after another, SlideSeconds apart: many where there is chance in the synth.
func (s SlideSetting) Times() int {
	switch s.Synth {
	case "dark_ambience", "hollow", "pluck", "growl", "prophet", "organ_tonewheel", "noise", "pnoise", "bnoise", "gnoise", "cnoise", "chipnoise":
		return 30
	}
	return 1
}

// Most is how many dB a tenth of a second may be from Sonic Pi's.
func (s SlideSetting) Most() float64 {
	switch {
	case s.Synth == "tb303" && s.Option == "wave": // the wave begins as it is asked for, and not beside the one before
		return 1.5
	case s.Times() == 1:
		return 0.2
	}
	return 3
}

// Levels are those of each tenth of a second, left and right, in dB: the mean of its notes.
func (s SlideSetting) Levels(x [][2]float32) []float64 {
	n := int(math.Round(SlideSeconds * Rate))
	var sum []float64
	for i := range s.Times() {
		for j, l := range sound.Levels(x[i*n : min(len(x), (i+1)*n)]) {
			if j == len(sum) {
				sum = append(sum, 0)
			}
			sum[j] += math.Pow(10, l/10) / float64(s.Times())
		}
	}
	for j := range sum {
		sum[j] = max(sound.Quiet, 10*math.Log10(sum[j]))
	}
	return sum
}

// Play plays it on this module's synths.
func (s SlideSetting) Play() (out [][2]float32, err error) {
	for i := range s.Times() {
		x, err := s.play(uint32(i + 1))
		if err != nil {
			return nil, err
		}
		out = append(out, x...)
	}
	return out, nil
}

func (s SlideSetting) play(seed uint32) ([][2]float32, error) {
	own := s.First()
	p := voices.Params{Note: own["note"], Amp: own["amp"], Pan: own["pan"], Attack: own["attack"], Decay: own["decay"], Release: own["release"], Opt: own}
	p.EnvShape, p.EnvCurve = voices.Shape(s.Synth, own["env_curve"], true)
	v, err := voices.New(s.Synth, Rate, 0, int((own["attack"]+own["decay"]+own["sustain"])*Rate), p, seed)
	if err != nil {
		return nil, err
	}
	x := make([][2]float32, SlideSeconds*Rate)
	seconds := func(at float64) int { return int(math.Round(at * Rate)) }
	for i := range x {
		if v.Done() {
			break
		}
		switch i {
		case seconds(SlideAt):
			v.Change(optionsOf(s.Change()))
		case seconds(SlideAt + 0.1):
			v.Change(optionsOf(s.Then))
		}
		x[i][0], x[i][1] = v.Next()
	}
	return x, nil
}

func optionsOf(m map[string]float64) (out []lang.Option) {
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out = append(out, lang.Option{Name: k, Value: m[k]})
	}
	return out
}

// slides are the options that slide in Sonic Pi's synths, but for amp and pan, which do in all; and those that change at once.
var slides = map[string]string{
	"bass_foundation": "note cutoff res", "bass_highend": "note cutoff res drive", "beep": "note amp pan", "bnoise": "cutoff res",
	"chipbass": "note", "chiplead": "note width", "chipnoise": "freq_band amp", "cnoise": "cutoff res",
	"dark_ambience": "note cutoff res detune1 detune2 ring", "dpulse": "note cutoff detune pulse_width dpulse_width",
	"dsaw": "note cutoff detune", "dtri": "note cutoff detune", "dull_bell": "note", "fm": "note cutoff divisor depth",
	"gnoise": "cutoff res", "growl": "note cutoff res", "hollow": "note cutoff res norm",
	"mod_beep": "note cutoff mod_phase mod_range mod_pulse_width", "mod_dsaw": "note cutoff mod_phase mod_range mod_pulse_width detune",
	"mod_fm": "note cutoff mod_phase mod_range mod_pulse_width divisor depth mod_wave", "mod_pulse": "note cutoff mod_phase mod_range mod_pulse_width pulse_width",
	"mod_saw": "note cutoff mod_phase mod_range mod_pulse_width mod_wave mod_invert_wave", "mod_sine": "note cutoff mod_phase mod_range mod_pulse_width",
	"mod_tri": "note cutoff mod_phase mod_range mod_pulse_width", "noise": "cutoff res",
	"organ_tonewheel": "note bass quint fundamental oct nazard blockflute tierce larigot sifflute rs_freq",
	"piano":           "note amp", "pluck": "note amp pluck_decay coef", "pnoise": "cutoff res", "pretty_bell": "note", "prophet": "note cutoff res",
	"pulse": "note cutoff pulse_width", "rodeo": "note cutoff rq", "saw": "note cutoff amp pan", "sine": "note", "square": "note cutoff",
	"subpulse": "note cutoff pulse_width sub_amp sub_detune", "supersaw": "note cutoff res", "tb303": "note cutoff cutoff_min res pulse_width wave",
	"tri": "note cutoff", "winwood_lead": "note cutoff lfo_width lfo_rate res", "zawa": "note cutoff res phase pulse_width range wave invert_wave disable_wave",
}

// fromTo is what an option goes from and to.
var fromTo = map[string][2]float64{
	"note": {52, 64.3}, "cutoff": {60, 105}, "res": {0.2, 0.85}, "drive": {1, 5}, "amp": {0.3, 1.5}, "pan": {-0.8, 0.7}, "width": {0, 2},
	"freq_band": {2, 11}, "detune1": {12, 3}, "detune2": {24, 31}, "ring": {0.2, 0.6}, "detune": {0.1, 4}, "pulse_width": {0.5, 0.1},
	"dpulse_width": {0.5, 0.2}, "divisor": {2, 3.5}, "depth": {1, 6}, "norm": {0, 1}, "mod_phase": {0.1, 0.03}, "mod_range": {5, 12},
	"mod_pulse_width": {0.5, 0.2}, "mod_wave": {1, 3}, "mod_invert_wave": {0, 1}, "bass": {8, 0}, "quint": {8, 1}, "fundamental": {2, 8},
	"oct": {8, 3}, "nazard": {0, 7}, "blockflute": {0, 8}, "tierce": {1, 8}, "larigot": {0, 5}, "sifflute": {0, 8}, "rs_freq": {6.7, 2},
	"pluck_decay": {30, 2}, "coef": {0.3, 0.8}, "rq": {0.5, 0.2}, "sub_amp": {1, 0.2}, "sub_detune": {-12, -5}, "cutoff_min": {30, 55},
	"wave": {0, 2}, "lfo_width": {0.01, 0.05}, "lfo_rate": {8, 3}, "phase": {0.5, 0.1}, "range": {24, 7}, "disable_wave": {0, 1},
	"invert_wave": {0, 1}, "phase_offset": {0, 0.25}, "noise": {1, 3},
}

// SlideSettings are each option of each synth, the ways to go there in turn, and some more of :saw's.
var SlideSettings = func() (out []SlideSetting) {
	ways := []SlideSetting{{Shape: 1}, {Shape: 3}, {Shape: 5, Curve: -4}, {Shape: 6}, {Shape: 7}, {Shape: 4}, {Shape: 5, Curve: 3}, {Shape: 0}}
	n := 0
	for _, synth := range voices.Names() {
		for _, option := range strings.Fields(slides[synth]) {
			w := ways[n%len(ways)]
			n++
			w.Synth, w.Option, w.Slide = synth, option, 0.5
			w.From, w.To = fromTo[option][0], fromTo[option][1]
			out = append(out, w)
		}
	}
	return append(out,
		SlideSetting{Synth: "dpulse", Option: "pulse_width", From: 0.5, To: 0.1, Slide: 0.3, Shape: 3, Then: map[string]float64{"dpulse_width": 0.5, "dpulse_width_slide": 0.4}},
		SlideSetting{Synth: "chiplead", Option: "note", From: 52.37, To: 60.58, Slide: -1, Then: map[string]float64{"note_resolution": 1}},
		SlideSetting{Synth: "chipbass", Option: "note", From: 52.37, To: 60.58, Slide: -1},
		SlideSetting{Synth: "saw", Option: "note", From: 52, To: 60, Slide: 0.5, Shape: 8},
		SlideSetting{Synth: "saw", Option: "note", From: 52, To: 60, Slide: 0.5, Shape: 8, Then: map[string]float64{"note": 48}},
		SlideSetting{Synth: "saw", Option: "note", From: 52, To: 45, Slide: -1},
		SlideSetting{Synth: "saw", Option: "note", From: 52, To: 60, Slide: 0.5, Shape: 2},
		SlideSetting{Synth: "saw", Option: "note", From: 52, To: 60, Slide: 0.5, Shape: 1, Then: map[string]float64{"note_slide": 0.1}},
		SlideSetting{Synth: "saw", Option: "note", From: 52, To: 60, Slide: 0.5, Shape: 1, Then: map[string]float64{"note_slide_shape": 3}},
		SlideSetting{Synth: "saw", Option: "note", From: 52, To: 60, Slide: 0.5, Shape: 3, Then: map[string]float64{"note": 48}},
		SlideSetting{Synth: "saw", Option: "note", From: 52, To: 60, Slide: 0.5, Shape: 1, Then: map[string]float64{"cutoff": 70, "cutoff_slide": 0.3}},
		SlideSetting{Synth: "saw", Option: "pan", From: 0, To: -1, Slide: 0.5, Shape: 6},
		SlideSetting{Synth: "saw", Option: "pan", From: 0, To: -1, Slide: 0.5, Shape: 7},
		SlideSetting{Synth: "saw", Option: "pan", From: -1, To: 1, Slide: 0.5, Shape: 6},
		SlideSetting{Synth: "saw", Option: "pan", From: -1, To: 1, Slide: 0.5, Shape: 7},
		SlideSetting{Synth: "saw", Option: "pan", From: -0.1, To: -1, Slide: 0.5, Shape: 2},
		SlideSetting{Synth: "saw", Option: "amp", From: 0, To: 1, Slide: 0.5, Shape: 2},
		SlideSetting{Synth: "saw", Option: "amp", From: 1, To: 0, Slide: 0.5, Shape: 2},
		SlideSetting{Synth: "beep", Option: "phase_offset", From: 0, To: 0.25, Slide: -1},
		SlideSetting{Synth: "sine", Option: "phase_offset", From: 0.6, To: 0.1, Slide: -1, Then: map[string]float64{"note": 60}},
		SlideSetting{Synth: "zawa", Option: "pulse_width", From: 0.5, To: 0.1, Slide: -1, With: map[string]float64{"wave": 1, "phase": 0.4}},
		SlideSetting{Synth: "zawa", Option: "pulse_width", From: 0.3, To: 0.8, Slide: 0.5, Shape: 1, With: map[string]float64{"wave": 1, "phase": 0.13}},
		SlideSetting{Synth: "dark_ambience", Option: "noise", From: 1, To: 3, Slide: -1},
		SlideSetting{Synth: "dark_ambience", Option: "noise", From: 0, To: 4, Slide: -1},
		SlideSetting{Synth: "hollow", Option: "noise", From: 1, To: 2, Slide: -1},
		SlideSetting{Synth: "hollow", Option: "noise", From: 0, To: 4, Slide: -1})
}()
