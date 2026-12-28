package voices

import (
	"math"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// live is an option of a synth that can be changed as the note sounds. It has a value for each control block, and goes
// to a new one over its slide, by the sums of Sonic Pi's varlag (ugens.Slide).
type live struct {
	ugens.Slide
	now, was float64 // its value for this control block, and for the one before
	v        *Voice
}

// at is the value on this frame, for a level: it goes to the block's over the block.
func (l *live) at() float64 { return l.was + (l.now-l.was)*float64(l.v.t%blockLen)/blockLen }

// jump is an option that can be changed as the note sounds, and does not slide: its design has no slide for it.
func (v *Voice) jump(name string, d float64) *live {
	l := v.live(name, d)
	l.Jumps = true
	return l
}

// chipHz is the frequency of a chip synth, whose note goes in steps of note_resolution:, down to the one below it. 0 is no steps.
func (v *Voice) chipHz(resolution float64) func() float64 {
	step := v.jump("note_resolution", resolution)
	at, by, hz := math.NaN(), 0.0, 0.0
	return func() float64 {
		if v.note.now != at || step.now != by {
			at, by = v.note.now, step.now
			hz = v.freq
			if q := float32(by); q > 0 {
				hz = midicps(float64(float32(math.Floor(float64(float32(at)/q))) * q))
			}
		}
		return hz
	}
}

// interval is an option in semitones, as the ratio it comes to now.
func (v *Voice) interval(name string, d float64) func() float64 {
	l := v.live(name, d)
	at, ratio := math.NaN(), 1.0
	return func() float64 {
		if l.now != at {
			at, ratio = l.now, math.Pow(2, l.now/12)
		}
		return ratio
	}
}

// jumpsTo are the synths whose note does not slide: it is another at once.
var jumpsTo = map[string]bool{"piano": true, "pluck": true}

// slidInHz are the synths whose designs make their note, and their cutoff, a frequency before it slides.
var slidInHz = map[string]bool{"bass_foundation": true, "bass_highend": true, "organ_tonewheel": true, "rodeo": true, "winwood_lead": true}

// live is an option by Sonic Pi's name, and what it is where the note does not say. res: is made the
// filter's rq before it slides, as in the designs, and so it is what now is.
func (v *Voice) live(name string, d float64) *live {
	l := &live{Slide: ugens.NewSlide(name, d, v.opt), v: v}
	switch {
	case v.inHz && (name == "note" || name == "cutoff"):
		l.As = midicps
	case name == "res":
		l.As = func(res float64) float64 { return 1 - clamp(res, 0, 1) }
	}
	if l.As != nil {
		l.Level = l.As(l.Level)
		l.Asked = l.Level
	}
	l.now, l.was = l.Level, l.Level
	v.lives = append(v.lives, l)
	return l
}

// wired has the options of a slide as a synth's own design reads them, where that is not as in the others. opt is all
// that has been said of the note.
func wired(synth string, opt map[string]float64) {
	first := func(name string, x float64) {
		if _, ok := opt[name]; !ok {
			opt[name] = x
		}
	}
	switch synth {
	case "chipnoise":
		first("amp_slide_shape", 0) // at once, unless a shape is said
	case "rodeo":
		first("cutoff_slide_curve", 1)
	case "mod_dsaw":
		first("mod_phase_slide_curve", 5)
		opt["mod_range_slide_shape"] = 1 // straight, whatever is said
	case "dpulse":
		// The second wave's width is the first's, with the first's slide, where nothing else is said. A shape or a
		// curve of its own is not heard: what the design takes in its place is the width, which as a shape is 0, at once.
		first("pulse_width", 0.5)
		width, own := opt["dpulse_width"]
		if !own || width == -1 {
			width = opt["pulse_width"]
		}
		opt[secondWidth] = width
		for _, x := range []string{"_slide", "_slide_shape", "_slide_curve"} {
			said, own := opt["dpulse_width"+x]
			switch {
			case !own || said == -1:
				if said, own = opt["pulse_width"+x]; !own {
					delete(opt, secondWidth+x)
					continue
				}
			case x != "_slide":
				said = width
			}
			opt[secondWidth+x] = said
		}
	}
}

// secondWidth is the width that dpulse's second wave has, which is no option's name.
const secondWidth = "the second width"

// cutoffHolder is a synth's cutoff:, a MIDI note, as a frequency.
type cutoffHolder struct {
	*live
	at, cps float64 // the last note worked out, and its frequency
}

func (v *Voice) cutoff(d float64) *cutoffHolder { return &cutoffHolder{live: v.live("cutoff", d)} }

// hz is asked every sample, and the cutoff seldom moves: the frequency is
// worked out again only when it has.
func (c *cutoffHolder) hz() float64 {
	if c.As != nil {
		return c.now
	}
	if c.now != c.at || c.cps == 0 {
		c.at, c.cps = c.now, midicps(c.now)
	}
	return c.cps
}

// plainly is an option of a change as a synth or a sample takes it: only what is a number, and no more of it
// than there is a sound for.
func plainly(name string, x float64) (float64, bool) {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0, false
	}
	switch {
	case name == "amp":
		x = ampOf(x)
	case name == "pan":
		x = clamp(x, -1, 1)
	case strings.HasSuffix(name, "_slide"):
		x = clamp(x, 0, 1e7)
	case name == "note", name == "range", name == "mod_range", strings.Contains(name, "detune"), strings.HasPrefix(name, "cutoff"):
		x = clamp(x, -200, 200) // semitones
	case name == "rq":
		x = clamp(x, 0, 10)
	default:
		x = clamp(x, -1e6, 1e6)
	}
	return x, true
}
