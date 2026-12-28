package main

import (
	"errors"
	"fmt"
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
	const apart = voicetest.Apart
	var out strings.Builder
	out.WriteString("synth\tnote\tLUFS\tpeak\n")
	fmt.Println("synth            note  Sonic Pi         here             louder here by  the sounds apart")
	for _, name := range voices.Names() {
		design, times := "sonic-pi-"+name, voicetest.Times(name)
		if d, ok := map[string]string{"sine": "sonic-pi-beep", "mod_beep": "sonic-pi-mod_sine"}[name]; ok {
			design = d
		}
		for _, note := range voicetest.LoudNotes {
			var plays []play
			for i := range times {
				plays = append(plays, play{at: float64(i * apart), design: design, opt: map[string]float64{"note": note}})
			}
			x, err := s.render(float64(times*apart), plays, nil, nil)
			if err != nil {
				return err
			}
			lufs, peak := voicetest.Levels(x, times)
			fmt.Fprintf(&out, "%s\t%g\t%.2f\t%.3f\n", name, note, lufs, peak)
			y, err := voicetest.Plain(name, note, times, apart)
			if err != nil {
				return err
			}
			l, p := voicetest.Levels(y, times)
			file := fmt.Sprintf("%s-%g-", name, note)
			if err := errors.Join(s.keep(file+"sonicpi", x), s.keep(file+"here", y)); err != nil {
				return err
			}
			fmt.Printf("%-16s %4g  %6.2f (%.3f)   %6.2f (%.3f)   %6.2f dB  %6.1f dB\n", name, note, lufs, peak, l, p, l-lufs, sound.Apart(y, x))
		}
	}
	if !record {
		return nil
	}
	return os.WriteFile(table, []byte(out.String()), 0o644)
}
