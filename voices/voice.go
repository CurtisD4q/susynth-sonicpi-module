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
	"math"
	"strings"
)

// RunLevel is what all that a run plays comes to in Sonic Pi before its main mixer: each
// run has a mixer of its own, with amp 0.3 (job_mixer in lang/sound.rb). A Voice does not
// have it. It is for whoever adds the voices and samples of a run up, and comes after the
// run's effects, as those that depend on how loud a sound is (distortion, compressor)
// have it at its full level in Sonic Pi. What is over 1 by then is the limiter's to turn down.
const RunLevel = 0.3

// Params are what a note is played with.
type Params struct {
	Note float64 // a MIDI note number, which may be between two
	Amp  float64 // 1 is as it is
	Pan  float64 // -1..1

	Attack, Decay float64 // seconds: the gate holds attack, decay and sustain
	Release       float64 // seconds; 0 is 80 ms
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
	sr     float64
	delay  int
	t      int
	gl, gr float32
	freq   float64
	rng    uint32
	env    Envelope

	killed    bool
	killStart int
	done      bool
	// dc takes a steady offset out of the synth's own sound, before its
	// envelope: some synths lean to one side (pulses not half and half, a
	// noise burst that does not average to nothing), which takes headroom
	// and pushes the limiter. Taken out before the envelope, nothing trails
	// after the note ends.
	dc [2]dcBlock

	stereo bool
	right  float32 // the right channel of the current stereo frame

	// control (control.go): nil until a control touches the voice
	amp0, pan0 float64
	ctl        *controlled
	pend       []pendingCtl

	nat    *native // designs.go: one of Sonic Pi's designs, ported as it is
	sweep  *sweep  // sweep.go: what moves the note of a mod_ synth (nil: nothing)
	envNow float64 // the amplitude envelope now, for a design that uses it inside
	lvl    float32 // this synth's level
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
	g := ampOf(p.Amp)
	pan := math.Max(-1, math.Min(1, p.Pan))
	ang := (pan + 1) * math.Pi / 4
	v.gl = float32(g * math.Cos(ang))
	v.gr = float32(g * math.Sin(ang))
	v.amp0, v.pan0 = g, pan
	v.freq = 440 * math.Pow(2, (p.Note-69)/12)
	o := func(k string, d float64) float64 {
		if x, ok := p.Opt[k]; ok {
			return x
		}
		return d
	}
	if strings.HasPrefix(name, "mod_") {
		v.sweep = newSweep(o)
	}
	v.nat = design(v, o)
	v.stereo = v.nat.lr != nil
	rel := 0.08
	if p.Release > 0 {
		rel = p.Release
	}
	// the gate holds attack + decay + sustain; sustain is what is left
	sus := math.Max(0, float64(gate)/v.sr-math.Max(p.Attack, minAttack)-p.Decay)
	v.env = NewEnvelope(v.sr, EnvTimes{Attack: p.Attack, Decay: p.Decay, Sustain: sus, Release: rel,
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
	if v.pend != nil || v.ctl != nil {
		v.stepCtl()
	}
	if v.delay > 0 {
		v.delay--
		return 0, 0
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
	return s * v.gl, r * v.gr
}

func (v *Voice) tone() float32 {
	if v.sweep == nil {
		return v.toneBody()
	}
	base := v.freq
	v.freq = base * math.Pow(2, v.sweep.semis(float64(v.t)/v.sr)/12)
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
		v.right = float32(v.dc[1].run(r)) * env
		return float32(v.dc[0].run(l)) * env
	}
	return float32(v.dc[0].run(v.nat.next())) * env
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
