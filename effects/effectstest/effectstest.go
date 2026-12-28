// Package effectstest has what the effects are held to Sonic Pi's own with: a sound, the
// settings it goes through, and how the two are compared. ./against plays it through Sonic
// Pi's compiled designs, and the tests of effects through the effects here.
package effectstest

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
)

const (
	Rate    = 48000
	Seconds = 6
)

// A Setting is an effect and its options, by Sonic Pi's names for them.
type Setting struct {
	Effect  string
	Options map[string]float64
}

func (s Setting) String() string {
	out := []string{s.Effect}
	for _, k := range slices.Sorted(maps.Keys(s.Options)) {
		out = append(out, fmt.Sprintf("%s:%g", k, s.Options[k]))
	}
	return strings.Join(out, " ")
}

// Mended says that this module is to differ from Sonic Pi with this setting: its design lets a
// loud burst through (effects/fxdsp3.go), and here there is none.
func (s Setting) Mended() bool {
	below, ok := s.Options["slope_below"]
	return s.Effect == "compressor" && ok && below < 1 || s.Effect == "wobble" && s.Options["filter"] > 0
}

type o = map[string]float64

// Settings are those that are compared.
var Settings = func() (out []Setting) {
	add := func(effect string, options ...o) {
		for _, x := range options {
			out = append(out, Setting{effect, x})
		}
	}
	add("ring_mod", o{}, o{"freq": 60}, o{"freq": 45, "mod_amp": 0.4})
	add("whammy", o{}, o{"transpose": 7}, o{"transpose": -12}, o{"transpose": 0}, o{"transpose": 1, "grainsize": 0.2, "deltime": 0.15}, o{"pre_amp": 0.5}, o{"deltime": 0.3, "max_delay_time": 0.1}, o{"deltime": 1.2, "max_delay_time": 0.5})
	add("compressor", o{}, o{"threshold": 0.05, "slope_above": 0.1}, o{"slope_below": 0.5}, o{"slope_below": 2, "slope_above": 1},
		o{"slope_below": 0.5, "clamp_time": 0.05, "relax_time": 0.2}, o{"slope_below": 0, "slope_above": 0})
	add("wobble", o{}, o{"wave": 1}, o{"filter": 1}, o{"filter": 1, "wave": 1, "phase": 0.2}, o{"wave": 3, "res": 0.95}, o{"wave": 1, "smooth": 0.05, "res": 0.5})
	for voice := range 5 {
		add("vowel", o{"voice": float64(voice), "vowel_sound": 1}, o{"voice": float64(voice), "vowel_sound": 4})
	}
	add("eq", o{"low_shelf": 0.5, "high_shelf": -0.5}, o{"low_shelf": 0.5, "low_shelf_note": 70, "low_shelf_slope": 0.5}, o{"high_shelf": 0.7, "high_shelf_note": 90, "high_shelf_slope": 1.8},
		o{"low_shelf": -0.6, "low_shelf_note": 60, "low_shelf_slope": 2, "mid": 0.4})
	add("slicer", o{}, o{"phase": 0.5, "pulse_width": 0.3}, o{"wave": 0, "phase": 0.2}, o{"wave": 2}, o{"wave": 3, "phase": 0.7, "phase_offset": 0.2},
		o{"smooth": 0.05, "amp_min": 0.2}, o{"smooth_up": 0.02, "smooth_down": 0.1, "pulse_width": 0.8, "invert_wave": 1})
	add("panslicer", o{}, o{"wave": 0, "phase": 0.3}, o{"wave": 3, "pan_min": -0.5}, o{"phase": 0.6, "pulse_width": 0.7, "smooth": 0.02})
	add("tremolo", o{"phase": 0.4}, o{"phase": 0.5, "wave": 1}, o{"phase": 0.3, "wave": 0, "depth": 0.9}, o{"phase": 0.3, "wave": 3}, o{"phase": 0.3, "wave": 4, "invert_wave": 1})
	add("flanger", o{}, o{"wave": 1, "phase": 1}, o{"wave": 2, "phase": 0.6, "feedback": 0.4}, o{"delay": 0}, o{"delay": 0, "depth": 0})
	add("ixi_techno", o{"phase": 0.7})
	add("gverb", o{}, o{"room": 70, "release": 8, "damp": 0.2, "spread": 1}, o{"room": 2, "release": 0.5, "spread": 0, "pre_damp": 0.9, "dry": 0.3},
		o{"ref_level": 0.1, "tail_level": 1, "room": 30})
	add("pitch_shift", o{"pitch": 7}, o{}, o{"pitch": -12}, o{"pitch": 5, "window_size": 0.03}, o{"pitch": 24, "window_size": 1.3})
	add("autotuner", o{}, o{"note": 57}, o{"formant_ratio": 1.5, "transpose": 7}, o{"formant_ratio": 0.6, "grains_period": 3}, o{"strength": 0.5, "retune": 0.2},
		o{"transpose": -12, "min_freq": 80, "max_formant_ratio": 2})
	add("distortion", o{}, o{"distort": 0.1}, o{"distort": 0.95})
	add("krush", o{"cutoff": 40, "res": 0.9}, o{}, o{"gain": 20, "cutoff": 120}, o{"gain": 1.5, "res": 0.7})
	add("tanh", o{}, o{"krunch": 0.5}, o{"krunch": 20})
	return out
}()

// Input is the sound: notes that begin and fade, bursts of noise, and quiet between them.
func Input() [][2]float32 {
	x := make([][2]float32, Seconds*Rate)
	var seed uint32 = 77
	for i := range x {
		t := float64(i) / Rate
		note := math.Mod(t, 0.75)
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		noise := float64(seed)/math.MaxUint32*2 - 1
		var l, r float64
		if note < 0.5 {
			hz := []float64{110, 220, 146.83, 440, 82.41, 329.63, 196, 65.41}[int(t/0.75)%8]
			env := math.Min(1, note/0.002) * math.Exp(-note*5) * math.Min(1, (0.5-note)/0.01)
			for h := 1; h <= 12; h++ { // a saw of 12 partials
				p := math.Sin(2*math.Pi*hz*float64(h)*t) / float64(h)
				l, r = l+0.4*env*p, r+0.4*env*p
			}
			if t > 3 {
				l, r = l+0.3*env*noise, r-0.2*env*noise
			}
		}
		x[i] = [2]float32{float32(l), float32(0.7 * r)}
	}
	return x
}

// Through is the sound after an effect, put back where it is played: susynth makes up for
// what the effect says it delays it by. It starts at the start of a control block, as in
// SuperCollider.
func (s Setting) Through(in [][2]float32) [][2]float32 {
	f := effects.NewFX(s.Effect, Rate, maps.Clone(s.Options))
	late := 0
	if l, ok := f.(interface{ Latency() int }); ok {
		late = l.Latency()
	}
	flat, out := make([]float32, 2*(len(in)+late)), make([]float32, 2*(len(in)+late))
	for i, x := range in {
		flat[2*i], flat[2*i+1] = x[0], x[1]
	}
	const block = 2 * 480
	for i := 0; i < len(flat); i += block {
		j := min(i+block, len(flat))
		f.Process(out[i:j], flat[i:j])
	}
	x := make([][2]float32, len(in))
	for i := range x {
		x[i] = [2]float32{out[2*(i+late)], out[2*(i+late)+1]}
	}
	return x
}
