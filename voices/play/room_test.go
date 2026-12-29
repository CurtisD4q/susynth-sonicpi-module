package play_test

import (
	"errors"
	"io"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CurtisD4q/susynth/kit/beside"
	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
)

// counted is a set's voices whose effects are counted by the kit.
type counted interface {
	voicehelp.Voices
	voicehelp.Effects
	Holds(ev lang.Event) int64
	Most() (int64, string)
}

// asked is the module's voices, and whether the kit has asked how much they may hold.
type asked struct {
	voicehelp.Source
	by *atomic.Bool
}

type askedVoices struct {
	counted
	by *atomic.Bool
}

func (a asked) Open(rate int) voicehelp.Voices {
	return askedVoices{a.Source.Open(rate).(counted), a.by}
}

func (a askedVoices) Most() (int64, string) {
	a.by.Store(true)
	return a.counted.Most()
}

// Of 1,000 effects that begin at one moment there is room for the first ones, and a set of them sounds the same each time,
// to the bit.
func TestAThousandEffectsAreTheSameEachTime(t *testing.T) {
	if !beside.CanShare() {
		t.Skip("no memory to share here")
	}
	const notes, deep, frames = 250, 4, 960 // each note lies in four of its own
	var given []voicehelp.Note
	for i := range int64(notes) {
		for j := range int64(deep) {
			fx := note("ping_pong", "amp", 1+float64((i+j)%17)/8)
			fx.At, fx.Kind, fx.ID = 0, lang.EventEffect, i*deep+j+1
			if j > 0 {
				fx.Into = fx.ID - 1
			}
			given = append(given, voicehelp.Note{Event: fx})
		}
		n := note("beep", "note", 40+float64(i%50), "amp", 0.01)
		n.At, n.Into, n.Length = 0, (i+1)*deep, 1
		given = append(given, voicehelp.Note{Event: n})
	}
	var by atomic.Bool
	once := func() (x []float32, wrong int) {
		inR, inW := io.Pipe()
		outR, outW := io.Pipe()
		go func() {
			err := voicehelp.Serve(asked{play.New(nil), &by}, inR, outW)
			inR.CloseWithError(io.EOF)
			outW.CloseWithError(err)
		}()
		l, err := voicehelp.Talk(inW, outR, func() { outR.CloseWithError(io.EOF) }, 20*time.Second, func(string) {})
		if err != nil {
			t.Fatal(err)
		}
		defer l.End(errors.New("the test is over"))
		p, err := l.Open(rate)
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		if err := p.Give(given, 1); err != nil {
			t.Fatal(err)
		}
		x = make([]float32, 2*frames)
		if !p.Render(0, frames, []int{0}, [][]float32{x}, 60*time.Second) {
			t.Fatal("nothing is made")
		}
		for end := time.Now().Add(5 * time.Second); wrong == 0 && time.Now().Before(end); time.Sleep(time.Millisecond) {
			said, _ := p.Said()
			for _, w := range said {
				if strings.Contains(w.Text, "a set's effects may hold 256 MB. Use fewer") {
					wrong++
				}
			}
		}
		return x, wrong
	}
	first, wrong := once()
	if !by.Load() {
		t.Fatal("the kit does not ask how much they may hold")
	}
	if wrong == 0 {
		t.Error("it is not said that there is no room")
	}
	for i := range 4 {
		if x, _ := once(); !slices.Equal(x, first) {
			t.Fatalf("time %d sounds other than the first", i+2)
		}
	}
}

// Where the kit counts, no effect is refused here, whatever is yet to be let go of others.
func TestWhatTheKitCountsIsMade(t *testing.T) {
	p := play.New(nil).Open(rate).(counted)
	most, _ := p.Most()
	ev := note("level")
	ev.Kind = lang.EventEffect
	var kept []voicehelp.Effect
	for held := int64(0); held <= most+most/8; held += p.Holds(ev) {
		e, err := p.Effect(ev, 0)
		if err != nil {
			t.Fatalf("after %d: %v", len(kept), err)
		}
		kept = append(kept, e)
	}
}

// An effect is counted as what it holds, with the options it has.
func TestWhatAnEffectIsCountedAs(t *testing.T) {
	p := play.New(nil).Open(rate).(counted)
	holds := func(name string, options ...any) int64 { return p.Holds(note(name, options...)) }
	if small, large := holds("gverb"), holds("gverb", "room", 1000.0); small > 1<<20 || large < 5<<20 {
		t.Errorf("a gverb is counted as %d KB, and one of the largest room as %d", small>>10, large>>10)
	}
	if h := holds("lpf"); h > 64<<10 {
		t.Errorf("a filter is counted as %d KB", h>>10)
	}
	if holds("echo", "max_phase", 60.0) < 64<<20 || holds("echo") > 4<<20 {
		t.Error("an echo is not counted by its max_phase:")
	}
	if most, _ := p.Most(); most != effects.MostMemory || holds("echo", "phase", 1e9) > most {
		t.Error("the longest echo does not fit")
	}
}
