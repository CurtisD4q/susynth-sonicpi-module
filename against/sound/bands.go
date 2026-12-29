package sound

import "math"

// Whole is how loud a sound is, both sides together, in dB.
func Whole(x [][2]float32) float64 {
	var p float64
	for _, f := range x {
		p += float64(f[0])*float64(f[0]) + float64(f[1])*float64(f[1])
	}
	return 10 * math.Log10(p/float64(max(1, 2*len(x)))+1e-30)
}

// Thirds are the centres of the bands that Bands gives, in Hz: thirds of an octave from 25 Hz to 20 kHz.
func Thirds() (out []float64) {
	for i := -16; i <= 13; i++ {
		out = append(out, 1000*math.Pow(2, float64(i)/3))
	}
	return out
}

// Bands is how loud a sound is in each of Thirds, both sides together, in dB.
func Bands(x [][2]float32) []float64 {
	const n = 8192
	power := make([]float64, n/2)
	re, im := make([]float64, n), make([]float64, n)
	for at := 0; at+n <= len(x); at += n / 2 {
		for i := range n { // the two sides are the two halves of one number: their powers add up over both halves of the spectrum
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/n)
			re[i], im[i] = float64(x[at+i][0])*w, float64(x[at+i][1])*w
		}
		fft(re, im)
		for k := 1; k < n/2; k++ {
			power[k] += re[k]*re[k] + im[k]*im[k] + re[n-k]*re[n-k] + im[n-k]*im[n-k]
		}
	}
	out := make([]float64, 0, 30)
	edge := math.Pow(2, 1.0/6)
	for _, hz := range Thirds() {
		// a bin counts for as much of the band as it lies in
		lo, hi, p := hz/edge*n/Rate, hz*edge*n/Rate, 0.0
		for k := int(lo + 0.5); k < n/2 && float64(k)-0.5 < hi; k++ {
			p += power[k] * max(0, min(hi, float64(k)+0.5)-max(lo, float64(k)-0.5))
		}
		out = append(out, 10*math.Log10(p+1e-30))
	}
	return out
}

// fft is the spectrum of a number of samples that is a power of two, in place.
func fft(re, im []float64) {
	n := len(re)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		if j ^= bit; i < j {
			re[i], re[j], im[i], im[j] = re[j], re[i], im[j], im[i]
		}
	}
	for size := 2; size <= n; size *= 2 {
		for k := range size / 2 {
			s, c := math.Sincos(-2 * math.Pi * float64(k) / float64(size))
			for i := k; i < n; i += size {
				j := i + size/2
				r, m := re[j]*c-im[j]*s, re[j]*s+im[j]*c
				re[j], im[j] = re[i]-r, im[i]-m
				re[i], im[i] = re[i]+r, im[i]+m
			}
		}
	}
}
