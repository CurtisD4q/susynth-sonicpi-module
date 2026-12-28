package voices

import (
	"math"
	"math/bits"
)

// The parts the synths are built from: SuperCollider's filters, shelves,
// oscillators, envelopes, delays and noises.

func midicps(m float64) float64 { return 440 * math.Pow(2, (m-69)/12) }

func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

// rqOf is Sonic Pi's res: (0..1, more is more resonant) as the filter's rq.
func rqOf(res float64) float64 { return 1 - clamp(res, 0, 1) }

// linlin maps x from a..b onto c..d.
func linlin(x, a, b, c, d float64) float64 { return c + (x-a)/(b-a)*(d-c) }

// scRLPF is SuperCollider's RLPF: a resonant two-pole low-pass.
type scRLPF struct {
	y1, y2, fr, rq, a0, b1, b2 float64
}

func (f *scRLPF) run(in, freq, rq, sr float64) float64 {
	if freq != f.fr || rq != f.rq {
		f.fr, f.rq = freq, rq
		pf := math.Min(freq, sr*0.49) * 2 * math.Pi / sr
		q := math.Max(0.001, rq)
		d := math.Tan(pf * q * 0.5)
		c := (1 - d) / (1 + d)
		f.b1 = (1 + c) * math.Cos(pf)
		f.b2 = -c
		f.a0 = (1 + c - f.b1) * 0.25
	}
	y0 := f.a0*in + f.b1*f.y1 + f.b2*f.y2
	out := y0 + 2*f.y1 + f.y2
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
type butter struct{ x1, x2, y1, y2 float64 }

func (b *butter) low(x, freq, sr float64) float64 {
	pf := math.Min(freq, sr*0.49) * math.Pi / sr
	c := 1 / math.Tan(pf)
	c2 := c * c
	s := math.Sqrt2 * c
	a0 := 1 / (1 + s + c2)
	b1 := 2 * (1 - c2) * a0
	b2 := (1 - s + c2) * a0
	y := a0*(x+2*b.x1+b.x2) - b1*b.y1 - b2*b.y2
	b.x2, b.x1, b.y2, b.y1 = b.x1, x, b.y1, y
	return b.fin(y)
}

func (b *butter) fin(y float64) float64 {
	if math.IsNaN(y) || math.IsInf(y, 0) {
		*b = butter{}
		return 0
	}
	return y
}

// leakDC is SuperCollider's LeakDC.
type leakDC struct{ x1, y1, coef float64 }

func (l *leakDC) run(x float64) float64 {
	y := x - l.x1 + l.coef*l.y1
	l.x1, l.y1 = x, y
	return y
}

// leaky is what SuperCollider's Saw and Pulse do besides their shape: each sums up what
// it makes with a leak of 0.999 a sample, from nothing, so that a held level sinks. It
// is one for all that are added up, as it is linear.
type leaky struct {
	leakDC
	on bool
}

func (l *leaky) run(x float64) float64 {
	if !l.on {
		l.on, l.x1, l.coef = true, x, 0.999
	}
	return l.leakDC.run(x)
}

// dcBlock is a one-pole high-pass: it takes out a steady lean to one
// side, and nothing that is heard. Its zero value has its corner at 3 Hz
// for 48 kHz (a C1 loses 0.04 dB).
type dcBlock struct{ x1, y1, pole float64 }

const dcPole3Hz = 1 - 2*math.Pi*3/48000

func (d *dcBlock) run(x float64) float64 {
	p := d.pole
	if p == 0 {
		p = dcPole3Hz
	}
	y := x - d.x1 + p*d.y1
	d.x1, d.y1 = x, y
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

// curveEnv is a SuperCollider envelope held at its last level: breakpoints
// of (level, time) moved with a shape and curve. at is its level t seconds in.
type curveEnv struct {
	lv, tm []float64
	shape  int
	curve  float64
}

func (e *curveEnv) at(t float64) float64 {
	cur := e.lv[0]
	prev := e.lv[0]
	acc := 0.0
	for i := 1; i < len(e.lv); i++ {
		d := e.tm[i-1]
		if t < acc+d {
			return shapeAt(e.shape, e.curve, prev, e.lv[i], (t-acc)/d)
		}
		acc += d
		prev = e.lv[i]
		cur = prev
	}
	return cur
}

// adsrLin is Sonic Pi's straight-line envelope, for the synths that keep
// several of their own: times in seconds.
type adsrLin struct{ a, d, s, r, al, dl, sl float64 }

func adsrOf(o func(string, float64) float64, a, d, s, r, sl float64) adsrLin {
	p := adsrLin{a: o("attack", a), d: o("decay", d), s: o("sustain", s), r: o("release", r),
		al: o("attack_level", 1), sl: o("sustain_level", sl)}
	if p.dl = o("decay_level", -1); p.dl < 0 {
		p.dl = p.sl
	}
	return p
}

// shaped is the envelope with every move on one SuperCollider
// shape, t seconds in.
func (p adsrLin) shaped(t float64, shape int) float64 {
	seg := func(from, to, dur float64) (float64, bool) {
		if t >= dur {
			t -= dur
			return 0, false
		}
		return shapeAt(shape, 0, from, to, t/dur), true
	}
	if v, ok := seg(0, p.al, p.a); ok {
		return v
	}
	if v, ok := seg(p.al, p.dl, p.d); ok {
		return v
	}
	if v, ok := seg(p.dl, p.sl, p.s); ok {
		return v
	}
	if v, ok := seg(p.sl, 0, p.r); ok {
		return v
	}
	return 0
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

// sawBL is SuperCollider's Saw at phase p (0..1) and phase step dt:
// band-limited, and half the size of an LFSaw (measured against scsynth).
func sawBL(p, dt float64) float64 { return 0.5 * rampBL(p, dt) }

// pulseBL is SuperCollider's Pulse of width w: band-limited, with no DC, and
// half the size of an LFPulse.
func pulseBL(p, dt, w float64) float64 {
	if w >= 1 { // scsynth takes the fraction of a width past one (1.2 plays as 0.2)
		w -= math.Floor(w)
	}
	return 0.5 * pulseRamp(p, dt, w)
}

// lfTriBL is lfTriAt, band-limited.
func lfTriBL(p, dt float64) float64 {
	p += 0.75
	return triBL(p-math.Floor(p), dt)
}

// osc is a phase accumulator.
type osc struct{ p float64 }

func (o *osc) step(dt float64) float64 {
	o.p += dt
	o.p -= math.Floor(o.p)
	return o.p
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

// vibrato is SuperCollider's Vibrato: a sine on rate that wanders a little in
// rate and depth, which starts after delay and reaches full depth over onset.
type vibrato struct {
	v                     *Voice
	rate, depth, rvar, dv float64
	delay, onset, iphase  float64
	ph                    float64
	r0, r1, d0, d1        float64
	n                     int
}

func newVibrato(v *Voice, rate, depth, delay, onset, rvar, dvar, iphase float64) *vibrato {
	b := &vibrato{v: v, rate: rate, depth: depth, rvar: rvar, dv: dvar, delay: delay, onset: onset, iphase: iphase}
	b.r0, b.r1, b.d0, b.d1 = white(v), white(v), white(v), white(v)
	return b
}

// next is the modulation, -depth..depth, scaled by how far into the onset the note is.
func (b *vibrato) next(t float64) float64 {
	step := int(b.v.sr / 4) // the wander picks a new target four times a second
	if b.n%step == 0 {
		b.r0, b.r1 = b.r1, white(b.v)
		b.d0, b.d1 = b.d1, white(b.v)
	}
	f := float64(b.n%step) / float64(step)
	b.n++
	rate := b.rate * (1 + b.rvar*(b.r0+(b.r1-b.r0)*f))
	depth := b.depth * (1 + b.dv*(b.d0+(b.d1-b.d0)*f))
	b.ph += rate / b.v.sr
	ramp := 1.0
	if t < b.delay {
		ramp = 0
	} else if b.onset > 0 && t < b.delay+b.onset {
		ramp = (t - b.delay) / b.onset
	}
	return depth * ramp * math.Sin(2*math.Pi*b.ph+b.iphase)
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
type scBPF struct{ y1, y2 float64 }

func (b *scBPF) run(x, freq, rq, sr float64) float64 {
	pf := freq * 2 * math.Pi / sr
	pbw := rq * pf * 0.5
	c := 1 / math.Tan(pbw)
	d := 2 * math.Cos(pf)
	a0 := 1 / (1 + c)
	b1, b2 := c*d*a0, (1-c)*a0
	y0 := x + b1*b.y1 + b2*b.y2
	out := a0 * (y0 - b.y2)
	b.y2, b.y1 = b.y1, y0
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
