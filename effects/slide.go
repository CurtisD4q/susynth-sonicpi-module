package effects

import (
	"math"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// slid are the options that slide in each of Sonic Pi's effects as it sounds. (amp, mix, pre_amp and pre_mix do in all, and
// are what is round an effect.) All others are at once what they are changed to.
var slid = map[string]string{
	"autotuner": "note formant_ratio", "band_eq": "freq res db", "bitcrusher": "sample_rate bits cutoff",
	"bpf": "centre res", "nbpf": "centre res", "rbpf": "centre res", "nrbpf": "centre res",
	"compressor": "threshold clamp_time slope_above slope_below relax_time", "distortion": "distort", "echo": "phase decay",
	"eq":      "low_shelf low_shelf_note low_shelf_slope low low_note low_q mid mid_note mid_q high high_note high_q high_shelf high_shelf_note high_shelf_slope",
	"flanger": "phase pulse_width delay depth feedback decay", "gverb": "spread damp pre_damp dry amp",
	"hpf": "cutoff", "lpf": "cutoff", "nhpf": "cutoff", "nlpf": "cutoff", "rhpf": "cutoff res", "rlpf": "cutoff res", "nrhpf": "cutoff res", "nrlpf": "cutoff res",
	"ixi_techno": "phase cutoff_min cutoff_max res", "krush": "gain cutoff res", "mono": "pan", "pan": "pan", "normaliser": "level",
	"octaver":   "super_amp sub_amp subsub_amp",
	"panslicer": "phase pan_min pan_max pulse_width smooth smooth_up smooth_down probability prob_pos",
	"ping_pong": "phase feedback", "pitch_shift": "pitch pitch_dis time_dis", "reverb": "mix room damp", "ring_mod": "freq mod_amp",
	"slicer": "phase amp_min amp_max pulse_width smooth smooth_up smooth_down probability prob_pos",
	"tanh":   "krunch", "tremolo": "phase pulse_width depth", "whammy": "transpose pre_amp",
	"wobble": "phase cutoff_min cutoff_max res pulse_width smooth smooth_up smooth_down probability prob_pos",
}

// byBlocks are the effects, and the options of one, that are heard once for each control block. In the others what an option makes goes to
// its next value over the block.
var byBlocks = map[string]bool{"autotuner": true, "compressor": true, "flanger": true, "ixi_techno": true, "panslicer": true,
	"pitch_shift": true, "ring_mod freq": true, "slicer": true, "tremolo": true, "whammy": true, "wobble": true}

// asThe is what is made of an option before it slides, and what that is as the option again: a shape that is not straight goes
// another way there.
func asThe(effect, option string) (as, back func(float64) float64) {
	switch {
	case option == "res" && effect != "nrhpf":
		f := func(x float64) float64 { return 1 - x }
		return f, f
	case option == "transpose":
		return func(x float64) float64 { return math.Pow(2, clamp(x, -120, 120)/12) },
			func(x float64) float64 { return 12 * math.Log2(math.Max(x, 1e-6)) }
	case option == "prob_pos":
		return func(x float64) float64 { return 2*x - 1 }, func(x float64) float64 { return (x + 1) / 2 }
	}
	return nil, func(x float64) float64 { return x }
}

// slider has an effect's options slide.
type slider struct {
	mem    *share // its part of what all effects may hold (limits.go)
	at     int    // frames of the control block that are done
	slides []*sliding
	said   map[string]float64 // the options' slides, their shapes and curves
	now    map[string]float64 // what is set, kept so as not to make one each time
	set    func(map[string]float64)
}

// Skip has the options that slide be where they are so many frames on.
func (s *slider) Skip(frames int) {
	if len(s.slides) == 0 {
		return
	}
	for range frames / krBlock {
		for _, l := range s.slides {
			l.from, l.to = l.to, l.Next()
		}
	}
	clear(s.now)
	for _, l := range s.slides {
		s.now[l.Name] = l.back(l.to)
	}
	s.set(s.now)
}

func (s *slider) holding(m *share) { s.mem = m }

type sliding struct {
	ugens.Slide
	back     func(float64) float64
	from, to float64 // over this control block
	over     bool    // the two are not the same
	whole    bool    // it is another at once for each block
}

// Slider is an effect whose options go to other values as it sounds, as Sonic Pi's do: each with _slide (in seconds),
// _slide_shape and _slide_curve beside it, or said before.
type Slider interface {
	FX
	Change(options []lang.Option)
}

// ofSlide is whether a name is of how an option slides.
func ofSlide(name string) bool {
	return strings.HasSuffix(name, "_slide") || strings.HasSuffix(name, "_slide_shape") || strings.HasSuffix(name, "_slide_curve")
}

// first takes the slides that the effect is made with.
func (s *slider) first(o map[string]float64) {
	for k, x := range o {
		if ofSlide(k) && !math.IsNaN(x) && !math.IsInf(x, 0) {
			if s.said == nil {
				s.said = map[string]float64{}
			}
			s.said[k] = x
		}
	}
}

// change has the options of effect go on. now is what an option is, and set sets some.
func (s *slider) change(effect string, sr float64, options []lang.Option, now func(string) (float64, bool), set func(map[string]float64)) {
	names := strings.Fields(slid[effect])
	s.set = set
	if s.slides == nil {
		s.now = map[string]float64{}
		if s.said == nil {
			s.said = map[string]float64{}
		}
		for _, k := range names {
			as, back := asThe(effect, k)
			one := &sliding{back: back, whole: byBlocks[effect+" "+k]}
			one.Name, one.As, one.Slid = k, as, s.said[k+"_slide"]
			s.slides = append(s.slides, one)
		}
	}
	for _, l := range s.slides {
		if l.Still() && l.to == l.Level { // Set can have had it be another since
			x, _ := now(l.Name)
			if l.As != nil {
				x = l.As(x)
			}
			if float32(x) != float32(l.Level) {
				l.Put(x)
				l.to = x
			}
		}
	}
	changed, once := map[string]float64{}, map[string]float64{}
	for _, o := range options {
		x := o.Value
		if math.IsNaN(x) || math.IsInf(x, 0) {
			continue
		}
		x = clamp(x, -mostOption, mostOption)
		if _, has := now(o.Name); ofSlide(o.Name) {
			s.said[o.Name] = x
		} else if has {
			changed[o.Name], once[o.Name] = x, x
		}
	}
	for _, l := range s.slides {
		l.Change(changed, s.said, sr/krBlock)
		delete(once, l.Name)
	}
	if len(once) > 0 {
		set(once)
	}
}

// process has an effect make a block of sound, by run, with its options set on the way where they slide.
func (s *slider) process(effect string, out, in []float32, set func(map[string]float64), run func(out, in []float32)) {
	frames := len(in) / 2
	for i := 0; i < frames; {
		if s.at == 0 {
			for _, l := range s.slides {
				l.from, l.to = l.to, l.Next()
				l.over = l.from != l.to
			}
		}
		moves, still := false, true
		for _, l := range s.slides {
			moves = moves || l.over
			still = still && !l.over && l.Still()
		}
		if still { // nothing slides: the rest of it is made in one
			n := frames - i
			run(out[2*i:2*(i+n)], in[2*i:2*(i+n)])
			s.at = (s.at + n) % krBlock
			return
		}
		n := min(krBlock-s.at, frames-i)
		if moves {
			const step = 4
			whole := byBlocks[effect]
			if !whole {
				n = min(n, step-s.at%step)
			}
			part := (float64(s.at/step*step) + step/2) / krBlock
			clear(s.now)
			for _, l := range s.slides {
				if l.over && (whole || l.whole || s.at >= krBlock-step) {
					s.now[l.Name] = l.back(l.to)
				} else if l.over {
					s.now[l.Name] = l.back(l.from + (l.to-l.from)*part)
				}
			}
			if s.at == 0 || !whole {
				set(s.now)
			}
		}
		run(out[2*i:2*(i+n)], in[2*i:2*(i+n)])
		i, s.at = i+n, (s.at+n)%krBlock
	}
}
