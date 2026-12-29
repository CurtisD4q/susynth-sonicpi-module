package play_test

import (
	"errors"
	"io"
	"runtime"
	"testing"
	"time"

	"github.com/CurtisD4q/susynth/kit/beside"
	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
)

// A set that opens effects all the time plays whole, and the helper holds no more after minutes than after seconds.
func TestASetThatOpensEffectsForLongHoldsSteady(t *testing.T) {
	if !beside.CanShare() {
		t.Skip("no memory to share here")
	}
	if testing.Short() || raceOn {
		t.Skip("it plays for minutes, and counts memory that a race detector's is not")
	}
	for _, c := range []struct {
		name    string
		seconds int
		nest    []string
		each    float64 // seconds between them
		most    int64   // MB of what is in use and what is not collected yet
	}{
		{"an echo eight times a second", 120, []string{"echo"}, 0.125, 100},
		{"three nested, sixteen times a second", 24, []string{"reverb", "echo", "pitch_shift"}, 0.0625, 250},
	} {
		inR, inW := io.Pipe()
		outR, outW := io.Pipe()
		go func() {
			err := voicehelp.Serve(play.New(nil), inR, outW)
			inR.CloseWithError(io.EOF)
			outW.CloseWithError(err)
		}()
		l, err := voicehelp.Talk(inW, outR, func() { outR.CloseWithError(io.EOF) }, 20*time.Second, func(string) {})
		if err != nil {
			t.Fatal(err)
		}
		p, err := l.Open(rate)
		if err != nil {
			t.Fatal(err)
		}
		runtime.GC()
		var m, was runtime.MemStats
		runtime.ReadMemStats(&was)
		id, begun := int64(0), 0
		var peak uint64
		into := [][]float32{make([]float32, 2*4800)}
		for tenth := range 10 * c.seconds {
			var given []voicehelp.Note
			for ; float64(begun)*c.each < float64(tenth+3)/10; begun++ {
				at := float64(begun) * c.each
				outer := int64(0)
				for _, name := range c.nest {
					id++
					given = append(given, voicehelp.Note{Slot: -1, Event: lang.Event{At: at, Kind: lang.EventEffect, ID: id, Into: outer, Voice: name, Line: 3}})
					outer = id
				}
				given = append(given, voicehelp.Note{Event: lang.Event{At: at, Kind: lang.EventNote, Voice: "beep", Pitch: 60, Level: 0.1, Length: 0.05, Into: outer, Line: 4,
					Options: []lang.Option{{Name: "amp", Value: 0.1}, {Name: "release", Value: 0.05}}}})
				for i := range c.nest {
					given = append(given, voicehelp.Note{Slot: -1, Event: lang.Event{At: at, Kind: lang.EventEffectEnd, ID: id - int64(i)}})
				}
			}
			if err := p.Give(given, float64(tenth+3)/10); err != nil {
				t.Fatal(err)
			}
			if !p.Render(int64(tenth)*4800, 4800, []int{0}, into, 60*time.Second) {
				t.Fatalf("%s: nothing is made at %d tenths", c.name, tenth)
			}
			if tenth%5 == 0 {
				runtime.ReadMemStats(&m)
				peak = max(peak, m.HeapAlloc)
			}
			if tenth%(c.seconds*2) == 0 {
				t.Logf("%s: at %d s the heap is %d MB, and was up to %d", c.name, tenth/10, m.HeapAlloc>>20, peak>>20)
			}
			if wrong, late := p.Said(); len(wrong) > 0 || late > 0 {
				t.Fatalf("%s: at %d tenths it says %v, and %d are late", c.name, tenth, wrong, late)
			}
		}
		if got := (int64(peak) - int64(was.HeapAlloc)) >> 20; got > c.most {
			t.Errorf("%s: the heap goes up to %d MB, and %d were to be enough", c.name, got, c.most)
		}
		p.Close()
		l.End(errors.New("the test is over"))
	}
}
