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
	return voicehelp.Names{Voices: voices.Names(), Samples: s.samples.Names(), Own: true}
}

// Open gives the voices of a set that plays.
func (s *Source) Open(rate int) voicehelp.Voices { return &player{samples: s.samples, rate: rate} }

type player struct {
	samples *Samples
	rate    int
	counted bool // the kit counts what the effects hold (Most), and this need not
}

// Prepare reads the sample of a note that is on its way.
func (p *player) Prepare(ev lang.Event) {
	if ev.Drum != "" {
		_, _ = p.samples.Get(ev.Drum) // what is wrong with it is said as the note starts
	}
}

func (p *player) Start(ev lang.Event) (voicehelp.Voice, error) {
	if ev.Drum == "" {
		return p.synth(ev, optionsOf(ev))
	}
	s, err := p.samples.Get(ev.Drum)
	if err != nil {
		return nil, err
	}
	return p.sample(ev, s)
}

// Sample plays a sample of the person's own as Sonic Pi plays one, whatever sample of Sonic Pi's has
// its name (voicehelp.Sampler).
func (p *player) Sample(ev lang.Event, s *voicehelp.Sound) (voicehelp.Voice, error) {
	return p.sample(ev, &voices.Sample{Rate: s.Rate, Left: s.Left, Right: s.Right})
}

func optionsOf(ev lang.Event) map[string]float64 {
	opt := make(map[string]float64, len(ev.Options))
	for _, o := range ev.Options {
		opt[o.Name] = o.Value
	}
	return opt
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
	return &sounding{v}, nil
}

// notPlayers are what the language says of a sample and its player has no such option for.
var notPlayers = []string{"index", "stretch", "stretch_mode", "res"}

func (p *player) sample(ev lang.Event, s *voices.Sample) (voicehelp.Voice, error) {
	opt := optionsOf(ev)
	if opt["stretch"] > 0 { // the language gives it with the speed left as it was
		return nil, fmt.Errorf("the sample :%s with stretch_mode: is not played yet", ev.Drum)
	}
	for _, name := range notPlayers {
		delete(opt, name)
	}
	v, err := voices.NewPlayer(s, p.rate, 0, voices.Params{Amp: get(opt, "amp", 1), Pan: get(opt, "pan", 0), Opt: opt}, seed(ev))
	if err != nil {
		return nil, fmt.Errorf("the sample :%s: %w", ev.Drum, err)
	}
	return &sounding{v}, nil
}

// seed is where a note's noise begins: from the note itself, so that a set sounds the same each time it is made.
func seed(ev lang.Event) uint32 {
	h := fnv.New32a()
	fmt.Fprint(h, ev.Part, "\t", ev.Voice, "\t", math.Float64bits(ev.At), "\t", math.Float64bits(ev.Pitch), "\t", ev.Line)
	return h.Sum32()
}

// Part is what Sonic Pi's mixers do to a part's whole sound, after its effects: the level of a run and
// the main mixer's filters (voicehelp.Parts). A note by itself has neither.
func (p *player) Part() voicehelp.Part { return voices.NewMixer(p.rate) }

// sounding is a Voice or a Player as susynth's kit asks for it.
type sounding struct {
	v interface {
		Next() (left, right float32)
		Done() bool
		Change([]lang.Option)
		Skip(frames int) (more bool)
	}
}

// Skip has it go on without being made (voicehelp.Skipper).
func (s *sounding) Skip(frames int) (more bool) { return s.v.Skip(frames) }

// Change has it go on as a control of the set says (voicehelp.Changer).
func (s *sounding) Change(options []lang.Option) { s.v.Change(options) }

// Make adds the next frames.
func (s *sounding) Make(out []float32) (more bool) {
	for i := 0; i+1 < len(out); i += 2 {
		if s.v.Done() {
			return false
		}
		l, r := s.v.Next()
		out[i] += l
		out[i+1] += r
	}
	return true
}
