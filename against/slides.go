package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/effects/effectstest"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// designOf is the name of a synth's compiled design.
func designOf(synth string) string {
	if d, ok := map[string]string{"sine": "beep", "mod_beep": "mod_sine"}[synth]; ok {
		synth = d
	}
	return "sonic-pi-" + synth
}

// slides, and samples for env_curve: 2, need SuperCollider's LFUGens with what Sonic Pi's own engine mends in it (SuperSonic, dsp/scsynth/synth/plugins/LFUGens.cpp, where it
// says CLOCKWORK_GUEST in EnvGen): in SuperCollider's own a slide of shape 6 or 7 through negative values, and one of shape 2 from 0, stands still, and a note with env_curve: 2 is silent until its attack is over.
//
// slides changes the options of notes, and then of effects, as they sound, on Sonic Pi's synths and on this module's.
func slides(s server, record bool) error {
	const table = "voices/testdata/sonicpi-slides.tsv"
	var out strings.Builder
	out.WriteString("setting\tdB of each tenth of a second, left and right\n")
	for _, p := range voicetest.SlideSettings {
		if !strings.HasPrefix(p.String(), s.only) {
			continue
		}
		var plays []play
		for i := range p.Times() {
			at := float64(i) * voicetest.SlideSeconds
			plays = append(plays, play{at: at, design: designOf(p.Synth), opt: p.First(), set: []change{{at + voicetest.SlideAt, p.Change()}, {at + voicetest.SlideAt + 0.1, p.Then}}})
		}
		x, err := s.render(float64(p.Times())*voicetest.SlideSeconds, plays, nil, nil)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		y, err := p.Play()
		if err != nil {
			return err
		}
		const change = int(voicetest.SlideAt * rate)
		x, y = x[:min(len(x), len(y))], y[:min(len(x), len(y))]
		a, b := p.Levels(x), p.Levels(y)
		most := 0.0
		for i := range a {
			if d := b[i] - a[i]; max(a[i], b[i]) > sound.Quiet+10 && max(d, -d) > max(most, -most) {
				most = d
			}
		}
		fmt.Printf("%7.1f dB before, %7.1f dB from there on, %+6.2f dB at most in a tenth of a second   %s\n",
			sound.Apart(y[:change], x[:change]), sound.Apart(y[change:], x[change:]), most, p)
		keep := strings.NewReplacer(" ", "-", ":", "").Replace(p.String())
		if err := s.keep(keep+"-sonicpi", x); err != nil {
			return err
		}
		if err := s.keep(keep+"-here", y); err != nil {
			return err
		}
		fmt.Fprint(&out, p)
		for _, l := range a {
			fmt.Fprintf(&out, "\t%.1f", l)
		}
		out.WriteByte('\n')
	}
	if record {
		if err := os.WriteFile(table, []byte(out.String()), 0o644); err != nil {
			return err
		}
	}
	return through(s, record, "effects/testdata/sonicpi-slides.tsv", effectstest.SlideSettings)
}
