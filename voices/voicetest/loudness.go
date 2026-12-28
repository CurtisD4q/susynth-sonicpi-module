package voicetest

import "math"

// Loudness is how loud a synth is with nothing said but its note, in LUFS: the
// loudest 400 ms (ITU-R BS.1770), averaged over C3, C4 and C5, four times each,
// as some synths have chance in them. opt is what the synth has of its own for the
// envelope's options, in seconds.
func Loudness(synth string, opt map[string]float64) (float64, error) {
	var sum float64
	const times = 12
	for i := range times {
		n := plain(synth)
		n.Seed = uint32(i)
		p := &n.Params
		p.Note, p.Opt = float64(48+12*(i%3)), opt
		get := func(k string, d float64) float64 {
			if x, ok := opt[k]; ok {
				return x
			}
			return d
		}
		p.Attack, p.Decay, p.Release = get("attack", 0), get("decay", 0), get("release", 1)
		n.Gate = int((p.Attack + p.Decay + get("sustain", 0)) * Rate)
		s, err := n.Start()
		if err != nil {
			return 0, err
		}
		var l, r []float64
		for range 5 * Rate {
			var x, y float32
			if !s.Done() {
				x, y = s.Next()
			}
			l, r = append(l, float64(x)), append(r, float64(y))
		}
		sum += loudest(l, r)
	}
	return sum / times, nil
}

// loudest is the loudest 400 ms of a sound at 48000 frames a second.
func loudest(l, r []float64) float64 {
	const win, hop = 19200, 4800
	for _, x := range [][]float64{l, r} {
		for _, c := range [2][5]float64{ // the standard's two K-weighting filters
			{1.53512485958697, -2.69169618940638, 1.19839281085285, -1.69065929318241, 0.73248077421585},
			{1, -2, 1, -1.99004745483398, 0.99007225036621},
		} {
			var x1, x2, y1, y2 float64
			for i, v := range x {
				y := c[0]*v + c[1]*x1 + c[2]*x2 - c[3]*y1 - c[4]*y2
				x2, x1, y2, y1 = x1, v, y1, y
				x[i] = y
			}
		}
	}
	best := math.Inf(-1)
	for s := 0; s+win <= len(l); s += hop {
		var p float64
		for i := s; i < s+win; i++ {
			p += l[i]*l[i] + r[i]*r[i]
		}
		best = max(best, -0.691+10*math.Log10(p/win+1e-300))
	}
	return best
}
