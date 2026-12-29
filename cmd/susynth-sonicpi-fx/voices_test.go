package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
)

// What the module's language gives of a set, its voices sound: the program is
// started once for each, as susynth starts it, with the samples.zip that lies
// beside the READER.
func TestTheNotesOfASetAreSounded(t *testing.T) {
	archive := filepath.Join(filepath.Dir(os.Getenv("READER")), play.ArchiveName)
	if _, err := os.Stat(archive); err != nil {
		t.Skip("no samples beside the reader:", err)
	}
	if err := os.Symlink(archive, filepath.Join(folder, play.ArchiveName)); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(filepath.Join(folder, play.ArchiveName))

	cmd := exec.Command(filepath.Join(folder, "helper"), voicehelp.Arg)
	var said bytes.Buffer
	cmd.Stderr = &said
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	l, err := voicehelp.Talk(in, out, func() { cmd.Process.Kill() }, 10*time.Second, func(text string) { t.Error("it says:", text) })
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		l.End(nil)
		<-l.Gone()
		cmd.Wait()
		if said.Len() > 0 {
			t.Errorf("it wrote on its standard error: %s", &said)
		}
	}()
	names := l.Names()
	if len(names.Voices) < 40 || len(names.Samples) != 195 {
		t.Errorf("%d synths and %d samples", len(names.Voices), len(names.Samples))
	}

	c := start(t).open(t, 10*time.Second)
	const set = `use_bpm 60
live_loop(:synth) { synth :prophet, note: :c3, release: 0.4; sleep 0.5 }
live_loop(:sample) { sample :bd_tek; sleep 0.5 }
live_loop(:changed) { sample :ambi_choir, rate: 0.5, start: 0.1, attack: 0.1, lpf: 90, pan: 1; sleep 1 }
live_loop(:quiet) { play 60, amp: 0; sleep 1 }
with_fx :reverb do
  with_fx(:pan, pan: 1) { live_loop(:right) { play 60; sleep 0.5 } }
end`
	m, err := c.Run(lang.Run{Code: set, Voices: names.Voices, Samples: names.Samples})
	if err != nil || len(m) > 0 {
		t.Fatalf("%v %+v", err, m)
	}
	g, err := c.Until(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	parts := []string{"synth", "sample", "changed", "quiet", "right"}
	var notes []voicehelp.Note
	for _, ev := range g.Events {
		switch ev.Kind {
		case lang.EventEffect, lang.EventEffectEnd, lang.EventChange:
			notes = append(notes, voicehelp.Note{Slot: -1, Event: ev})
			continue
		case lang.EventNote:
		default:
			continue
		}
		if ev.Drum != "" && !slices.Contains(names.Samples, ev.Drum) || ev.Drum == "" && !slices.Contains(names.Voices, ev.Voice) {
			t.Errorf("the voices have no %q %q", ev.Drum, ev.Voice)
		}
		notes = append(notes, voicehelp.Note{Slot: slices.Index(parts, ev.Part), Event: ev})
	}
	const rate, block = 48000, 480
	p, err := l.Open(rate)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.Give(notes, 1); err != nil {
		t.Fatal(err)
	}
	peak := make([][2]float32, len(parts)) // left, right
	into := make([][]float32, len(parts))
	for i := range into {
		into[i] = make([]float32, 2*block)
	}
	for at := 0; at < rate; at += block {
		if !p.Render(int64(at), block, []int{0, 1, 2, 3, 4}, into, 10*time.Second) {
			t.Fatalf("no sound at frame %d (%v)", at, l.Err())
		}
		for i, b := range into {
			for j, x := range b {
				peak[i][j%2] = max(peak[i][j%2], x, -x)
			}
		}
	}
	for i, name := range parts {
		left, right := peak[i][0], peak[i][1]
		switch name {
		case "quiet":
			if left != 0 || right != 0 {
				t.Errorf("%s: %v", name, peak[i])
			}
		case "changed":
			if left > 1e-6 || right < 0.01 {
				t.Errorf("%s, which is all on the right: %v", name, peak[i])
			}
		case "right": // in a pan, and that in a reverb, which puts a little of it on the left
			if left == 0 || right < 4*left {
				t.Errorf("%s, in its effects: %v", name, peak[i])
			}
		default:
			if left < 0.05 || right < 0.05 || left > 0.6 || right > 0.6 {
				t.Errorf("%s: %v", name, peak[i])
			}
		}
	}
	if wrong, late := p.Said(); len(wrong) > 0 || late > 0 {
		t.Errorf("wrong: %+v, late: %d", wrong, late)
	}
}

// Without the samples it says what is wrong, and ends.
func TestTheVoicesWithoutTheirSamples(t *testing.T) {
	b, err := exec.Command(filepath.Join(folder, "helper"), voicehelp.Arg).CombinedOutput()
	if err == nil || !strings.Contains(string(b), play.ArchiveName) {
		t.Errorf("%v: %s", err, b)
	}
}
