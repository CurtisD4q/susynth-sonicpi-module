package voices_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// The recordings are those that voices/THIRD-PARTY.md names.
func TestThePianosRecordingsAreThoseOfItsSource(t *testing.T) {
	b, err := os.ReadFile("piano.pcm")
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != "2a3d61a54f25b90508d61f997eab9ecd3e24268f8913241c8ea0a5fe679d3944" {
		t.Error("piano.pcm is ", got)
	}
}

// A piano is a key struck once: how hard is vel:, and a control of note: comes too late.
func TestAPianosKeyIsStruckOnce(t *testing.T) {
	soft, hard := peak(held(t, "piano", 60, map[string]float64{"vel": 0.2})), peak(held(t, "piano", 60, map[string]float64{"vel": 0.9}))
	if hard < 2*soft {
		t.Errorf("vel: 0.9 (%g) is not much louder than 0.2 (%g)", hard, soft)
	}
	play := func(c voices.Control) (out []float32) {
		v, err := voices.New("piano", 48000, 0, 0, voices.Params{Note: 60, Amp: 1, Release: 1}, 1)
		if err != nil {
			t.Fatal(err)
		}
		v.Control(c, 1000)
		for !v.Done() {
			l, r := v.Next()
			out = append(out, l, r)
		}
		return out
	}
	up := voices.NoControl()
	up.Note = 72
	if !slices.Equal(play(voices.NoControl()), play(up)) {
		t.Error("a control of note: changes the piano")
	}
}

// Notes far off the keyboard play, and stay inside the recordings.
func TestAPianoPlaysAnyNote(t *testing.T) {
	for _, note := range []float64{-1000, -5, 0, 127, 160, 1000} {
		for _, hard := range []float64{0, 1} {
			held(t, "piano", note, map[string]float64{"hard": hard, "vel": 1, "stereo_width": 1})
		}
	}
}
