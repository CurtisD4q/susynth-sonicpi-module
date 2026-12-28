package voicetest

import "math"

// LoudNotes are the notes that a synth's loudness is measured at: C3, C4 and C5.
var LoudNotes = []float64{48, 60, 72}

// A synth's level is the mean of some notes, Apart seconds one after the other, as some
// synths have chance in them.
const Apart = 2

// Times is how many notes that is. pluck is a scrap of noise, another each time, and one note is
// some dB louder than the next.
func Times(synth string) int {
	if synth == "pluck" || synth == "dark_ambience" {
		return 40
	}
	return 4
}

// Plain is a note of a synth with nothing else said, a number of times.
func Plain(synth string, note float64, times, apart int) ([][2]float32, error) {
	own := Own[synth]
	x := make([][2]float32, times*apart*Rate)
	for i := range times {
		n := plain(synth)
		n.Seed = uint32(i)
		p := &n.Params
		p.Note, p.Opt = note, own
		get := func(k string, d float64) float64 {
			if x, ok := own[k]; ok {
				return x
			}
			return d
		}
		p.Attack, p.Decay, p.Release = get("attack", 0), get("decay", 0), get("release", 1)
		n.Gate = int((p.Attack + p.Decay + get("sustain", 0)) * Rate)
		s, err := n.Start()
		if err != nil {
			return nil, err
		}
		for j := i * apart * Rate; j < (i+1)*apart*Rate && !s.Done(); j++ {
			x[j][0], x[j][1] = s.Next()
		}
	}
	return x, nil
}

// Levels is the mean level (Level) of the parts a sound is in, each as long as the
// others.
func Levels(x [][2]float32, parts int) (lufs, peak float64) {
	n := (len(x) + parts - 1) / parts
	for i := range parts {
		l, p := Level(x[i*n : min(len(x), (i+1)*n)])
		lufs, peak = lufs+l/float64(parts), peak+p/float64(parts)
	}
	return lufs, peak
}

// Own is what a synth has of its own for the envelope's options, in seconds, where the
// language gives it another than Sonic Pi's own 0, 0, 0 and 1 (language/names.txt).
var Own = map[string]map[string]float64{
	"tb303":           {"attack": 0.01},
	"growl":           {"attack": 0.1},
	"prophet":         {"attack": 0.01},
	"organ_tonewheel": {"attack": 0.01, "release": 0.01, "sustain": 1},
}

// Level is the loudest 400 ms of a sound at 48000 frames a second, in LUFS (ITU-R
// BS.1770), and its peak.
func Level(x [][2]float32) (lufs, peak float64) {
	const win, hop = 19200, 4800
	sum := make([]float64, len(x)/hop+1) // of each hop
	for side := range 2 {
		y := make([]float64, len(x))
		for i, f := range x {
			y[i] = float64(f[side])
			peak = max(peak, math.Abs(y[i]))
		}
		for _, c := range [2][5]float64{ // the standard's two K-weighting filters
			{1.53512485958697, -2.69169618940638, 1.19839281085285, -1.69065929318241, 0.73248077421585},
			{1, -2, 1, -1.99004745483398, 0.99007225036621},
		} {
			var x1, x2, y1, y2 float64
			for i, v := range y {
				o := c[0]*v + c[1]*x1 + c[2]*x2 - c[3]*y1 - c[4]*y2
				x2, x1, y2, y1 = x1, v, y1, o
				y[i] = o
			}
		}
		for i, v := range y {
			sum[i/hop] += v * v
		}
	}
	lufs = math.Inf(-1)
	for i := 0; (i+win/hop)*hop <= len(x); i++ {
		var p float64
		for _, s := range sum[i : i+win/hop] {
			p += s
		}
		lufs = max(lufs, -0.691+10*math.Log10(p/win+1e-300))
	}
	return lufs, peak
}
