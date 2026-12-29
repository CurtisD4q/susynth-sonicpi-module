package effects

import (
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CurtisD4q/susynth/kit/fx"
)

var _ fx.Teller = Source

// small makes all effects hold no more than most for one test, and gives
// what is said meanwhile.
func small(t *testing.T, most int64) *[]string {
	t.Helper()
	letGo(t)
	var said []string
	together.mu.Lock()
	was := together.most
	together.most, together.looked, together.said = most, time.Time{}, time.Time{}
	together.mu.Unlock()
	Source.Tell(func(s string) { said = append(said, s) })
	t.Cleanup(func() {
		Source.Tell(nil)
		together.mu.Lock()
		together.most, together.looked, together.said = was, time.Time{}, time.Time{}
		together.mu.Unlock()
	})
	return &said
}

func held() int64 {
	together.mu.Lock()
	defer together.mu.Unlock()
	return together.held
}

// letGo waits until no effect is held.
func letGo(t *testing.T) {
	t.Helper()
	for range 200 {
		if held() == 0 {
			return
		}
		runtime.GC()
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("%d bytes are still held by effects that were let go", held())
}

// Every effect, made and played and let go, gives back all it was counted
// as holding, and holds no more than that.
func TestAnEffectHoldsWhatItIsCountedAs(t *testing.T) {
	if raceOn {
		t.Skip("a race detector's memory is not the effects'")
	}
	letGo(t)
	in, out := make([]float32, 2048), make([]float32, 2048)
	heap := func() int64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return int64(m.HeapAlloc)
	}
	try := func(name string, o map[string]float64) {
		t.Helper()
		before := heap()
		f := NewFX(name, 48000, o)
		if f == nil {
			t.Fatalf("%s %v is not made", name, o)
		}
		f.Process(out, in)
		got, counted := heap()-before, held()
		if got > counted {
			t.Errorf("%s %v holds %d KB and is counted as %d", name, o, got>>10, counted>>10)
		}
		if counted > 2*got+3*eachHolds {
			t.Errorf("%s %v is counted as %d KB and holds %d", name, o, counted>>10, got>>10)
		}
		runtime.KeepAlive(f)
		f = nil
		letGo(t)
	}
	for _, n := range FXUnits() {
		try(n, nil)
	}
	try("pitch_shift", map[string]float64{"quality": 1})
	for _, o := range []map[string]float64{{"phase": 60}, {"max_phase": 1e12}, {"max_phase": 0, "phase": 0}, {"max_phase": -5, "phase": 9}} {
		try("echo", o)
		try("ping_pong", o)
	}
	for _, r := range []float64{-1e12, 0, 1, 300, 1000, 1e12} {
		try("gverb", map[string]float64{"room": r})
	}
}

// All effects together hold no more than they may: the ones there is no
// room for are not made, which is said once and plainly, and there is room
// again when others are let go.
func TestAllEffectsTogetherAreHeld(t *testing.T) {
	said := small(t, 64<<20)
	var kept []FX
	for range 200 {
		if f := NewFX("echo", 48000, map[string]float64{"max_phase": 5}); f != nil {
			kept = append(kept, f)
		}
	}
	if len(kept) != 15 { // 5 seconds are 262144 samples: 4 MB for two sides, and a quarter
		t.Errorf("%d echoes of 5 seconds in 64 MB", len(kept))
	}
	if h := held(); h > 64<<20 {
		t.Errorf("they hold %d MB", h>>20)
	}
	if len(*said) != 1 || !strings.Contains((*said)[0], "no room for echo, so it is left out: a set's effects may hold 64 MB") {
		t.Errorf("said: %q", *said)
	}
	if f := NewFX("level", 48000, nil); f == nil {
		t.Error("there is room for a small one, and it is not made")
	}
	runtime.KeepAlive(kept)
	kept = nil
	together.mu.Lock()
	together.looked = time.Time{}
	together.mu.Unlock()
	if f := NewFX("echo", 48000, map[string]float64{"max_phase": 20}); f == nil {
		t.Error("the others were let go, and there is no room")
	}
	n := 0
	var small []FX
	for range 400 {
		if f := NewFX("level", 48000, nil); f != nil {
			small = append(small, f)
			n++
		}
	}
	if n == 0 || n > 256 {
		t.Errorf("%d of the smallest in 64 MB", n)
	}
	runtime.KeepAlive(small)
}

// A gverb whose room grows as it plays grows while there is room, and
// after that stays as it is and goes on sounding.
func TestAGverbThatGrowsIsHeld(t *testing.T) {
	said := small(t, 4<<20)
	in, out := make([]float32, 512), make([]float32, 512)
	in[0], in[1] = 1, 1
	f := NewFX("gverb", 48000, nil).(*simpleFX)
	var size float64
	for r := 10.0; r <= 1000; r += 10 {
		f.Set(map[string]float64{"room": r})
		f.Process(out, in)
		if h := held(); h > 4<<20 {
			t.Fatalf("room %v: %d MB held", r, h>>20)
		}
		for _, x := range out {
			if math.IsNaN(float64(x)) {
				t.Fatal("no sound")
			}
		}
		if len(*said) == 0 {
			size = r
		}
	}
	if len(*said) != 1 || !strings.Contains((*said)[0], "gverb") || size < 100 {
		t.Errorf("up to a room of %v, and said %q", size, *said)
	}
	full := held()
	f.Set(map[string]float64{"room": 20, "release": 5})
	if f.Process(out, in); held() >= full {
		t.Errorf("a smaller room holds %d, and the large one %d", held(), full)
	}
	runtime.KeepAlive(f)
}

// An effect that is done with and an effect that is new share their delay lines: opened and let go for as long as
// one likes, they hold what those hold that sound. The new one hears nothing of the old.
func TestEffectsOpenedForHoursHoldSteady(t *testing.T) {
	if raceOn {
		t.Skip("a race detector's memory is not the effects'")
	}
	letGo(t)
	in, out := make([]float32, 256), make([]float32, 256)
	for i := range in {
		in[i] = float32(i%5)/5 - 0.4
	}
	for _, name := range FXUnits() {
		var first []float32
		var live []FX
		var most int64 // that was in use at any time, over what was before
		var m, was runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&was)
		for i := range 2000 { // eight a second for four minutes, of which 16 sound at once
			f := NewFX(name, 48000, nil)
			if f == nil {
				t.Fatalf("%s: there is no room for number %d", name, i)
			}
			f.Process(out, in)
			if i == 0 {
				first = slices.Clone(out)
			} else if !slices.Equal(out, first) {
				t.Fatalf("%s: number %d sounds other than the first", name, i)
			}
			if live = append(live, f); len(live) > 16 {
				live[0].(fx.Releaser).Release()
				live = live[1:]
			}
			// What is in use, and not what waits to be collected: how much that is goes by how busy the computer is.
			if i == 99 || i%500 == 499 {
				runtime.GC()
				runtime.ReadMemStats(&m)
				most = max(most, int64(m.HeapAlloc)-int64(was.HeapAlloc))
			}
		}
		counted := int64(16 * (eachHolds + holds(name, 48000, nil)))
		if h := held(); h != counted {
			t.Errorf("%s: 16 are counted as %d KB, and hold %d", name, h>>10, counted>>10)
		}
		if most > counted+4<<20 {
			t.Errorf("%s: 16 at once hold up to %d MB, and %d are theirs", name, most>>20, counted>>20)
		}
		if anew := int64(m.TotalAlloc-was.TotalAlloc) / 2000; anew > 400<<10 {
			t.Errorf("%s: each makes %d KB anew, and leaves it to be collected", name, anew>>10)
		}
		for _, f := range live {
			f.(fx.Releaser).Release()
			f.(fx.Releaser).Release() // once is enough
		}
		if h := held(); h != 0 {
			t.Errorf("%s: %d bytes are held when none is left", name, h)
		}
	}
}
