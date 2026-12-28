package voices

import "math"

// newPluck is Sonic Pi's pluck, which is SuperCollider's Pluck: a string (Karplus and Strong's). Pink noise as
// long as one period goes into a delay line of that length and round it, through a filter that takes
// some of its highs each time.
func newPluck(v *Voice, o func(string, float64) float64) *native {
	noise, decay := o("noise_amp", 0.8), o("pluck_decay", 30)
	coef := clamp(o("coef", 0.3), -1, 1)
	n := 1
	for n < int(math.Ceil(clamp(o("max_delay_time", 0.125), 0, 10)*v.sr+1))+blockLen {
		n *= 2
	}
	buf, w := make([]float64, n), 0
	at := func(k int) float64 { return buf[k&(n-1)] }
	src := pinkSrc(v)
	in := int(v.sr/v.freq + 0.5)
	var last, freq, back, feed float64
	return &native{next: func() float64 {
		if v.freq != freq {
			freq = v.freq
			back = clamp(v.sr/freq, 2, float64(n-1)) // PluckC's shortest is 2
			feed = 0
			if decay != 0 {
				feed = math.Copysign(math.Exp(math.Log(0.001)/freq/math.Abs(decay)), decay)
			}
		}
		k := int(back)
		f := back - float64(k)
		y0, y1, y2, y3 := at(w-k+1), at(w-k), at(w-k-1), at(w-k-2)
		c1 := 0.5 * (y2 - y0)
		c2 := y0 - 2.5*y1 + 2*y2 - 0.5*y3
		c3 := 0.5*(y3-y0) + 1.5*(y1-y2)
		y := ((c3*f+c2)*f+c1)*f + y1
		last = (1-math.Abs(coef))*y + coef*last
		x := noise * src()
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
