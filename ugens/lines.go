package ugens

import "sync"

// Delay lines are used again: a set may open an effect eight times a second for hours, and each
// of them, made anew, would be left for a collection to find.

const mostSizes = 256 // of lines that are kept: a set can ask for any

type lines[T float32 | float64] struct {
	mu    sync.Mutex
	sizes map[int]*sync.Pool
}

func (l *lines[T]) of(n int, make bool) *sync.Pool {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.sizes[n]
	if p == nil && make && len(l.sizes) < mostSizes {
		if l.sizes == nil {
			l.sizes = map[int]*sync.Pool{}
		}
		p = &sync.Pool{}
		l.sizes[n] = p
	}
	return p
}

func (l *lines[T]) take(n int) []T {
	if p := l.of(n, false); p != nil {
		if x, ok := p.Get().(*[]T); ok {
			clear(*x)
			return *x
		}
	}
	return make([]T, n)
}

func (l *lines[T]) give(x []T) {
	if len(x) == 0 {
		return
	}
	if p := l.of(len(x), true); p != nil {
		p.Put(&x)
	}
}

var (
	lines32 lines[float32]
	lines64 lines[float64]
)

// Line is n samples of silence, for a delay line. Give it back (Free) when nothing reads it any more.
func Line(n int) []float64 { return lines64.take(n) }

// Line32 is Line in single precision.
func Line32(n int) []float32 { return lines32.take(n) }

// Free lets a line be used again. Nothing may look at it after that.
func Free(x []float64) { lines64.give(x) }

// Free32 is Free for one of Line32.
func Free32(x []float32) { lines32.give(x) }

// Free lets go of what it holds: it is not run again.
func (p *PitchShift) Free() {
	Free32(p.buf)
	p.buf = nil
}

// Free lets go of what it holds: it is not run again.
func (g *GVerb) Free() {
	for i := range g.lines {
		Free32(g.lines[i].buf)
		g.lines[i].buf = nil
	}
	Free32(g.taps.buf)
	g.taps.buf = nil
	for _, side := range []*[4]diffuser{&g.left, &g.right} {
		for i := range side {
			Free32(side[i].buf)
			side[i].buf = nil
		}
	}
}
