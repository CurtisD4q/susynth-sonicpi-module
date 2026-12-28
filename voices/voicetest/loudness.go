package voicetest

import (
	"maps"
	"math"
	"slices"
	"strings"
)

// LoudNotes are the notes that a synth's loudness is measured at: C3, C4 and C5.
var LoudNotes = []float64{48, 60, 72}

// A Kind is a way to play a synth that its loudness is measured in.
type Kind struct {
	Name    string
	Release float64            // 0: what the synth has of its own (Own)
	Opt     map[string]float64 // what else is said
}

// Kinds are a plain note, and short ones, in which how a wave begins is most of what is heard: a filter that is all but
// shut lets through how far it leans.
var Kinds = []Kind{
	{Name: "plain"},
	{Name: "short", Release: 0.1},
	{Name: "shorter", Release: 0.05},
	{Name: "low", Release: 0.1, Opt: map[string]float64{"cutoff": 30}},
	{Name: "narrow", Release: 0.05, Opt: map[string]float64{"pulse_width": 0.05}},
}

// Times is how many notes of a synth of that kind its level is the mean of, as some synths have chance in them, and
// Apart how many frames there are from one to the next.
func (k Kind) Times(synth string) int {
	switch {
	case synth == "pluck" || synth == "dark_ambience" || synth == "hollow" || k.Release != 0 && strings.HasSuffix(synth, "noise"):
		return 40 // one of them is some dB louder than the next
	case synth == "prophet" && k.Release != 0:
		return 16
	}
	return 4
}

func (k Kind) Apart() int {
	if k.Release == 0 {
		return 2 * Rate
	}
	return Rate / 2
}

// For says whether a synth is measured so: only some have a pulse to be narrow, or a filter to be shut.
func (k Kind) For(synth string) bool {
	switch k.Name {
	case "narrow":
		return slices.Contains([]string{"pulse", "dpulse", "mod_pulse", "subpulse"}, synth)
	case "low":
		return !slices.Contains([]string{"beep", "sine", "dull_bell", "pretty_bell", "piano", "pluck", "chipbass", "chiplead", "chipnoise", "organ_tonewheel", "growl"}, synth)
	}
	return k.Release == 0 || synth != "growl" // which is silent for longer than a short note
}

// Most is how many dB a synth's level may be from Sonic Pi's. Noise through a filter that is all but shut is louder one time than another.
func (k Kind) Most(synth string) float64 {
	if k.Name == "low" && (strings.HasSuffix(synth, "noise") || synth == "hollow" || synth == "dark_ambience") {
		return 2
	}
	return 1
}

// Mended says that this module is to differ from Sonic Pi there: its bass_highend lets a burst through (voices/designs.go).
func (k Kind) Mended(synth string) bool { return synth == "bass_highend" && k.Name == "low" }

// Of are the options of a synth's notes of that kind.
func (k Kind) Of(synth string) map[string]float64 {
	if k.Release == 0 {
		return Own[synth]
	}
	o := map[string]float64{"attack": 0, "sustain": 0, "release": k.Release}
	maps.Copy(o, k.Opt)
	return o
}

// Play plays a synth's notes of that kind.
func (k Kind) Play(synth string, note float64) ([][2]float32, error) {
	times, apart := k.Times(synth), k.Apart()
	own := k.Of(synth)
	x := make([][2]float32, times*apart)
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
		for j := i * apart; j < (i+1)*apart && !s.Done(); j++ {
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
