package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/effects/effectstest"
	notes "github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
)

// nested is an effect of a set as with_fx opens it, the innermost first, and what control changes of it.
type nested struct {
	effect string
	opt    map[string]float64
	at     int // the frame it is changed on
	then   map[string]float64
}

// rounds are effects with what Sonic Pi has round each: pre_amp:, pre_mix:, mix: and amp:, as they are given, as
// they are changed at once and as they slide, and effects that lie in each other.
var rounds = map[string][]nested{
	"pre_amp, pre_mix, mix, amp": {{effect: "lpf", opt: map[string]float64{"cutoff": 80, "pre_amp": 0.7, "pre_mix": 0.6, "mix": 0.3, "amp": 1.2}}},
	"changed at once": {{effect: "distortion", opt: map[string]float64{"distort": 0.6}, at: 9600,
		then: map[string]float64{"pre_amp": 0.5, "pre_mix": 0.4, "mix": 0.5, "amp": 0.3}}},
	"mix slides": {{effect: "hpf", opt: map[string]float64{"cutoff": 70, "mix": 0.1}, at: 6400, then: map[string]float64{"mix": 1, "mix_slide": 0.5}}},
	"amp and pre_mix slide, with shapes": {{effect: "krush", opt: map[string]float64{"amp_slide_shape": 3, "pre_mix_slide_shape": 5, "pre_mix_slide_curve": 3}, at: 6400,
		then: map[string]float64{"amp": 0.2, "amp_slide": 0.4, "pre_mix": 0.1, "pre_mix_slide": 0.6}}},
	"mix past 1":     {{effect: "lpf", opt: map[string]float64{"cutoff": 60, "mix": 0.2}, at: 6400, then: map[string]float64{"mix": 3, "mix_slide": 0.5}}},
	"a reverb's mix": {{effect: "reverb", opt: map[string]float64{"room": 0.8}, at: 12800, then: map[string]float64{"mix": 0.9, "mix_slide": 0.3}}},
	"three in each other": {
		{effect: "slicer", opt: map[string]float64{"phase": 0.125, "mix": 0.8}},
		{effect: "echo", opt: map[string]float64{"phase": 0.1, "decay": 0.6, "mix": 0.6}, at: 19200, then: map[string]float64{"mix": 0.2, "mix_slide": 0.2}},
		{effect: "reverb", opt: map[string]float64{"mix": 0.5, "room": 0.7, "amp": 0.8}},
	},
}

// roundEffects plays one sound through them in Sonic Pi, and here.
func roundEffects(s server, _ bool) error {
	in := effectstest.Input()
	for _, name := range slices.Sorted(maps.Keys(rounds)) {
		var plays []play
		for i, e := range rounds[name] {
			opt := maps.Clone(e.opt)
			opt["in_bus"], opt["out_bus"] = float64(2+2*i), float64(4+2*i)
			if i == len(rounds[name])-1 {
				opt["out_bus"] = 0
			}
			one := play{design: "sonic-pi-fx_" + e.effect, opt: opt}
			if e.then != nil {
				one.set = []change{{float64(e.at) / rate, e.then}}
			}
			plays = append(plays, one)
		}
		x, err := s.render(effectstest.Seconds, plays, in, nil)
		if err != nil {
			return err
		}
		if len(x) < len(in) {
			return fmt.Errorf("%s: %d frames, and not %d", name, len(x), len(in))
		}
		y, err := here(rounds[name], in)
		if err != nil {
			return err
		}
		file := strings.NewReplacer(" ", "-", ",", "", "'", "").Replace(name)
		if err := errors.Join(s.keep(file+"-sonicpi", x), s.keep(file+"-here", y)); err != nil {
			return err
		}
		fmt.Printf("%7.1f dB  %s\n", sound.Apart(y, x), name)
	}
	return nil
}

// here is a sound through effects as the voices of a set have them.
func here(chain []nested, in [][2]float32) ([][2]float32, error) {
	x := make([]float32, 0, 2*len(in))
	for _, f := range in {
		x = append(x, f[0], f[1])
	}
	voices := notes.New(nil).Open(rate).(voicehelp.Effects)
	for _, e := range chain {
		fx, err := voices.Effect(lang.Event{Kind: lang.EventEffect, Voice: e.effect, Options: said(e.opt)}, 0)
		if err != nil {
			return nil, err
		}
		for i := 0; i < len(in); i += 64 {
			if e.then != nil && i == e.at {
				fx.Change(said(e.then))
			}
			fx.Process(x[2*i : min(len(x), 2*i+128)])
		}
	}
	y := make([][2]float32, len(in))
	for i := range y {
		y[i] = [2]float32{x[2*i], x[2*i+1]}
	}
	return y, nil
}

func said(opt map[string]float64) (out []lang.Option) {
	for _, name := range slices.Sorted(maps.Keys(opt)) {
		out = append(out, lang.Option{Name: name, Value: opt[name]})
	}
	return out
}
