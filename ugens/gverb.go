package ugens

import "math"

// GVerb is SuperCollider's GVerb: a network of four delay lines that feed one another, with
// a filter in each, four early echoes, and diffusers before and after.
type GVerb struct {
	in, out          [4]float32 // the filters of the lines; what is mixed back
	first            float32    // the filter at the way in
	lines            [4]ring32
	lens             [4]int
	gains            [4]float32
	taps             ring32
	tapAt            [4]int
	tapGains         [4]float32
	left, right      [4]diffuser
	damp, bandwidth  float32
	dry, early, tail float32
	dryNow, by       float32 // the dry level goes to dry in steps, over a control block
	n                int     // frames made: the other levels rise over the first of them
}

// ring32 is a delay line as long as it is made.
type ring32 struct {
	buf []float32
	at  int
}

func (r *ring32) read(n int) float32 { return r.buf[(r.at-n+len(r.buf))%len(r.buf)] }

func (r *ring32) write(x float32) {
	r.buf[r.at] = x
	if r.at++; r.at == len(r.buf) {
		r.at = 0
	}
}

type diffuser struct {
	ring32
	coef float32
}

func (d *diffuser) run(x float32) float32 {
	was := d.buf[d.at]
	w := x - was*d.coef
	d.write(w)
	return was + w*d.coef
}

// NewGVerb makes one for a room of a size in metres, which takes seconds to fade by 60 dB. The
// rest are SuperCollider's own names.
func NewGVerb(sr, room, seconds, damping, bandwidth, spread, dry, early, tail float64) *GVerb {
	room = max(room, 1)
	g := &GVerb{early: float32(early), tail: float32(tail)}
	g.Set(damping, bandwidth, dry)
	longest := sr * room / 340
	alpha := math.Pow(0.001, 1/(sr*math.Max(seconds, 1e-3)))
	for i, part := range [4]float64{1, 0.816490, 0.707100, 0.632450} {
		size := int(math.RoundToEven(part * longest))
		g.lens[i] = int(part * longest)
		if i == 0 {
			size = nearPrime(int(longest))
			g.lens[i] = size
		}
		g.lines[i].buf = make([]float32, size)
		g.gains[i] = float32(-math.Pow(alpha, float64(g.lens[i])))
	}
	for i, part := range [4]float64{0.410, 0.300, 0.155, 0} {
		g.tapAt[i] = 5 + int(part*longest)
		g.tapGains[i] = float32(math.Pow(alpha, float64(g.tapAt[i])))
	}
	g.taps.buf = make([]float32, max(tapLen, g.tapAt[0]+1))
	scale := math.RoundToEven(0.632450*longest) / (210 + 159 + 562 + 410)
	side := func(r1, r2 float64) (d [4]diffuser) {
		c := 210 + 159 + int(spread*r1)
		e := 210 + 159 + 562 + int(3*spread*r2)
		for i, size := range [4]int{210, c - 210, e - c, 1341 - e} {
			d[i].buf = make([]float32, max(1, int(math.RoundToEven(scale*float64(size)))))
			d[i].coef = [4]float32{0.75, 0.75, 0.625, 0.625}[i]
		}
		return d
	}
	g.left, g.right = side(0.125541, 0.854046), side(-0.568366, -0.126815)
	return g
}

// tapLen is how long the line of the early echoes is, whatever the rate.
const tapLen = 44000

// GVerbHolds is how many bytes one in a room of that size holds, near enough.
func GVerbHolds(sr, room float64) int64 {
	longest := sr * max(room, 1) / 340
	return int64(4 * ((1+0.816490+0.707100+0.632450+2*0.632450)*longest + max(tapLen, 0.41*longest)))
}

// Set changes what can change as it sounds: how much of the highs each round loses, how much of them
// comes in, and how much of the sound itself is in what goes out.
func (g *GVerb) Set(damping, bandwidth, dry float64) {
	g.damp, g.bandwidth = float32(damping), float32(bandwidth)
	if to := float32(dry); to != g.dry || g.n == 0 {
		g.dry, g.by = to, (to-g.dryNow)/block
	}
}

// Keep takes over what sounds in another, where the room is of the same size.
func (g *GVerb) Keep(o *GVerb) {
	if g.lens != o.lens {
		return
	}
	g.in, g.out, g.first, g.lines, g.taps, g.n = o.in, o.out, o.first, o.lines, o.taps, o.n
	g.left, g.right, g.dryNow, g.by = o.left, o.right, o.dryNow, (g.dry-o.dryNow)/block
}

// nearPrime is the prime nearest to n, as SuperCollider up to 3.13 finds it. In its later source (0f84e2c, and
// in Sonic Pi's own engine) the search looks at n alone, by a slip: its bound is a half made whole, 0. Where n is
// no prime the first line is then one frame long, which is not what is meant, and not followed here. (In the source
// that GVerb came from, swh/ladspa's gverbdsp.c, the bound is half of n.)
func nearPrime(n int) int {
	prime := func(n int) bool {
		if n == 2 {
			return true
		}
		if n < 2 || n%2 == 0 {
			return false
		}
		for i := 3; i*i <= n; i += 2 {
			if n%i == 0 {
				return false
			}
		}
		return true
	}
	for k := 0; ; k++ {
		if prime(n + k) {
			return n + k
		}
		if prime(n - k) {
			return n - k
		}
	}
}

func (g *GVerb) Run(in float64) (l, r float64) {
	x := float32(in)
	up := min(1, float32(g.n)/block)
	g.n = min(g.n+1, block)
	early, tail := g.early*up, g.tail*up
	dry := g.dryNow
	if g.dryNow += g.by; (g.by > 0) == (g.dryNow >= g.dry) {
		g.dryNow, g.by = g.dry, 0
	}

	g.first = x*g.bandwidth + g.first*(1-g.bandwidth)
	z := g.left[0].run(g.first)
	var u, d [4]float32
	for i := range u {
		u[i] = g.tapGains[i] * g.taps.read(g.tapAt[i])
	}
	g.taps.write(z)
	sum, sign := float32(0), float32(1)
	for i := range d {
		g.in[i] = g.gains[i]*g.lines[i].read(g.lens[i])*(1-g.damp) + g.in[i]*g.damp
		d[i] = g.in[i]
		sum += sign * (tail*d[i] + early*u[i])
		sign = -sign
	}
	sum += x * early
	g.out = [4]float32{0.5 * (d[0] + d[1] - d[2] - d[3]), 0.5 * (d[0] - d[1] - d[2] + d[3]),
		0.5 * (-d[0] + d[1] - d[2] + d[3]), 0.5 * (d[0] + d[1] + d[2] + d[3])}
	for i := range g.lines {
		g.lines[i].write(u[i] + g.out[i])
	}
	a, b := sum, sum
	for i := 1; i < 4; i++ {
		a, b = g.left[i].run(a), g.right[i].run(b)
	}
	return float64(a + x*dry), float64(b + x*dry)
}
