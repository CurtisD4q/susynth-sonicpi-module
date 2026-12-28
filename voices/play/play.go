// Package play has the module's synths and samples as susynth asks for them: it is what
// sounds the notes of the language in the module's helper (susynth's kit/voicehelp, and
// docs/voices.md there). A note is an event of the language's: a name, a pitch and options by Sonic
// Pi's names, with times in seconds.
package play

import (
	"fmt"
	"hash/fnv"
	"math"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// Source is Sonic Pi's synths and samples (voicehelp.Source).
type Source struct{ samples *Samples }

// New is the synths of this module, and the samples of an archive (nil: none).
func New(samples *Samples) *Source { return &Source{samples} }

// Names are the synths and samples there are. What is left out for want of a licence is
// not among them, and nothing plays in its place.
func (s *Source) Names() voicehelp.Names {
	return voicehelp.Names{Voices: voices.Names(), Samples: s.samples.Names()}
}

// Open gives the voices of a set that plays.
func (s *Source) Open(rate int) voicehelp.Voices { return &player{samples: s.samples, rate: rate} }

type player struct {
	samples *Samples
	rate    int
}

// Prepare reads the sample of a note that is on its way.
func (p *player) Prepare(ev lang.Event) {
	if ev.Drum != "" {
		_, _ = p.samples.Get(ev.Drum) // what is wrong with it is said as the note starts
	}
}

func (p *player) Start(ev lang.Event) (voicehelp.Voice, error) {
	opt := make(map[string]float64, len(ev.Options))
	for _, o := range ev.Options {
		opt[o.Name] = o.Value
	}
	if ev.Drum != "" {
		return p.sample(ev, opt)
	}
	return p.synth(ev, opt)
}

// get is an option the set gave, or d.
func get(opt map[string]float64, name string, d float64) float64 {
	if x, ok := opt[name]; ok {
		return x
	}
	return d
}

func (p *player) synth(ev lang.Event, opt map[string]float64) (voicehelp.Voice, error) {
	// a level that is said to be 0 is that, where a Params says "as it is" by 0
	level := func(name string) float64 {
		if x, given := opt[name]; given {
			return max(x, 1e-9)
		}
		return 0
	}
	curve, given := opt["env_curve"]
	q := voices.Params{Note: ev.Pitch, Amp: get(opt, "amp", 1), Pan: get(opt, "pan", 0),
		Attack: max(0, opt["attack"]), Decay: max(0, opt["decay"]), Release: get(opt, "release", 1),
		AttackLevel: level("attack_level"), DecayLevel: level("decay_level"), SustainLevel: level("sustain_level"), Opt: opt}
	q.EnvShape, q.EnvCurve = voices.Shape(ev.Voice, curve, given)
	held := min(q.Attack+q.Decay+max(0, opt["sustain"]), 3600)
	v, err := voices.New(ev.Voice, p.rate, 0, int(held*float64(p.rate)), q, seed(ev))
	if err != nil {
		return nil, err
	}
	return p.sounding(v), nil
}

// notPlayers are what the language says of a sample and its player has no such option for.
var notPlayers = []string{"index", "stretch", "stretch_mode", "res"}

func (p *player) sample(ev lang.Event, opt map[string]float64) (voicehelp.Voice, error) {
	if opt["stretch"] > 0 { // the language gives it with the speed left as it was
		return nil, fmt.Errorf("the sample :%s with stretch_mode: is not played yet", ev.Drum)
	}
	s, err := p.samples.Get(ev.Drum)
	if err != nil {
		return nil, err
	}
	for _, name := range notPlayers {
		delete(opt, name)
	}
	v, err := voices.NewPlayer(s, p.rate, 0, voices.Params{Amp: get(opt, "amp", 1), Pan: get(opt, "pan", 0), Opt: opt}, seed(ev))
	if err != nil {
		return nil, fmt.Errorf("the sample :%s: %w", ev.Drum, err)
	}
	return p.sounding(v), nil
}

// seed is where a note's noise begins: from the note itself, so that a set sounds the same each time it is made.
func seed(ev lang.Event) uint32 {
	h := fnv.New32a()
	fmt.Fprint(h, ev.Part, "\t", ev.Voice, "\t", math.Float64bits(ev.At), "\t", math.Float64bits(ev.Pitch), "\t", ev.Line)
	return h.Sum32()
}

// sounding is a Voice or a Player as susynth's kit asks for it, with what Sonic Pi's
// mixers do to it: a run's, RunLevel, and the main one's bass. Both come after the run's effects there.
// No effect of the code's is in here yet; when they are, both have to move behind them.
type sounding struct {
	v interface {
		Next() (left, right float32)
		Done() bool
	}
	bass *voices.Bass
	ring int // how many frames the bass has to ring on once v is over
}

func (p *player) sounding(v interface {
	Next() (left, right float32)
	Done() bool
}) *sounding {
	return &sounding{v, voices.NewBass(p.rate), p.rate / 10}
}

// Make adds the next frames.
func (s *sounding) Make(out []float32) (more bool) {
	for i := 0; i+1 < len(out); i += 2 {
		var l, r float32
		if !s.v.Done() {
			l, r = s.v.Next()
		} else if s.ring--; s.ring < 0 {
			return false
		}
		l, r = s.bass.Run(l*voices.RunLevel, r*voices.RunLevel)
		out[i] += l
		out[i+1] += r
	}
	return true
}
