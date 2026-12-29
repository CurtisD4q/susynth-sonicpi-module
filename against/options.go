package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// changes has control change each option of each synth that Sonic Pi lets it change, on its own design and on this
// module's, and says which of them are heard: a design may take one as it sounds, or not, whatever the list says.
func changes(s server, record bool) error {
	const table = "voices/testdata/sonicpi-control.tsv"
	list, err := os.ReadFile("voices/testdata/sonicpi-options.txt")
	if err != nil {
		return err
	}
	play1 := func(p voicetest.SlideSetting) ([][2]float32, error) {
		var plays []play
		for i := range p.Times() {
			at := float64(i) * voicetest.SlideSeconds
			plays = append(plays, play{at: at, design: designOf(p.Synth), opt: p.First(), set: []change{{at + voicetest.SlideAt, p.Change()}}})
		}
		return s.render(float64(p.Times())*voicetest.SlideSeconds, plays, nil, nil)
	}
	out := strings.Builder{}
	out.WriteString("synth\toption\tin Sonic Pi control\n")
	apart := 0
	for _, p := range voicetest.OptionSettings(string(list)) {
		if !strings.HasPrefix(p.String(), s.only) {
			continue
		}
		if p.From == p.To {
			return fmt.Errorf("%s: nothing says what it goes to", p)
		}
		x, err := play1(p)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		same, err := play1(p.Unchanged())
		if err != nil {
			return err
		}
		again, err := play1(p.Unchanged())
		if err != nil {
			return err
		}
		chance := p.Changed(again, same, false) > -100
		y, err := p.Play()
		if err != nil {
			return err
		}
		still, err := p.Unchanged().Play()
		if err != nil {
			return err
		}
		theirs, ours := p.Changed(x, same, chance), p.Changed(y, still, false)
		a, b := voicetest.IsChanged(theirs, chance), voicetest.IsChanged(ours, false)
		mark := ""
		if a != b {
			mark = "   <-- not as in Sonic Pi"
			apart++
		}
		fmt.Printf("%7.1f %-6s there (%.1f where nothing changes), %7.1f here   %s%s\n", theirs, map[bool]string{true: "chance"}[chance], p.Changed(again, same, chance), ours, p, mark)
		says := map[bool]string{true: "is heard", false: "does nothing"}
		fmt.Fprintf(&out, "%s\t%s\t%s\n", p.Synth, p.Option, says[a])
	}
	fmt.Println(apart, "are not as in Sonic Pi")
	if record {
		return os.WriteFile(table, []byte(out.String()), 0o644)
	}
	return nil
}
