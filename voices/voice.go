// Package voices makes the sound of Sonic Pi's synths. A Voice is one note:
// New starts it, Next gives its sound a frame at a time.
//
// It has the synths whose sources have a clear licence (Names): the rest are
// not here, and New says of one that it does not exist. What each one follows is
// in this repository's THIRD-PARTY.md. Their code came from susynth-sonicpi, the
// older program, and testdata/sound.txt has the sums of what they gave there.
package voices

import (
	"fmt"
	"maps"
	"math"
	"strings"
)

// Params are what a note is played with.
type Params struct {
	Note float64 // a MIDI note number, which may be between two
	Amp  float64 // 1 is as it is
	Pan  float64 // -1..1

	Attack, Decay float64 // seconds: the gate holds attack, decay and sustain
	Release       float64 // seconds
	// AttackLevel, DecayLevel and SustainLevel are the envelope's levels;
	// 0 means the default (see EnvTimes).
	AttackLevel, DecayLevel, SustainLevel float64
	// EnvShape and EnvCurve are the envelope's SuperCollider shape (Shape).
	EnvShape int
	EnvCurve float64

	// Opt has the synth's other options by Sonic Pi's names for them, their
	// times in seconds; one that is not there is as the synth has it.
	Opt map[string]float64
}

// Voice is one sounding note. Create with New; read with Next.
type Voice struct {
	sr    float64
	delay int
	t     int
	freq  float64
	rng   uint32
	env   Envelope

	killed    bool
	killStart int
	done      bool

	stereo bool
	right  float32 // the right channel of the current stereo frame

	// control (control.go): nil until a control touches the voice
	amp, pan *live     // each a value for each control block, as all that can be changed
	side     [2]moving // the gains of the two sides, which go to theirs over the block
	pend     []pendingCtl

	nat    *native // designs.go: one of Sonic Pi's designs, ported as it is
	sweep  *sweep  // sweep.go: what moves the note of a mod_ synth (nil: nothing)
	up     float64 // and how far it has it now, as a ratio
	note   *live   // a MIDI note, or a frequency (inHz)
	inHz   bool
	synth  string
	opt    map[string]float64 // all that has been said of the note
	lives  []*live            // what can be changed as it sounds
	panNow float64            // pan: now, for a design that pans by itself
	envNow float64            // the amplitude envelope now, for a design that uses it inside
}

// New starts a note on the Sonic Pi synth called name. delay is the number of
// frames before it sounds; gate is how long it is held, in frames. seed is what
// its noise is made from: the same seed gives the same sound.
func New(name string, sr, delay, gate int, p Params, seed uint32) (*Voice, error) {
	design, ok := synths[name]
	if !ok {
		return nil, fmt.Errorf("the synth :%s does not exist", name)
	}
	v := &Voice{sr: float64(sr), delay: delay, rng: seed*2654435761 + 12345}
	v.synth, v.inHz, v.opt = name, slidInHz[name], maps.Clone(p.Opt)
	if v.opt == nil {
		v.opt = map[string]float64{}
	}
	v.opt["note"], v.opt["amp"], v.opt["pan"] = p.Note, ampOf(p.Amp), clamp(p.Pan, -1, 1)
	wired(name, v.opt)
	v.note, v.amp, v.pan = v.live("note", 60), v.live("amp", 1), v.live("pan", 0)
	v.freq, v.note.Jumps = midicps(p.Note), jumpsTo[name]
	o := func(k string, d float64) float64 {
		if x, ok := p.Opt[k]; ok {
			return x
		}
		return d
	}
	if strings.HasPrefix(name, "mod_") {
		v.sweep = newSweep(v, o)
	}
	v.nat = design(v, o)
	v.stereo = v.nat.lr != nil
	// the gate holds attack + decay + sustain; sustain is what is left
	sus := math.Max(0, float64(gate)/v.sr-p.Attack-p.Decay)
	v.env = NewEnvelope(v.sr, EnvTimes{Attack: p.Attack, Decay: p.Decay, Sustain: sus, Release: p.Release,
		AttackLevel: p.AttackLevel, DecayLevel: p.DecayLevel, SustainLevel: p.SustainLevel,
		Shape: p.EnvShape, Curve: p.EnvCurve})
	return v, nil
}

// SetDelay sets the frames before the voice starts within its first
// block: a voice made ahead of time is told when it is put to work.
func (v *Voice) SetDelay(frames int) { v.delay = max(0, frames) }

func (v *Voice) noise() float32 {
	v.rng ^= v.rng << 13
	v.rng ^= v.rng >> 17
	v.rng ^= v.rng << 5
	return float32(v.rng)/float32(math.MaxUint32)*2 - 1
}

// Kill fades the voice out over a few milliseconds.
func (v *Voice) Kill() {
	if !v.killed {
		v.killed = true
		v.killStart = v.t
	}
}

// Done reports that the voice has finished and can be dropped.
func (v *Voice) Done() bool { return v.done }

// Next returns the next stereo frame.
func (v *Voice) Next() (float32, float32) {
	if len(v.pend) > 0 {
		v.due()
	}
	if v.delay > 0 {
		v.delay--
		return 0, 0
	}
	if v.t%blockLen == 0 {
		for _, l := range v.lives {
			l.was, l.now = l.now, l.Next()
		}
		if v.freq = v.note.now; !v.inHz {
			v.freq = midicps(v.note.now)
		}
		v.pans()
	}
	s := v.tone()
	v.t++
	r := s
	if v.stereo { // pan works as balance
		r = v.right
	}
	if v.killed {
		fade := 1 - float32(v.t-v.killStart)/(0.005*float32(v.sr))
		if fade <= 0 {
			v.done = true
			return 0, 0
		}
		s *= fade
		r *= fade
	}
	return s * float32(v.side[0].next()), r * float32(v.side[1].next())
}

// pans sets the sides' gains for the next control block, by Pan2 and Balance2: equal power, in 2048 steps.
func (v *Voice) pans() {
	g, pan := v.amp.now, v.pan.now
	if v.nat.pans {
		v.panNow, pan = pan, 0
	}
	p := clamp(math.Floor(1024*pan+1024.5), 0, 2048) / 2048 * math.Pi / 2
	v.side[0].set(g * math.Cos(p))
	v.side[1].set(g * math.Sin(p))
}

func (v *Voice) tone() float32 {
	if v.sweep == nil {
		return v.toneBody()
	}
	base := v.freq
	if v.t%blockLen == 0 {
		v.up = math.Pow(2, v.sweep.next()/12)
	}
	v.freq = base * v.up
	s := v.toneBody()
	v.freq = base
	return s
}

func (v *Voice) toneBody() float32 {
	if v.env.Done() {
		v.done = true
		return 0
	}
	env := v.env.Next()
	v.envNow = float64(env)
	if v.nat.own {
		env = 1
	}
	if v.nat.lr != nil {
		l, r := v.nat.lr()
		v.right = float32(r) * env
		return float32(l) * env
	}
	return float32(v.nat.next()) * env
}

// Skip has the voice be so many frames on, to the nearest control block, without making them: what is said of it
// (its options, as they slide), its envelope and what moves its note go on. What a design has besides, the envelope
// of its filter, say, goes on from where it was. It reports whether the voice sounds yet.
func (v *Voice) Skip(frames int) (more bool) {
	n := min(v.delay, frames)
	v.delay -= n
	for range (frames - n + blockLen/2) / blockLen {
		for _, l := range v.lives {
			l.was, l.now = l.now, l.Next()
		}
		if v.sweep != nil {
			v.sweep.next()
		}
		for range blockLen {
			v.env.Next()
		}
		if v.t += blockLen; v.env.Done() || v.killed {
			v.done = true
			break
		}
	}
	return !v.done
}

// maxAmp is the most amp a sound is given. amp is not capped at a level a
// player might want: louder goes on into the limiter, as in Sonic Pi. This
// only keeps a mistyped number (amp: 1e9) from becoming a burst of noise.
const maxAmp = 100

// ampOf is amp as a voice uses it: nothing below zero, no NaN, at most
// maxAmp.
func ampOf(a float64) float64 {
	if math.IsNaN(a) || a < 0 {
		return 0
	}
	return math.Min(a, maxAmp)
}
