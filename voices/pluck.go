package voices

import "math"

// newPluck is Sonic Pi's pluck, which is SuperCollider's Pluck: a string (Karplus and Strong's). Pink noise as
// long as one period goes into a delay line of that length and round it, through a filter that takes
// some of its highs each time.
func newPluck(v *Voice, o func(string, float64) float64) *native {
	noise, decay, damp := v.jump("noise_amp", 0.8), v.jump("pluck_decay", 30), v.jump("coef", 0.3)
	n := 1
	for n < int(math.Ceil(clamp(o("max_delay_time", 0.125), 0, 10)*v.sr+1))+blockLen {
		n *= 2
	}
	buf, w := make([]float64, n), 0
	at := func(k int) float64 { return buf[k&(n-1)] }
	src := pinkSrc(v)
	in := int(v.sr/v.freq + 0.5)
	var last float64
	var length, fed, mild moving // each goes to another over a control block
	t := 0
	return &native{next: func() float64 {
		if t%blockLen == 0 {
			feed := 0.0
			if decay.now != 0 {
				feed = math.Copysign(math.Exp(math.Log(0.001)/v.freq/math.Abs(decay.now)), decay.now)
			}
			length.set(clamp(v.sr/v.freq, 2, float64(n-1))) // PluckC's shortest is 2
			fed.set(feed)
			mild.set(clamp(damp.now, -1, 1))
		}
		t++
		back, feed, coef := length.next(), fed.next(), mild.next()
		k := int(back)
		f := back - float64(k)
		y0, y1, y2, y3 := at(w-k+1), at(w-k), at(w-k-1), at(w-k-2)
		c1 := 0.5 * (y2 - y0)
		c2 := y0 - 2.5*y1 + 2*y2 - 0.5*y3
		c3 := 0.5*(y3-y0) + 1.5*(y1-y2)
		y := ((c3*f+c2)*f+c1)*f + y1
		last = (1-math.Abs(coef))*y + coef*last
		x := noise.at() * src()
		if in > 0 {
			in--
		} else {
			x = 0
		}
		buf[w&(n-1)] = x + feed*last
		w++
		return 2.5 * last
	}}
}
