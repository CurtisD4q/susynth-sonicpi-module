package voices

import "math"

// Control changes a sound that is already playing, the way Sonic Pi's
// control does. A NaN value leaves that setting alone; a slide is how long,
// in seconds, the change takes (a negative slide keeps the voice's own).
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

// glide moves a value to a target in a straight line over a number of frames.
type glide struct {
	cur, to, step float64
	n             int
}

func (g *glide) set(to float64, frames int) {
	if frames <= 0 {
		g.cur, g.to, g.n = to, to, 0
		return
	}
	g.to, g.n, g.step = to, frames, (to-g.cur)/float64(frames)
}

func (g *glide) next() float64 {
	if g.n > 0 {
		g.cur += g.step
		if g.n--; g.n == 0 {
			g.cur = g.to
		}
	}
	return g.cur
}

func (g *glide) moving() bool { return g.n > 0 }

// controlled is the state of a voice that control has touched: its note and
// cutoff (as a MIDI note), each able to glide, and the slide times each change
// takes unless the control says otherwise. Its level and pan slide by themselves
// (Voice.amp and pan), and go to a value without a slide over a control block.
type controlled struct {
	note, cutoff glide
	filter       bool       // control has moved the cutoff
	slide        [4]float64 // note, amp, pan, cutoff (seconds)
}

type pendingCtl struct {
	wait int
	c    Control
}

// Control schedules a change wait frames from now (counted the way Next
// counts them, so before the voice starts the change waits with it). Its level and pan
// change with the next control block, and go to their new values over the one after.
func (v *Voice) Control(c Control, wait int) {
	if wait < 0 {
		wait = 0
	}
	v.pend = append(v.pend, pendingCtl{wait, c})
}

// SetSlides sets the slide times a voice starts with (note_slide: and so on
// on play), used by later controls that don't give their own.
func (v *Voice) SetSlides(note, amp, pan, cutoff float64) {
	v.initCtl()
	v.ctl.slide = [4]float64{note, amp, pan, cutoff}
}

func (v *Voice) initCtl() {
	if v.ctl != nil {
		return
	}
	c := &controlled{}
	c.note.cur = 69 + 12*math.Log2(math.Max(v.freq, 1e-9)/440)
	if v.nat.cur != nil {
		c.cutoff.cur = v.nat.cur()
	}
	v.ctl = c
}

func (v *Voice) applyCtl(c Control) {
	if c.Kill {
		v.Kill()
		return
	}
	v.initCtl()
	k := v.ctl
	frames := func(s float64, i int) int {
		if s < 0 {
			s = k.slide[i]
		} else {
			k.slide[i] = s
		}
		return int(s * v.sr)
	}
	if !math.IsNaN(c.Note) {
		k.note.set(c.Note, frames(c.NoteSlide, 0))
	} else if c.NoteSlide >= 0 {
		k.slide[0] = c.NoteSlide
	}
	if !math.IsNaN(c.Amp) {
		v.amp.move(ampOf(c.Amp), float64(frames(c.AmpSlide, 1))/blockLen, 1, 0)
	}
	if !math.IsNaN(c.Pan) {
		v.pan.move(math.Max(-1, math.Min(1, c.Pan)), float64(frames(c.PanSlide, 2))/blockLen, 1, 0)
	}
	if !math.IsNaN(c.Cutoff) && v.nat.cut != nil {
		k.filter = true
		k.cutoff.set(math.Max(0, math.Min(c.Cutoff, 130)), frames(c.CutoffSlide, 3))
	}
	v.ctlUpdate(true)
}

// ctlUpdate moves the glides on one frame and sets the voice from them.
func (v *Voice) ctlUpdate(force bool) {
	k := v.ctl
	if force || k.note.moving() {
		v.freq = 440 * math.Pow(2, (k.note.next()-69)/12)
	}
	if k.filter && (force || k.cutoff.moving()) {
		v.nat.cut(k.cutoff.next())
	}
}

// stepCtl runs pending controls and glides for the frame about to play.
func (v *Voice) stepCtl() {
	if len(v.pend) > 0 {
		keep := v.pend[:0]
		for _, p := range v.pend {
			if p.wait <= 0 {
				v.applyCtl(p.c)
			} else {
				p.wait--
				keep = append(keep, p)
			}
		}
		v.pend = keep
	}
	if v.ctl != nil {
		v.ctlUpdate(false)
	}
}
