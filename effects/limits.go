package effects

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// What the effects may hold. Each effect has memory of its own for as long
// as a set goes through it, and a few can be asked for much of it: an echo
// of a minute, a gverb in a huge room. One is held to a most of its own
// (longestDelay, gvRoom); here is the most of all of them together, which
// is many times what any set has been seen to use.

// MostMemory is the most bytes all effects hold together.
const MostMemory = 256 << 20

// What an effect is counted as holding before its own delay lines. In susynth's effects helper
// it has a piece of memory it shares with susynth, and a thread: eachHolds is those, and holds their
// number too, to a thousand or so. In a set of Sonic Pi's there is what the effect keeps
// of its sound and its options, and nothing else (eachPlays): the most measured is 29 KB, a filter's.
const (
	eachHolds = 256 << 10
	eachPlays = 32 << 10
)

// budget is the memory the effects hold.
type budget struct {
	mu     sync.Mutex
	most   int64
	held   int64
	looked time.Time // when what is let go was last looked for, and was not enough
	said   time.Time // when it last said that there is no room
	say    func(string)
}

var together = budget{most: MostMemory}

// share is one effect's part of a budget.
type share struct {
	b    *budget
	each int64 // what it is counted as before its delay lines
	n    int64
}

// Tell gives the effects a way to say something to the person playing
// (fx.Teller).
func (Effects) Tell(say func(string)) {
	together.mu.Lock()
	together.say = say
	together.mu.Unlock()
}

// take is a share of n bytes, and what each has, for the effect called name, or
// nil when there is no room for it.
func (b *budget) take(name string, n int64) *share {
	s := &share{b: b, each: eachHolds}
	if !s.resize(name, n) {
		return nil
	}
	return s
}

// resize makes the share n bytes, and what each has. It says false, and leaves it as it was,
// when there is no room for that.
func (s *share) resize(name string, n int64) bool {
	b := s.b
	b.mu.Lock()
	defer b.mu.Unlock()
	n += s.each
	more := n - s.n
	if b.held+more > b.most && more > 0 {
		b.collect(more)
	}
	if b.held+more > b.most && more > 0 {
		if b.say != nil && time.Since(b.said) > 10*time.Second {
			b.said = time.Now()
			// the first words are what an 80-column screen shows, and the
			// whole is what one of 150 does, after "the sonicpi module's effects: "
			b.say(fmt.Sprintf("no room for %s, so it is left out: a set's effects may hold %d MB. Use fewer, or a shorter max_phase or room", name, b.most>>20))
		}
		return false
	}
	b.held += more
	s.n = n
	return true
}

// collect gives back what effects that were let go still hold: Go would
// find them in time, and more bytes are wanted now. It is called with b.mu
// held, and lets it go meanwhile. Where it did not find enough it does not
// look again for a second, for a set may ask for a great many.
func (b *budget) collect(more int64) {
	if time.Since(b.looked) < time.Second {
		return
	}
	b.mu.Unlock()
	defer b.mu.Lock()
	runtime.GC() // finds what is let go, whose finalizers then give it back
	for range 20 {
		b.mu.Lock()
		fits := b.held+more <= b.most
		b.mu.Unlock()
		if fits {
			return
		}
		time.Sleep(time.Millisecond)
	}
	b.mu.Lock()
	b.looked = time.Now()
	b.mu.Unlock()
}

// giveBack is that the effect is let go. It may be said more than once.
func (s *share) giveBack() {
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	s.b.held -= s.n
	s.n = 0
}

// holds is how many bytes the delay lines of the effect called name hold, made with the
// options o.
func holds(name string, sr float64, o map[string]float64) int64 {
	switch name {
	case "echo":
		phase, most := 0.25, 2.0
		upd(o, "phase", &phase)
		upd(o, "max_phase", &most)
		return 2 * 8 * int64(combLen(delaySeconds(most, phase), sr))
	case "ping_pong":
		phase, most := 0.25, 1.0
		upd(o, "phase", &phase)
		upd(o, "max_phase", &most)
		return 2 * 4 * int64(sr*delaySeconds(most, phase))
	case "reverb":
		return 204 << 10
	case "flanger":
		return 2*8*int64(delayLen(0.2, sr)) + int64(sr/2)
	case "autotuner":
		return int64(256 << 10 * max(1, sr/48000)) // what it looks for the note in, and the grains
	case "gverb":
		size := 10.0
		upd(o, "room", &size)
		return gverbHolds(sr, size)
	case "whammy":
		most := 1.0
		upd(o, "max_delay_time", &most)
		return whammyHolds(sr, most)
	case "pitch_shift":
		if best(o) {
			return pvHolds
		}
		window := 0.2
		upd(o, "window_size", &window)
		return 2 * ugens.PitchShiftHolds(sr, window)
	}
	return 0
}

// Holds is how many bytes the effect called name is counted as holding in a set of Sonic Pi's, with
// the options o. One that is changed is asked about again.
func Holds(name string, sr float64, o map[string]float64) int64 {
	return eachPlays + holds(name, sr, o)
}

// gverbHolds is holds of a gverb in a room of that size.
func gverbHolds(sr, size float64) int64 { return 2 * ugens.GVerbHolds(sr, clamp(size, 1, gvRoom)) }
