package voices

import (
	"math"
	"sync"
)

// SuperCollider's Saw and Pulse (OscUGens.cpp), sum for sum: a train of band-limited impulses, summed up with a leak of
// 0.999 a sample. It is all of it: how many harmonics there are, that a level which stays sinks, and where each begins, a
// Saw at -0.46 and a Pulse at nothing, with a width that opens over its first control block.

const (
	blitSize = 8192    // of the tables: a whole sine, of which a cycle of the wave takes a half
	blitBad  = 1e20    // where 1/sine is too large to go by
	blitOne  = 1 << 28 // a cycle, in the units of phase
)

type blitTable [blitSize + 1]float32

// blitTables are the sine, and one over it.
var blitTables = sync.OnceValues(func() (sine, over *blitTable) {
	sine, over = new(blitTable), new(blitTable)
	for i := range sine {
		d := math.Sin(float64(i) * 2 * math.Pi / blitSize)
		sine[i], over[i] = float32(d), float32(1/d)
	}
	for i := range 9 {
		for _, k := range []int{i, blitSize - i, blitSize/2 - i, blitSize/2 + i} {
			over[k] = blitBad
		}
	}
	return sine, over
})

func (t *blitTable) at(phase int32) float32 {
	i := uint32(phase) >> 16 & (blitSize - 1)
	return t[i] + (t[i+1]-t[i])*(float32(uint32(phase)&0xffff)/65536)
}

// blit is a train of impulses, whose sum the two waves are.
type blit struct {
	sine, over *blitTable
	sr         float64
	inc        float64 // of the phase, for a hertz
	hz         float32
	harmonics  int32
	scale      float32
	phase      int32
	step       int32
	quiet      bool

	// a new number of harmonics comes in over a block
	fading   bool
	was      int32
	wasScale float32
	fade     float32
}

func newBlit(sr float64) blit {
	b := blit{sr: sr, inc: blitSize * 65536 * 0.5 / sr}
	b.sine, b.over = blitTables()
	return b
}

// block sets the pitch for the next control block. Above half the sample rate not even one harmonic is left, and there is
// silence: SuperCollider divides by 0 there, and what comes out is no number.
func (b *blit) block(hz float32) {
	if b.quiet = !(float64(hz) <= b.sr/2); b.quiet {
		b.hz = 0
		return
	}
	hz = max(hz, 0.01)
	b.fading, b.fade = false, 0
	top := hz
	if hz != b.hz {
		n := max(1, int32(b.sr*0.5/float64(hz)))
		if b.fading = b.hz != 0 && n != b.harmonics; b.fading {
			top = max(hz, b.hz)
		}
		b.was, b.wasScale = b.harmonics, b.scale
		b.harmonics, b.scale, b.hz = n, float32(0.5/float64(n)), hz
	}
	b.step = int32(b.inc * float64(top))
}

// at is an impulse train's value at a phase, times twice the harmonics and one; peak says that it is at the top of one.
func (b *blit) at(phase, harmonics int32) (x float32, peak bool) {
	y := b.sine.at(phase * (2*harmonics + 1))
	i := uint32(phase) >> 16 & (blitSize - 1)
	if b.over[i] == blitBad || b.over[i+1] == blitBad {
		d := b.sine.at(phase)
		if d < 0.0005 && d > -0.0005 {
			return 0, true
		}
		return y / d, false
	}
	return y * b.over.at(phase), false
}

// train is the impulse train at a phase, without what is constant in it.
func (b *blit) train(phase int32) float32 {
	if b.quiet {
		return 0
	}
	x, peak := b.at(phase, b.harmonics)
	if peak {
		return 1
	}
	x = (x - 1) * b.scale
	if b.fading {
		y, _ := b.at(phase, b.was)
		y = (y - 1) * b.wasScale
		x = y + b.fade*(x-y)
	}
	return x
}

// saw is SuperCollider's Saw.
type saw struct {
	blit
	i int
	y float32
}

func newSaw(sr float64) saw { return saw{blit: newBlit(sr), y: -0.46} }

// next is the next sample. The pitch is asked for at each, and heard at the beginning of a control block.
func (s *saw) next(hz float64) float64 {
	if s.i%blockLen == 0 {
		s.block(float32(hz))
	}
	s.i++
	s.y = s.train(s.phase) + 0.999*s.y
	s.phase += s.step
	s.fade += 1.0 / blockLen
	return float64(s.y)
}

// pulse is SuperCollider's Pulse.
type pulse struct {
	blit
	i           int
	y           float32
	width, open int32 // how far the second train is ahead, and how much more with each sample
	to          int32 // how far it is as the block ends
}

func newPulse(sr float64) pulse { return pulse{blit: newBlit(sr)} }

func (p *pulse) next(hz, width float64) float64 {
	if p.i%blockLen == 0 {
		p.block(float32(hz))
		p.width, p.to = p.to, int32(math.Mod(width, 4)*blitOne)
		p.open = (p.to - p.width) / blockLen
	}
	p.i++
	p.y = p.train(p.phase) - p.train(p.phase+p.width) + 0.999*p.y
	p.phase += p.step
	p.width += p.open
	p.fade += 1.0 / blockLen
	return float64(p.y)
}
