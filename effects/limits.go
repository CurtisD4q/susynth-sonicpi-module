package effects

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"time"
)

// What the effects may hold. Each effect has memory of its own for as long
// as a set goes through it, and a few can be asked for much of it: an echo
// of a minute, a gverb in a huge room. One is held to a most of its own
// (longestDelay, gvRoom); here is the most of all of them together, which
// is many times what any set has been seen to use.

// MostMemory is the most bytes all effects hold together.
const MostMemory = 1 << 30

// eachHolds is what an effect is counted as holding before its own delay
// lines: the sound it shares with susynth, its thread, and what little
// the rest keep. It holds their number too: a thousand or so.
const eachHolds = 1 << 20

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
	b *budget
	n int64
}

// Tell gives the effects a way to say something to the person playing
// (fx.Teller).
func (Effects) Tell(say func(string)) {
	together.mu.Lock()
	together.say = say
	together.mu.Unlock()
}

// take is a share of n bytes for the effect called name, or nil when there
// is no room for it.
func (b *budget) take(name string, n int64) *share {
	s := &share{b: b}
	if !s.resize(name, n) {
		return nil
	}
	return s
}

// resize makes the share n bytes. It says false, and leaves it as it was,
// when there is no room for that.
func (s *share) resize(name string, n int64) bool {
	b := s.b
	b.mu.Lock()
	defer b.mu.Unlock()
	more := n - s.n
	if b.held+more > b.most && more > 0 {
		b.collect(more)
	}
	if b.held+more > b.most && more > 0 {
		if b.say != nil && time.Since(b.said) > 10*time.Second {
			b.said = time.Now()
			b.say(fmt.Sprintf("there is no room for all of this set's effects: together they may hold %d MB, and the next (%s) would be over it. "+
				"The sound goes by the ones there is no room for unchanged. Fewer effects make room, and so do shorter ones: max_phase of echo and ping_pong, room of gverb",
				b.most>>20, name))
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

// giveBack is that the effect is let go.
func (s *share) giveBack() {
	s.b.mu.Lock()
	s.b.held -= s.n
	s.b.mu.Unlock()
	s.n = 0
}

// holds is how many bytes the effect called name holds, made with the
// options o.
func holds(name string, sr float64, o map[string]float64) int64 {
	n := int64(eachHolds)
	switch name {
	case "echo":
		phase, most := 0.25, 2.0
		upd(o, "phase", &phase)
		upd(o, "max_phase", &most)
		n += 2 * 8 * int64(combLen(delaySeconds(most, phase), sr))
	case "ping_pong":
		phase, most := 0.25, 1.0
		upd(o, "phase", &phase)
		upd(o, "max_phase", &most)
		n += 2 * 4 * int64(sr*delaySeconds(most, phase))
	case "autotuner":
		n += 2 << 20 // what it looks for the note in
	case "gverb":
		size := 10.0
		upd(o, "room", &size)
		n = gverbHolds(sr, size)
	case "whammy":
		n += 2 * 8 * int64(delayLen(1.5, sr))
	case "pitch_shift":
		n += 2 * 8 * int64(delayLen(1, sr))
	}
	return n
}

// gverbHolds is holds of a gverb in a room of that size.
func gverbHolds(sr, size float64) int64 {
	size = clamp(size, 1, gvRoom)
	var secs float64
	for _, s := range gverbLens {
		secs += s
	}
	lines := secs * math.Pow(size/10, gvExp) * sr
	early := float64(gverbEarlyPos[len(gverbEarlyPos)-1]) * sr / 48000 * size
	return eachHolds + 2*8*int64(lines+early)
}
