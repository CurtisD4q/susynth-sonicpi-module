package effects

import (
	"math"
	"math/bits"
)

// pitchFollower is SuperCollider's Pitch with what the autotuner's design gives it: a hundred times a second it lays
// what came in over itself, later and later, and takes the first lag at which the two agree by half. The pitch is
// the median of the last seven. Where it finds none, or it is quiet, the pitch stays as it was.
type pitchFollower struct {
	sr          float32
	short, long int // the periods it looks between
	hop         int
	buf         []float32
	n           int
	hz          float32
	last        [7]float32 // from low to high
	age         [7]int
	started     bool
}

const (
	pitchFirst, pitchLow, pitchHigh = 440, 60, 4000
	pitchQuiet, pitchAgree          = 0.01, 0.5
	pitchFine                       = 4 // up to this octave of lags each is tried, and then every 2nd, every 4th...
)

func newPitchFollower(sr float64) *pitchFollower {
	p := &pitchFollower{sr: float32(sr), short: int(sr / pitchHigh), long: int(sr / pitchLow), hop: max(int(sr/100), krBlock), hz: pitchFirst}
	p.buf = make([]float32, max(2*p.long, p.hop))
	for i := range p.last {
		p.last[i], p.age[i] = pitchFirst, i
	}
	return p
}

// fresh says, once, that nothing has gone in yet.
func (p *pitchFollower) fresh() bool {
	was := p.started
	p.started = true
	return !was
}

// run takes a block and returns the pitch.
func (p *pitchFollower) run(in []float32) float32 {
	for _, x := range in {
		p.buf[p.n] = x
		if p.n++; p.n == len(p.buf) {
			p.look()
			p.n = copy(p.buf, p.buf[p.hop:])
		}
	}
	return p.hz
}

// agree is how far what came in is as it was lag samples later.
func (p *pitchFollower) agree(lag int) (sum float32) {
	a, b := p.buf[:p.long], p.buf[lag:lag+p.long]
	for i, x := range a {
		sum += b[i] * x
	}
	return sum
}

func pitchStep(lag int) int { return 1 << max(0, bits.Len(uint(lag-1))-pitchFine) }

func (p *pitchFollower) look() {
	loud := false
	for _, x := range p.buf[:p.long] {
		if loud = math.Abs(float64(x)) >= pitchQuiet; loud {
			break
		}
	}
	if !loud {
		return
	}
	least := p.agree(0) * pitchAgree
	lag, step := 1, 1
	for ; lag <= p.long; lag += step {
		if p.agree(lag) < least {
			break
		}
		step = pitchStep(lag)
	}
	best, period := least, 0
	for ; lag <= p.long; lag += step {
		if lag >= p.short {
			if sum := p.agree(lag); sum <= least {
				if period > 0 {
					break
				}
			} else if sum > best {
				best, period = sum, lag
			}
		}
		step = pitchStep(lag)
	}
	if period == 0 {
		return
	}
	before, after := p.agree(period-1), float32(0)
	if period < p.long {
		after = p.agree(period + 1)
	}
	for before > best && period > 0 {
		after, best = best, before
		if period--; period == 0 {
			before = 0
			break
		}
		before = p.agree(period - 1)
	}
	for after > best && period < p.long {
		before, best = best, after
		period++
		after = p.agree(period + 1)
	}
	hz := p.sr / (float32(period) + 0.5*(after-before)/(2*best-after-before))
	if hz >= pitchLow && hz <= pitchHigh {
		p.hz = p.median(hz)
	}
}

// median puts hz in place of the oldest of the seven, and returns the middle one.
func (p *pitchFollower) median(hz float32) float32 {
	at, end := 0, len(p.last)-1
	for i := range p.age {
		if p.age[i] == end {
			at = i
		} else {
			p.age[i]++
		}
	}
	for ; at > 0 && hz < p.last[at-1]; at-- {
		p.last[at], p.age[at] = p.last[at-1], p.age[at-1]
	}
	for ; at < end && hz > p.last[at+1]; at++ {
		p.last[at], p.age[at] = p.last[at+1], p.age[at+1]
	}
	p.last[at], p.age[at] = hz, 0
	return p.last[len(p.last)/2]
}
