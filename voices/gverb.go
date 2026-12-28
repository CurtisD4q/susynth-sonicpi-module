package voices

import "math"

// gverb is SuperCollider's GVerb: a network of four delay lines that feed one another, with
// a filter in each, four early echoes, and diffusers before and after.
type gverb struct {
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
	n                int // frames made: the levels rise over the first control block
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

// newGVerb makes one for a room of a size in metres, which takes seconds to fade by 60 dB. The
// rest are SuperCollider's own names.
func newGVerb(sr, room, seconds, damping, bandwidth, spread, dry, early, tail float64) *gverb {
	room = clamp(room, 1, 300)
	g := &gverb{damp: float32(damping), bandwidth: float32(bandwidth), dry: float32(dry), early: float32(early), tail: float32(tail)}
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
	g.taps.buf = make([]float32, 44000)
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

// nearPrime is the prime nearest to n, as SuperCollider up to 3.13 finds it. In its later source (0f84e2c, and
// in Sonic Pi's own engine) the search looks at n alone, by a slip: its bound is a half made whole, 0. Where n is
// no prime the first line is then one frame long, which is not what is meant, and not followed here.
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

func (g *gverb) run(in float64) (l, r float64) {
	x := float32(in)
	up := min(1, float32(g.n)/blockLen)
	g.n = min(g.n+1, blockLen)
	dry, early, tail := g.dry*up, g.early*up, g.tail*up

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
