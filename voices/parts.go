package voices

import (
	"math"
	"math/bits"
)

// The parts the synths are built from: SuperCollider's filters, shelves,
// oscillators, envelopes, delays and noises.

func midicps(m float64) float64 { return 440 * math.Pow(2, (m-69)/12) }

func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

// linlin maps x from a..b onto c..d.
func linlin(x, a, b, c, d float64) float64 { return c + (x-a)/(b-a)*(d-c) }

// steps are three numbers of a filter of SuperCollider's. It hears its frequency and its width at the beginning of each
// control block, and goes to them over the block, a step every third sample.
type steps struct {
	freq, width float64
	now, by, to [3]float64
	n           int
}

// due is whether they are to be worked out again for this sample, and then set is called.
func (s *steps) due(freq, width float64) bool {
	if s.n%blockLen != 0 {
		return false
	}
	if s.n > 0 {
		s.now, s.by = s.to, [3]float64{}
	}
	if s.n > 0 && freq == s.freq && width == s.width {
		return false
	}
	s.freq, s.width = freq, width
	return true
}

func (s *steps) set(to [3]float64) {
	s.to = to
	if s.n == 0 {
		s.now = to
		return
	}
	for i := range s.by {
		s.by[i] = (to[i] - s.now[i]) / (blockLen / 3)
	}
}

// done is after each sample.
func (s *steps) done() {
	if s.n++; s.n%blockLen%3 == 0 {
		for i := range s.now {
			s.now[i] += s.by[i]
		}
	}
}

// scRLPF is SuperCollider's RLPF: a resonant two-pole low-pass.
type scRLPF struct {
	steps
	y1, y2 float64
}

func (f *scRLPF) run(in, freq, rq, sr float64) float64 {
	if f.due(freq, rq) {
		pf := math.Min(freq, sr*0.49) * 2 * math.Pi / sr
		q := math.Max(0.001, rq)
		d := math.Tan(pf * q * 0.5)
		c := (1 - d) / (1 + d)
		b1 := (1 + c) * math.Cos(pf)
		f.set([3]float64{(1 + c - b1) * 0.25, b1, -c})
	}
	y0 := f.now[0]*in + f.now[1]*f.y1 + f.now[2]*f.y2
	out := y0 + 2*f.y1 + f.y2
	f.done()
	if math.IsNaN(out) || math.IsInf(out, 0) {
		f.y1, f.y2 = 0, 0
		return 0
	}
	f.y2, f.y1 = f.y1, y0
	return out
}

// biq is a biquad (transposed direct form II).
type biq struct{ b0, b1, b2, a1, a2, z1, z2 float64 }

func (q *biq) run(x float64) float64 {
	y := q.b0*x + q.z1
	q.z1 = q.b1*x - q.a1*y + q.z2
	q.z2 = q.b2*x - q.a2*y
	return y
}

func (q *biq) set(b0, b1, b2, a0, a1, a2 float64) {
	q.b0, q.b1, q.b2, q.a1, q.a2 = b0/a0, b1/a0, b2/a0, a1/a0, a2/a0
}

// lowShelf is SuperCollider's BLowShelf (rs is the shelf slope).
func lowShelf(freq, rs, db, sr float64) biq {
	a := math.Pow(10, db/40)
	w := 2 * math.Pi * freq / sr
	cs, sn := math.Cos(w), math.Sin(w)
	al := sn / 2 * math.Sqrt((a+1/a)*(1/rs-1)+2)
	sa := 2 * math.Sqrt(a) * al
	var q biq
	q.set(a*((a+1)-(a-1)*cs+sa), 2*a*((a-1)-(a+1)*cs), a*((a+1)-(a-1)*cs-sa),
		(a+1)+(a-1)*cs+sa, -2*((a-1)+(a+1)*cs), (a+1)+(a-1)*cs-sa)
	return q
}

// peakEQ is SuperCollider's BPeakEQ (rq is the reciprocal of Q).
func peakEQ(freq, rq, db, sr float64) biq {
	a := math.Pow(10, db/40)
	w := 2 * math.Pi * freq / sr
	cs, al := math.Cos(w), math.Sin(w)*rq/2
	var q biq
	q.set(1+al*a, -2*cs, 1-al*a, 1+al/a, -2*cs, 1-al/a)
	return q
}

// lowpass2 is SuperCollider's LPF: a two-pole Butterworth low-pass.
func lowpass2(freq, sr float64) biq {
	w := 2 * math.Pi * math.Min(freq, sr*0.49) / sr
	cs, al := math.Cos(w), math.Sin(w)/math.Sqrt2
	var q biq
	q.set((1-cs)/2, 1-cs, (1-cs)/2, 1+al, -2*cs, 1-al)
	return q
}

// highpass2 is SuperCollider's HPF.
func highpass2(freq, sr float64) biq {
	w := 2 * math.Pi * math.Min(freq, sr*0.49) / sr
	cs, al := math.Cos(w), math.Sin(w)/math.Sqrt2
	var q biq
	q.set((1+cs)/2, -(1 + cs), (1+cs)/2, 1+al, -2*cs, 1-al)
	return q
}

// butter is SuperCollider's LPF again, for a cutoff that moves.
type butter struct {
	steps
	y1, y2 float64
}

func (b *butter) low(x, freq, sr float64) float64 {
	if b.due(freq, 0) {
		c := 1 / math.Tan(math.Min(freq, sr*0.49)*math.Pi/sr)
		a0 := 1 / (1 + math.Sqrt2*c + c*c)
		b.set([3]float64{a0, -2 * (1 - c*c) * a0, -(1 - math.Sqrt2*c + c*c) * a0})
	}
	y0 := x + b.now[1]*b.y1 + b.now[2]*b.y2
	y := b.now[0] * (y0 + 2*b.y1 + b.y2)
	b.done()
	if math.IsNaN(y) || math.IsInf(y, 0) {
		b.y1, b.y2 = 0, 0
		return 0
	}
	b.y2, b.y1 = b.y1, y0
	return y
}

// leakDC is SuperCollider's LeakDC.
type leakDC struct{ x1, y1, coef float64 }

func (l *leakDC) run(x float64) float64 {
	y := x - l.x1 + l.coef*l.y1
	l.x1, l.y1 = x, y
	return y
}

// normalizer is SuperCollider's Normalizer (and, with limit set, Limiter):
// the sound is delayed by two blocks of dur, and each block is scaled by a
// gain that moves from the one its first neighbour allows to the one its
// second allows, so the loudest sample reaches level.
type normalizer struct {
	level         float64
	n, pos        int
	mid, cur, out []float64
	prevMax, cMax float64
	gA, gB        float64
	flips         int
	limit         bool // a Limiter: it only turns loud sound down
}

func newNormalizer(level, dur, sr float64) *normalizer {
	n := int(math.Max(2, dur*sr))
	return &normalizer{level: level, n: n, mid: make([]float64, n), cur: make([]float64, n), out: make([]float64, n), gA: 1, gB: 1}
}

func (z *normalizer) run(x float64) float64 {
	var y float64
	if z.flips >= 2 {
		y = z.out[z.pos] * (z.gA + (z.gB-z.gA)*float64(z.pos)/float64(z.n))
	}
	z.cur[z.pos] = x
	z.cMax = math.Max(z.cMax, math.Abs(x))
	z.pos++
	if z.pos == z.n {
		z.pos = 0
		z.flips++
		gNew := z.level / math.Max(math.Max(z.prevMax, z.cMax), 1e-5)
		if z.limit && gNew > 1 {
			gNew = 1
		}
		z.gA, z.gB = z.gB, gNew
		z.prevMax, z.cMax = z.cMax, 0
		z.out, z.mid, z.cur = z.mid, z.cur, z.out
	}
	return y
}

// SuperCollider's low-frequency oscillators, from a phase in 0..1.
func lfTriAt(p float64) float64 { // starts at 0, rising
	p -= math.Floor(p)
	switch {
	case p < 0.25:
		return 4 * p
	case p < 0.75:
		return 2 - 4*p
	}
	return 4*p - 4
}

func lfSawAt(p float64) float64 { // starts at 0, rising to 1, then wraps to -1
	p += 0.5
	p -= math.Floor(p)
	return 2*p - 1
}

// lfTriBL is lfTriAt, band-limited.
func lfTriBL(p, dt float64) float64 {
	p += 0.75
	return triBL(p-math.Floor(p), dt)
}

// osc is a phase accumulator.
type osc struct{ p float64 }

// step is the phase now, and dt on.
func (o *osc) step(dt float64) float64 {
	p := o.p
	o.p += dt
	o.p -= math.Floor(o.p)
	return p
}

// delayC is a delay line read with cubic interpolation (SuperCollider's
// DelayC and AllpassC).
type delayC struct {
	buf []float64
	w   int
}

func newDelayC(maxSec, sr float64) *delayC {
	n := 1
	for float64(n) < maxSec*sr+4 {
		n <<= 1
	}
	return &delayC{buf: make([]float64, n)}
}

func (d *delayC) at(k int) float64 { return d.buf[(k+len(d.buf)*4)&(len(d.buf)-1)] }

// read gives the sound dsamp samples back (before this sample is written).
func (d *delayC) read(dsamp float64) float64 {
	dsamp = clamp(dsamp, 1, float64(len(d.buf)-3))
	p := float64(d.w) - dsamp
	i := int(math.Floor(p))
	f := p - float64(i)
	x0, x1, x2, x3 := d.at(i-1), d.at(i), d.at(i+1), d.at(i+2)
	c1 := 0.5 * (x2 - x0)
	c2 := x0 - 2.5*x1 + 2*x2 - 0.5*x3
	c3 := 0.5*(x3-x0) + 1.5*(x1-x2)
	return ((c3*f+c2)*f+c1)*f + x1
}

func (d *delayC) write(x float64) {
	d.buf[d.w&(len(d.buf)-1)] = x
	d.w = (d.w + 1) & (len(d.buf) - 1)
}

// white is a uniform -1..1 source for a native voice.
func white(v *Voice) float64 { return float64(v.noise()) }

// rand01 is a uniform 0..1 value (SuperCollider's Rand, taken once per note).
func rand01(v *Voice) float64 { return (white(v) + 1) / 2 }

// lfNoise1 is SuperCollider's LFNoise1: random values at freq per second with
// straight lines between them.
type lfNoise1 struct {
	v         *Voice
	step, pos float64
	from, to  float64
}

func newLFNoise1(freq float64, v *Voice) lfNoise1 {
	return lfNoise1{v: v, step: freq / v.sr, from: 2*rand01(v) - 1, to: 2*rand01(v) - 1}
}

func (l *lfNoise1) next() float64 {
	l.pos += l.step
	for l.pos >= 1 {
		l.pos--
		l.from, l.to = l.to, 2*rand01(l.v)-1
	}
	return l.from + (l.to-l.from)*l.pos
}

// vibrato is SuperCollider's Vibrato at control rate: a wave of two parabolas, whose rate and depth are thrown anew for
// each period, about the ones asked for.
type vibrato struct {
	v                        *Voice
	rate                     func() float64 // periods a second, heard as each period begins
	kr                       float64
	depth, rateVar, depthVar float64
	phase, step              float64 // -1 to 3
	up, down                 float64 // how far it goes on each side
	wait, rise               int     // blocks
	level, by                float64
}

// newVibrato has its times in seconds and phase in periods.
func newVibrato(v *Voice, rate func() float64, depth, delay, onset, rateVar, depthVar, phase float64) *vibrato {
	kr := v.sr / blockLen
	b := &vibrato{v: v, rate: rate, kr: kr, depth: depth, rateVar: rateVar, depthVar: depthVar,
		phase: 4*(phase-math.Floor(phase)) - 1, wait: int(clamp(delay, 0, 1e6) * kr), rise: int(clamp(onset, 0, 1e6) * kr)}
	b.by = 1 / float64(1+b.rise)
	b.level = b.by
	b.throw()
	return b
}

func (b *vibrato) throw() {
	b.step = 4 * b.rate() / b.kr * (1 + b.rateVar*white(b.v))
	b.up, b.down = b.depth*(1+b.depthVar*white(b.v)), b.depth*(1+b.depthVar*white(b.v))
}

// next is how far the next control block's value is over 1.
func (b *vibrato) next() float64 {
	if b.wait > 0 {
		b.wait--
		return 0
	}
	if b.phase >= 3 {
		b.phase -= 4 * math.Floor((b.phase+1)/4)
		b.throw()
	}
	z := b.phase
	y := b.up * (1 - z*z)
	if z >= 1 {
		z -= 2
		y = b.down * (z*z - 1)
	}
	b.phase += b.step
	if b.rise > 0 {
		b.rise--
		y *= b.level
		b.level += b.by
	}
	return y
}

// lfNoise2 is SuperCollider's LFNoise2 at control rate: chance in curves, that begins at 0.
type lfNoise2 struct {
	v                   *Voice
	blocks, left        int
	level, slope, curve float64
	next1, middle       float64
}

func newLFNoise2(hz float64, v *Voice) *lfNoise2 {
	x := white(v)
	return &lfNoise2{v: v, blocks: max(2, int(v.sr/blockLen/math.Max(hz, 0.001))), next1: x, middle: x / 2}
}

func (l *lfNoise2) next() float64 {
	if l.left <= 0 {
		was := l.next1
		l.next1, l.level = white(l.v), l.middle
		l.middle = (l.next1 + was) / 2
		l.left = l.blocks
		n := float64(l.blocks)
		l.curve = 2 * (l.middle - l.level - n*l.slope) / (n*n + n)
	}
	l.left--
	x := l.level
	l.slope += l.curve
	l.level += l.slope
	return x
}

// moving is a level that has a new value for each control block, and goes to it over the block.
type moving struct {
	now, by, to float64
	on          bool
}

func (m *moving) set(to float64) {
	if !m.on {
		m.on, m.to = true, to
	}
	m.now, m.by, m.to = m.to, (to-m.to)/blockLen, to
}

func (m *moving) next() float64 {
	x := m.now
	m.now += m.by
	return x
}

func whiteSrc(v *Voice) func() float64 { return func() float64 { return white(v) } }

func clipSrc(v *Voice) func() float64 {
	return func() float64 {
		if white(v) < 0 {
			return -1
		}
		return 1
	}
}

// brownSrc is SuperCollider's BrownNoise: a random walk bounced off +-1.
func brownSrc(v *Voice) func() float64 {
	z := 0.0
	return func() float64 {
		z += white(v) * 0.125
		if z > 1 {
			z = 2 - z
		} else if z < -1 {
			z = -2 - z
		}
		return z
	}
}

// graySrc is SuperCollider's GrayNoise: one random bit of a 32-bit number
// flips each sample.
func graySrc(v *Voice) func() float64 {
	var b int32
	return func() float64 {
		v.noise() // steps the generator
		b ^= int32(1) << ((v.rng >> 5) & 31)
		return float64(b) * 4.65661287308e-10
	}
}

// scBPF is SuperCollider's BPF (rq is bandwidth over frequency).
type scBPF struct {
	steps
	y1, y2 float64
}

func (b *scBPF) run(x, freq, rq, sr float64) float64 {
	if b.due(freq, rq) {
		pf := freq * 2 * math.Pi / sr
		c := 1 / math.Tan(rq*pf*0.5)
		a0 := 1 / (1 + c)
		b.set([3]float64{a0, c * 2 * math.Cos(pf) * a0, (1 - c) * a0})
	}
	y0 := x + b.now[1]*b.y1 + b.now[2]*b.y2
	out := b.now[0] * (y0 - b.y2)
	b.y2, b.y1 = b.y1, y0
	b.done()
	return out
}

// pinkSrc is SuperCollider's PinkNoise: the sum of sixteen random numbers, of
// which each sample throws one again, the first every other sample, the next
// half as often and so on, and one more that is new each time. Its random numbers
// are the voice's own.
func pinkSrc(v *Voice) func() float64 {
	next := func() uint32 {
		v.noise() // steps the generator
		return v.rng
	}
	var dice [16]uint32
	var total uint32
	for i := range dice {
		dice[i] = next() >> 13
		total += dice[i]
	}
	return func() float64 {
		throw := next()
		k := bits.TrailingZeros32(throw) & 15
		total += throw>>13 - dice[k]
		dice[k] = throw >> 13
		// as the last 23 bits of a float from 2 to 4
		return float64(math.Float32frombits((total+next()>>13)|0x40000000) - 3)
	}
}
