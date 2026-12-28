package voices

import (
	"math"

	"github.com/CurtisD4q/susynth/kit/lang"
)

// Control changes a sound that is already playing, the way Sonic Pi's
// control does. A NaN value leaves that setting alone; a slide is how long,
// in seconds, the change takes (a negative slide keeps the voice's own).
// Set has the options that are not here, by their names.
type Control struct {
	Note, Amp, Pan, Cutoff                     float64 // Cutoff is a MIDI note
	NoteSlide, AmpSlide, PanSlide, CutoffSlide float64
	Kill                                       bool
}

// NoControl is a Control that changes nothing; set the fields you want.
func NoControl() Control {
	n := math.NaN()
	return Control{Note: n, Amp: n, Pan: n, Cutoff: n,
		NoteSlide: -1, AmpSlide: -1, PanSlide: -1, CutoffSlide: -1}
}

// options are a Control's by Sonic Pi's names.
func (c Control) options() map[string]float64 {
	opt := map[string]float64{}
	for _, x := range []struct {
		name      string
		to, slide float64
	}{{"note", c.Note, c.NoteSlide}, {"amp", c.Amp, c.AmpSlide}, {"pan", c.Pan, c.PanSlide}, {"cutoff", c.Cutoff, c.CutoffSlide}} {
		if x.slide >= 0 {
			opt[x.name+"_slide"] = x.slide
		}
		if !math.IsNaN(x.to) {
			opt[x.name] = x.to
		}
	}
	return opt
}

// optionsOf are those of a change that a language gives.
func optionsOf(options []lang.Option) (opt map[string]float64, kill bool) {
	opt = make(map[string]float64, len(options))
	for _, o := range options {
		if o.Name == "kill" {
			kill = kill || o.Value != 0
			continue
		}
		opt[o.Name] = o.Value
	}
	return opt, kill
}

type pendingCtl struct {
	wait int
	opt  map[string]float64
	kill bool
}

// Control schedules a change wait frames from now (counted the way Next
// counts them, so before the voice starts the change waits with it). An option goes to its
// new value from the next control block on; one that sets how loud it is, over that block and not at once.
func (v *Voice) Control(c Control, wait int) {
	v.pend = append(v.pend, pendingCtl{max(0, wait), c.options(), c.Kill})
}

// Change has options of the note go on from the next frame as a language says them: any that its design in Sonic Pi reads
// as it sounds, each with _slide (in seconds), _slide_shape and _slide_curve. One that the synth has not, or that is
// read only as the note starts, is passed over.
func (v *Voice) Change(options []lang.Option) {
	opt, kill := optionsOf(options)
	v.apply(opt, kill)
}

// SetSlides sets the slide times a voice starts with (note_slide: and so on
// on play), used by later controls that don't give their own.
func (v *Voice) SetSlides(note, amp, pan, cutoff float64) {
	for i, name := range []string{"note", "amp", "pan", "cutoff"} {
		v.opt[name+"_slide"] = [4]float64{note, amp, pan, cutoff}[i]
	}
	for _, l := range v.lives {
		l.Slid = v.opt[l.Name+"_slide"]
	}
}

func (v *Voice) apply(opt map[string]float64, kill bool) {
	if kill {
		v.Kill()
		return
	}
	changed := make(map[string]float64, len(opt))
	for k, x := range opt {
		if x, ok := plainly(k, x); ok {
			if k == "cutoff" {
				x = clamp(x, 0, 130)
			}
			changed[k], v.opt[k] = x, x
		}
	}
	wired(v.synth, v.opt)
	if x, ok := v.opt[secondWidth]; ok {
		changed[secondWidth] = x
	}
	for _, l := range v.lives {
		l.Change(changed, v.opt, v.sr/blockLen)
	}
}

// due does what is scheduled for the frame about to play.
func (v *Voice) due() {
	keep := v.pend[:0]
	for _, p := range v.pend {
		if p.wait <= 0 {
			v.apply(p.opt, p.kill)
		} else {
			p.wait--
			keep = append(keep, p)
		}
	}
	v.pend = keep
}
