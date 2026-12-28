package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// synths measures how loud each synth is in Sonic Pi with nothing said but its note, and
// says how far from it this module's is.
func synths(s server, record bool) error {
	const table = "voices/testdata/sonicpi.tsv"
	var out strings.Builder
	out.WriteString("synth\tkind\tnote\tLUFS\tpeak\n")
	fmt.Println("synth            kind     note  Sonic Pi         here             louder here by  the sounds apart")
	for _, name := range voices.Names() {
		design := "sonic-pi-" + name
		if d, ok := map[string]string{"sine": "sonic-pi-beep", "mod_beep": "sonic-pi-mod_sine"}[name]; ok {
			design = d
		}
		for _, kind := range voicetest.Kinds {
			if !kind.For(name) {
				continue
			}
			times, apart := kind.Times(name), kind.Apart()
			for _, note := range voicetest.LoudNotes {
				opt := map[string]float64{"note": note}
				if kind.Release != 0 { // a plain one has what Sonic Pi's design has of its own
					maps.Copy(opt, kind.Of(name))
				}
				var plays []play
				for i := range times {
					plays = append(plays, play{at: float64(i*apart) / voicetest.Rate, design: design, opt: opt})
				}
				x, err := s.render(float64(times*apart)/voicetest.Rate, plays, nil, nil)
				if err != nil {
					return err
				}
				lufs, peak := voicetest.Levels(x, times)
				mended := ""
				if kind.Mended(name) {
					mended = "  (mended here)"
				}
				fmt.Fprintf(&out, "%s\t%s\t%g\t%.2f\t%.3f\n", name, kind.Name, note, lufs, peak)
				y, err := kind.Play(name, note)
				if err != nil {
					return err
				}
				l, p := voicetest.Levels(y, times)
				file := fmt.Sprintf("%s-%s-%g-", name, kind.Name, note)
				if err := errors.Join(s.keep(file+"sonicpi", x), s.keep(file+"here", y)); err != nil {
					return err
				}
				fmt.Printf("%-16s %-7s %4g  %6.2f (%.3f)   %6.2f (%.3f)   %6.2f dB  %6.1f dB%s\n", name, kind.Name, note, lufs, peak, l, p, l-lufs, sound.Apart(y, x), mended)
			}
		}
	}
	if !record {
		return nil
	}
	return os.WriteFile(table, []byte(out.String()), 0o644)
}
