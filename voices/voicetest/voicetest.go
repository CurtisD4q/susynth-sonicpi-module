// Package voicetest has the notes the synths are held to: many of each, with
// its options and control changes picked by a fixed throw of dice, so that they
// are the same every time. The tests of voices play them here, and ./older has
// the older program play the same ones.
package voicetest

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

const (
	Rate = 48000
	// Notes is how many notes of each synth are played.
	Notes = 40
	// most is the longest a note is listened to, in frames.
	most = 3 * Rate
)

// Note is one note, and what control does to it as it sounds.
type Note struct {
	Synth       string
	Delay, Gate int // frames
	Seed        uint32
	Params      voices.Params
	Slides      *[4]float64 // note, amp, pan, cutoff
	Changes     []Change
}

// Change is what control asks for, At frames in.
type Change struct {
	voices.Control
	At int
}

// Sound is a note as it sounds.
type Sound interface {
	Next() (float32, float32)
	Done() bool
}

type option struct {
	name   string
	lo, hi float64
}

// of are each synth's own options and what they are picked from.
var of = map[string][]option{
	"tb303": {{"cutoff_min", 20, 80}, {"wave", 0, 2.99}, {"cutoff_attack", 0, 0.5}, {"cutoff_decay", 0, 0.5},
		{"cutoff_sustain", 0, 0.5}, {"cutoff_release", 0, 0.5}, {"cutoff_attack_level", 0, 1}, {"cutoff_decay_level", 0, 1},
		{"cutoff_sustain_level", 0, 1}, {"cutoff_env_curve", -7, 7}},
	"zawa": {{"phase", 0.05, 2}, {"wave", 0, 3.99}, {"range", 0, 48}, {"disable_wave", 0, 1.99}, {"invert_wave", 0, 1.99},
		{"phase_offset", 0, 1}},
	"hollow":        {{"noise", 1, 4.99}, {"norm", 0, 1.99}},
	"dark_ambience": {{"noise", 0, 4.99}, {"ring", 0.05, 1}, {"room", 1, 120}, {"reverb_time", 1, 120}, {"detune1", 0, 24}, {"detune2", 0, 36}},
	"subpulse":      {{"sub_amp", 0, 2}, {"sub_detune", -24, 0}},
	"winwood_lead":  {{"lfo_width", 0, 0.1}, {"lfo_rate", 1, 12}, {"ramp_ratio", 0, 1}, {"ramp_length", 0, 1}},
	"bass_highend":  {{"drive", 0.5, 5}},
	"pluck":         {{"noise_amp", 0, 1}, {"max_delay_time", 0.05, 0.2}, {"pluck_decay", 1, 60}, {"coef", -1, 1}},
	"chiplead":      {{"width", 0, 2.99}},
	"chipnoise":     {{"freq_band", 0, 15.99}},
	"rodeo":         {{"rq", 0.1, 1}, {"use_chorus", 0, 1.99}, {"use_compressor", 0, 1.99}},
	"organ_tonewheel": {{"bass", 0, 8}, {"quint", 0, 8}, {"fundamental", 0, 8}, {"oct", 0, 8}, {"nazard", 0, 8},
		{"blockflute", 0, 8}, {"tierce", 0, 8}, {"larigot", 0, 8}, {"sifflute", 0, 8}, {"rs_freq", 0, 9}, {"rs_delay", 0, 0.3},
		{"rs_onset", 0, 0.3}, {"rs_freq_var", 0, 0.5}, {"rs_amplitude_depth", 0, 0.5}, {"rs_pan_depth", 0, 1}, {"rs_pitch_depth", 0, 0.05}},
}

const (
	design = "Sonic Pi's own design, in place of one of the older program's"
	leak   = "SuperCollider's Saw and Pulse sink where they are held, as here now"
)

// Changed are the synths that are not to sound as they did in the older program,
// and why. The sums of these are of what they play here. How loud a synth is has
// changed for all of them, and is left out of the comparison (./older).
var Changed = map[string]string{
	"saw": design, "mod_saw": design, "square": design, "pulse": design, "mod_pulse": design, "dpulse": design,
	"tri": design, "mod_tri": design, "dtri": design, "fm": design, "mod_fm": design, "mod_sine": design, "mod_beep": design,
	"dark_ambience": "SuperCollider's GVerb, as in Sonic Pi's design, in place of a reverb of the older program's own",
	"pluck":         "SuperCollider's Pluck, as in Sonic Pi's design, in place of one of the older program's own",
	"mod_dsaw":      "the triangle of mod_wave: starts from the top, as in Sonic Pi's design; its level in the design is 1.3; " + leak,
	"pnoise":        "SuperCollider's PinkNoise, in place of a filter whose page states no licence",
	"dsaw":          leak, "bass_foundation": leak, "bass_highend": leak, "winwood_lead": leak, "tb303": leak,
	"subpulse": leak, "chiplead": leak, "growl": "SuperCollider's PitchShift, in place of the swell that it gives; " + leak, "prophet": leak,
	"rodeo": "its compressor is off unless a set turns it on, as in Sonic Pi's compiled design; " + leak,
}

// any are options that more than one synth has. One that does not have it goes
// on as if it were not there.
var any = []option{{"detune", -1, 12}, {"divisor", 0.2, 5}, {"depth", 0, 10}, {"pulse_width", 0, 1}, {"dpulse_width", -1, 1}}

var mod = []option{{"mod_range", -12, 12}, {"mod_phase", 0.02, 0.5}, {"mod_wave", 0, 3.99}, {"mod_pulse_width", 0.1, 0.9},
	{"mod_phase_offset", 0, 1}, {"mod_invert_wave", 0, 1.99}}

// Of are the notes of one synth. The first is as plain as can be.
func Of(synth string) []Note {
	h := fnv.New32a()
	h.Write([]byte(synth))
	r := rand.New(rand.NewSource(int64(h.Sum32())))
	in := func(lo, hi float64) float64 { return lo + (hi-lo)*r.Float64() }
	maybe := func(one int) bool { return r.Intn(one) == 0 }
	out := []Note{plain(synth)}
	for n := 1; n < Notes; n++ {
		x := Note{Synth: synth, Delay: r.Intn(300), Seed: r.Uint32()}
		p := &x.Params
		p.Note = math.Round(in(20, 110)*4) / 4
		if n%7 == 0 {
			p.Note = in(0, 135)
		}
		p.Amp, p.Pan = in(0.1, 2), in(-1.2, 1.2)
		p.Attack, p.Decay, p.Release = in(0, 0.2), in(0, 0.2), in(0.005, 0.5)
		sustain := in(0, 0.3)
		x.Gate = int((p.Attack + p.Decay + sustain) * Rate)
		p.EnvShape, p.EnvCurve = voices.Shape(synth, float64(1+r.Intn(7)), n%3 == 1)
		p.Opt = map[string]float64{"attack": p.Attack, "decay": p.Decay, "sustain": sustain, "release": p.Release}
		if n%4 == 2 {
			p.AttackLevel, p.DecayLevel, p.SustainLevel = in(0.01, 1.5), in(0.01, 1), in(0.01, 1)
			p.Opt["attack_level"], p.Opt["decay_level"], p.Opt["sustain_level"] = p.AttackLevel, p.DecayLevel, p.SustainLevel
		}
		options := append(append([]option{}, any...), of[synth]...)
		if strings.HasPrefix(synth, "mod_") {
			options = append(options, mod...)
		}
		options = append(options, option{"cutoff", 20, 130}, option{"res", 0, 0.99})
		for _, o := range options {
			if v := in(o.lo, o.hi); maybe(2) {
				p.Opt[o.name] = v
			}
		}
		if n%3 == 0 {
			if n%2 == 0 {
				x.Slides = &[4]float64{in(0, 0.1), in(0, 0.1), in(0, 0.1), in(0, 0.1)}
			}
			for range 1 + r.Intn(3) {
				c := Change{Control: voices.NoControl(), At: r.Intn(12000)}
				for _, f := range []struct {
					to     *float64
					lo, hi float64
				}{{&c.Note, 20, 110}, {&c.Amp, 0.1, 2}, {&c.Pan, -1, 1}, {&c.Cutoff, 20, 135},
					{&c.NoteSlide, 0, 0.1}, {&c.AmpSlide, 0, 0.1}, {&c.PanSlide, 0, 0.1}, {&c.CutoffSlide, 0, 0.1}} {
					if v := in(f.lo, f.hi); maybe(2) {
						*f.to = v
					}
				}
				c.Kill = maybe(9)
				if synth == "beep" || synth == "sine" { // it has no filter, though the older program gave it one
					c.Cutoff, c.CutoffSlide = math.NaN(), -1
				}
				x.Changes = append(x.Changes, c)
			}
		}
		out = append(out, x)
	}
	return out
}

// plain is middle C for a second, with nothing else said.
func plain(synth string) Note {
	x := Note{Synth: synth, Params: voices.Params{Note: 60, Amp: 1, Release: 1}}
	x.Params.EnvShape, x.Params.EnvCurve = voices.Shape(synth, 1, false)
	return x
}

// Start starts the note on the synths of this module.
func (n Note) Start() (Sound, error) {
	v, err := voices.New(n.Synth, Rate, n.Delay, n.Gate, n.Params, n.Seed)
	if err != nil {
		return nil, err
	}
	if s := n.Slides; s != nil {
		v.SetSlides(s[0], s[1], s[2], s[3])
	}
	for _, c := range n.Changes {
		v.Control(c.Control, c.At)
	}
	return v, nil
}

// Sum is a SHA-256 of the sound of every note of a synth, as start starts them,
// each frame to the bit. peak is the loudest of it.
func Sum(synth string, start func(Note) (Sound, error)) (sum string, peak float64, err error) {
	h := sha256.New()
	var b [8]byte
	for _, n := range Of(synth) {
		s, err := start(n)
		if err != nil {
			return "", 0, err
		}
		for i := 0; i < most && !s.Done(); i++ {
			l, r := s.Next()
			binary.LittleEndian.PutUint32(b[:], math.Float32bits(l))
			binary.LittleEndian.PutUint32(b[4:], math.Float32bits(r))
			h.Write(b[:])
			peak = max(peak, math.Abs(float64(l)), math.Abs(float64(r)))
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), peak, nil
}
