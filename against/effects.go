package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/effects/effectstest"
)

// throughEffects plays one sound through Sonic Pi's effects and through this module's, and
// says how far apart they are.
func throughEffects(s server, record bool) error {
	const table = "effects/testdata/sonicpi.tsv"
	in := effectstest.Input()
	var out strings.Builder
	out.WriteString("setting\tdB of each tenth of a second, left and right\n")
	for _, e := range effectstest.Settings {
		opt := maps.Clone(e.Options)
		opt["in_bus"] = 2 // what comes in is on the buses after those that go out
		x, err := s.render(effectstest.Seconds, []play{{design: "sonic-pi-fx_" + e.Effect, opt: opt}}, in, nil)
		if err != nil {
			return err
		}
		if len(x) < len(in) {
			return fmt.Errorf("%s: %d frames, and not %d", e, len(x), len(in))
		}
		y := e.Through(in)
		name := strings.NewReplacer(" ", "-", ":", "").Replace(e.String())
		if err := errors.Join(s.keep(name+"-sonicpi", x), s.keep(name+"-here", y)); err != nil {
			return err
		}
		note := ""
		if e.Mended() {
			note = "  (mended here)"
		}
		fmt.Printf("%7.1f dB  %s%s\n", sound.Apart(y, x), e, note)
		fmt.Fprint(&out, e)
		for _, l := range sound.Levels(x[:len(in)]) {
			fmt.Fprintf(&out, "\t%.1f", l)
		}
		out.WriteByte('\n')
	}
	if !record {
		return nil
	}
	return os.WriteFile(table, []byte(out.String()), 0o644)
}
