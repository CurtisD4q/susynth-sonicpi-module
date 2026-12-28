package ugens

import "math"

// PitchShift is SuperCollider's PitchShift: four grains of the sound, each a quarter of a window
// after the one before, read back faster or slower than they came and faded in and out over a
// window. Its sums are in 32-bit floats, as there: they add up, and in others the grains would drift.
type PitchShift struct {
	buf            []float32
	w, mask        int
	frame          int
	slope          float32
	stage, count   int
	at, by         [4]float32 // how far back each grain reads, and how that moves a frame
	ramp, rampBy   [4]float32
	window         float64
	rate           float64
	rnd            uint32
	pitchDis, time float32
	ratio          float32
}

// NewPitchShift makes one for a window in seconds, which stays as long as it is then.
func NewPitchShift(window, sr float64, seed uint32) *PitchShift {
	window, n := shiftLen(window, sr)
	frame := (int(float32(window)*float32(sr)) + 2) &^ 3
	p := &PitchShift{buf: make([]float32, n), mask: n - 1, frame: max(4, frame), stage: 3, window: window, rate: sr, rnd: seed*2654435761 + 12345}
	p.slope = 2 / float32(p.frame)
	p.count = p.frame >> 2
	p.ramp = [4]float32{0.5, 1, 0.5, 0}
	p.rampBy = [4]float32{-p.slope, -p.slope, p.slope, p.slope}
	p.at, p.by = [4]float32{2, 2, 2, 2}, [4]float32{1, 1, 1, 1}
	p.Set(1, 0, 0)
	return p
}

// shiftLen is the window that is used for one asked for, and how many frames are kept for it.
func shiftLen(window, sr float64) (float64, int) {
	if window = min(max(window, 3/sr), 10); math.IsNaN(window) {
		window = 0.2
	}
	n := 1
	for n < int(math.Ceil(window*sr*3+3))+block {
		n *= 2
	}
	return window, n
}

// PitchShiftHolds is how many bytes one with that window holds.
func PitchShiftHolds(sr, window float64) int64 {
	_, n := shiftLen(window, sr)
	return int64(4 * n)
}

// Set gives it the ratio of the pitch, how far that is thrown about, and how many seconds the grains are.
func (p *PitchShift) Set(ratio, pitchDis, timeDis float64) {
	p.ratio, p.pitchDis = float32(ratio), float32(pitchDis)
	p.time = float32(min(max(timeDis, 0), p.window) * p.rate)
}

func (p *PitchShift) rand() float32 {
	p.rnd ^= p.rnd << 13
	p.rnd ^= p.rnd >> 17
	p.rnd ^= p.rnd << 5
	return float32(float64(p.rnd) / (1 << 32))
}

func (p *PitchShift) Run(x float64) float64 {
	if p.count <= 0 { // the next grain begins again
		p.count = p.frame >> 2
		p.stage = (p.stage + 1) & 3
		r := p.ratio
		if p.pitchDis != 0 {
			r += p.pitchDis * (2*p.rand() - 1)
		}
		r = min(max(r, 0), 4) - 1
		start := float32(2)
		if r >= 0 {
			start += float32(p.frame) * r
		}
		k := p.stage
		p.at[k], p.by[k] = start+p.time*p.rand(), -r
		p.ramp[k] = 0
		p.rampBy[k], p.rampBy[(k+2)&3] = p.slope, -p.slope
	}
	p.count--
	p.w = (p.w + 1) & p.mask
	var y float32
	for k := range p.at {
		p.at[k] += p.by[k]
		i := int(p.at[k])
		f := p.at[k] - float32(i)
		a := p.buf[(p.w-i)&p.mask]
		b := p.buf[(p.w-i-1)&p.mask]
		y += (a + f*(b-a)) * p.ramp[k]
		p.ramp[k] += p.rampBy[k]
	}
	p.buf[p.w] = float32(x)
	return float64(y * 0.5)
}
