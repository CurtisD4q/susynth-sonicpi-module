package voices_test

import (
	"os"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// Each option that Sonic Pi lets control change is heard to change on every synth that has it, where it is on Sonic Pi's
// own compiled design, and does nothing where it does nothing there: testdata/sonicpi-control.tsv has which (go run
// ./against options). One that a synth here read only as the note starts would be told to it in vain.
func TestControlChangesWhatItDoesInSonicPi(t *testing.T) {
	list, err := os.ReadFile("testdata/sonicpi-options.txt")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("testdata/sonicpi-control.tsv")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n")[1:] {
		f := strings.Split(line, "\t")
		want[f[0]+" "+f[1]] = f[2] == "is heard"
	}
	settings := voicetest.OptionSettings(string(list))
	has := map[string]bool{}
	for _, p := range settings {
		has[p.Synth] = true
		t.Run(p.Synth+" "+p.Option, func(t *testing.T) {
			t.Parallel()
			heard, known := want[p.Synth+" "+p.Option]
			if !known || p.From == p.To {
				t.Fatal("what it does in Sonic Pi is not known: go run ./against options")
			}
			x, err := p.Play()
			if err != nil {
				t.Fatal(err)
			}
			same, err := p.Unchanged().Play()
			if err != nil {
				t.Fatal(err)
			}
			if by := p.Changed(x, same, false); voicetest.IsChanged(by, false) != heard {
				t.Errorf("control changes it by %.1f dB, and in Sonic Pi it is heard: %v", by, heard)
			}
		})
	}
	if len(want) != len(settings) || len(has) != len(voices.Names()) {
		t.Errorf("%d options of %d synths, and %d are measured", len(settings), len(has), len(want))
	}
}
