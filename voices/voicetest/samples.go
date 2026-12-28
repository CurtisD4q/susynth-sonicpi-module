package voicetest

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// SampleSeconds is how long a sample is listened to.
const SampleSeconds = 3

// A SampleSetting is a sample played one way.
type SampleSetting struct {
	Stereo   bool
	Amp, Pan float64
	Options  map[string]float64
	Then     map[string]float64 // what control changes, at ThenAt seconds
}

// ThenAt is a time at which a control block begins, at 48000 frames a second.
const ThenAt = 0.4

func (s SampleSetting) String() string {
	out := []string{"mono"}
	if s.Stereo {
		out[0] = "stereo"
	}
	if s.Amp != 1 || s.Pan != 0 {
		out = append(out, fmt.Sprintf("amp:%g pan:%g", s.Amp, s.Pan))
	}
	add := func(o map[string]float64) {
		for _, k := range slices.Sorted(maps.Keys(o)) {
			out = append(out, fmt.Sprintf("%s:%g", k, o[k]))
		}
	}
	add(s.Options)
	if s.Then != nil {
		out = append(out, "then")
		add(s.Then)
	}
	return strings.Join(out, " ")
}

// SampleSettings are the ways that are compared with Sonic Pi.
var SampleSettings = func() (out []SampleSetting) {
	type o = map[string]float64
	for _, stereo := range []bool{false, true} {
		for _, x := range []o{
			nil, {"rate": 0.5}, {"rate": -1}, {"rate": 2.3}, {"lpf": 80}, {"hpf": 90, "rate": -0.7},
			{"attack": 0.1, "release": 0.3}, {"attack": 0.05, "decay": 0.1, "sustain": 0.2, "release": 0.2, "attack_level": 0.8, "sustain_level": 0.3},
			{"sustain": 0, "release": 0.25, "env_curve": 6}, {"attack": 0.2, "sustain": 0.1, "release": 0.2, "env_curve": 7},
			{"attack": 0.2, "sustain": 0.1, "release": 0.2, "env_curve": 3}, {"attack": 0.2, "sustain": 0.1, "release": 0.2, "env_curve": 4},
			{"start": 0.25}, {"finish": 0.4}, {"start": 0.2, "finish": 0.7, "rate": 0.8}, {"start": 0.6, "finish": 0.1}, {"start": 0.1, "finish": 0.5, "rate": -1.5},
			{"start": 0, "sustain": 3}, {"start": 0, "attack": 0.1, "release": 0.2},
			{"norm": 1}, {"compress": 1}, {"compress": 1, "threshold": 0.05, "slope_above": 0.1, "pre_amp": 2},
			{"compress": 1, "slope_below": 1.5, "clamp_time": 0.002, "relax_time": 0.1}, {"norm": 1, "compress": 1, "lpf": 90, "hpf": 60},
			{"lpf": 100, "start": 0}, {"lpf": 110, "lpf_attack": 0.3}, {"lpf_attack": 0.1, "lpf_decay": 0.2, "lpf_sustain": 0.1, "lpf_release": 0.3, "lpf_min": 50, "lpf": 115},
			{"lpf_init_level": 60, "lpf_attack_level": 110, "lpf_decay_level": 70, "lpf_sustain_level": 90, "lpf_release_level": 40, "lpf_attack": 0.1, "lpf_decay": 0.1, "lpf_env_curve": 3},
			{"lpf_release_level": 40}, {"hpf": 70, "hpf_attack": 0.2}, {"hpf_max": 100}, {"hpf_release_level": 100, "hpf_release": 0.2},
			{"hpf_init_level": 100, "hpf_attack_level": 40, "hpf_decay_level": 80, "hpf_attack": 0.1, "hpf_decay": 0.1, "hpf_sustain": 0.3},
			{"pre_amp": 0.5}, {"env_curve": 2, "release": 0.3},
			{"pitch": 7}, {"pitch": -12, "window_size": 0.05}, {"pitch": 24}, {"pitch": 3, "rate": 0.7, "lpf": 100, "compress": 1},
		} {
			out = append(out, SampleSetting{Stereo: stereo, Amp: 1, Options: x})
		}
		out = append(out, SampleSetting{Stereo: stereo, Amp: 0.5, Pan: -0.6}, SampleSetting{Stereo: stereo, Amp: 2, Pan: 1, Options: o{"norm": 1}},
			SampleSetting{Stereo: stereo, Amp: 1, Then: o{"amp": 0.2, "pan": 0.8}},
			SampleSetting{Stereo: stereo, Amp: 1, Options: o{"lpf": 60}, Then: o{"lpf": 120, "lpf_slide": 0.3, "amp": 2, "amp_slide": 0.2, "amp_slide_shape": 3}},
			SampleSetting{Stereo: stereo, Amp: 1, Options: o{"hpf": 60, "start": 0.1}, Then: o{"hpf": 110, "hpf_slide": 0.3, "hpf_slide_shape": 5, "hpf_slide_curve": -4}},
			SampleSetting{Stereo: stereo, Amp: 1, Options: o{"compress": 1}, Then: o{"threshold": 0.02, "slope_above": 0.2, "pre_amp": 0.5, "pre_amp_slide": 0.4}},
			SampleSetting{Stereo: stereo, Amp: 1, Options: o{"pitch": 2}, Then: o{"pitch": -5, "pitch_slide": 0.4}})
	}
	return out
}()

// TestSample is a sound of 1.2 seconds at 44100 frames a second: notes that fade, with some noise, and
// not the same on the two sides.
func TestSample(stereo bool) *voices.Sample {
	const rate = 44100
	s := &voices.Sample{Rate: rate, Left: make([]float32, rate*6/5)}
	if stereo {
		s.Right = make([]float32, len(s.Left))
	}
	var seed uint32 = 5
	for i := range s.Left {
		t := float64(i) / rate
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		n := float64(seed)/math.MaxUint32*2 - 1
		env := math.Exp(-6 * math.Mod(t, 0.3))
		var a float64
		for h := 1; h < 9; h++ {
			a += math.Sin(2*math.Pi*110*float64(h)*t) / float64(h)
		}
		s.Left[i] = float32(env * (0.4*a + 0.1*n))
		if stereo {
			s.Right[i] = float32(env * (0.5*math.Sin(2*math.Pi*331*t) - 0.1*n))
		}
	}
	return s
}

// Play is the sample s as this module plays it.
func (p SampleSetting) Play(s *voices.Sample) ([][2]float32, error) {
	v, err := voices.NewPlayer(s, Rate, 0, voices.Params{Amp: p.Amp, Pan: p.Pan, Opt: p.Options}, 1)
	if err != nil {
		return nil, err
	}
	if p.Then != nil {
		at := ThenAt // so that it is not worked out as a constant
		v.Set(p.Then, int(math.Round(at*Rate)))
	}
	x := make([][2]float32, SampleSeconds*Rate)
	for i := range x {
		if v.Done() {
			break
		}
		x[i][0], x[i][1] = v.Next()
	}
	return x, nil
}
