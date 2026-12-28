package main

import (
	"fmt"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/effects/effectstest"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// mixers plays one sound through Sonic Pi's two mixers, one after the other, and through voices.Mixer. It is
// quiet, so that the limiter has nothing to do. SuperCollider has no SPLimiter: for this it was built from
// Sonic Pi's own engine (samaaron/supersonic at 99e5cdc).
func mixers(s server, _ bool) error {
	in := effectstest.Input()
	const quiet, late = 0.5, 72 // the limiter looks ahead by 1.5 ms
	for i := range in {
		in[i][0], in[i][1] = in[i][0]*quiet, in[i][1]*quiet
	}
	x, err := s.render(effectstest.Seconds, []play{
		{design: "sonic-pi-basic_mixer", opt: map[string]float64{"in_bus": 2, "out_bus": 20, "amp": voices.RunLevel, "amp_slide": 0}},
		{design: "sonic-pi-mixer", opt: map[string]float64{"in_bus": 20}},
	}, in, nil)
	if err != nil {
		return err
	}
	flat := make([]float32, 0, 2*len(in))
	for _, f := range in {
		flat = append(flat, f[0], f[1])
	}
	voices.NewMixer(rate).Process(flat)
	y := make([][2]float32, len(in)-late)
	for i := range y {
		y[i] = [2]float32{flat[2*i], flat[2*i+1]}
	}
	fmt.Printf("%7.1f dB  the mixers\n", sound.Apart(y, x[late:]))
	return nil
}
