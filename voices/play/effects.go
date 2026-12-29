package play

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/CurtisD4q/susynth/kit/fx"
	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
)

// Effect makes one of the module's effects for a with_fx of the set, for one part of it
// (voicehelp.Effects). Its sound is at the level Sonic Pi's effects hear: the mixer of a run comes after.
func (p *player) Effect(ev lang.Event, after int64) (voicehelp.Effect, error) {
	if !slices.Contains(effects.Source.Names(), ev.Voice) {
		return nil, fmt.Errorf("there is no effect :%s", ev.Voice)
	}
	opt := make(map[string]float64, len(ev.Options))
	for _, o := range ev.Options {
		opt[o.Name] = o.Value
	}
	maker := effects.NewFX
	if p.counted {
		maker = effects.NewCounted
	}
	unit := maker(ev.Voice, float64(p.rate), maps.Clone(opt))
	if unit == nil {
		return nil, fmt.Errorf("there is no room for the effect :%s: a set's effects may hold %d MB. %s", ev.Voice, effects.MostMemory>>20, advice)
	}
	e := &effect{name: ev.Voice, unit: unit, rate: float64(p.rate), opt: opt}
	for i, d := range [...]float64{preAmp: 1, preMix: 1, mix: effects.Source.DefaultMix(ev.Voice), amp: 1} {
		e.around[i] = ugens.NewSlide(aroundNames[i], d, opt)
		if i == preMix || i == mix {
			e.around[i].As = share
			e.around[i].Put(share(e.around[i].Level))
		}
	}
	if l, ok := unit.(interface{ Latency() int }); ok && l.Latency() > 0 {
		e.held = make([]float32, 2*l.Latency())
	}
	if each, moves := period[ev.Voice]; moves {
		e.catchUp(after, get(opt, "phase", each), get(opt, "probability", 0) != 0)
	}
	return e, nil
}

const advice = "Use fewer, or a shorter max_phase: or room:"

// Holds is how many bytes the effect that ev opens is counted as holding (voicehelp.Sized).
func (p *player) Holds(ev lang.Event) int64 {
	opt := make(map[string]float64, len(ev.Options))
	for _, o := range ev.Options {
		opt[o.Name] = o.Value
	}
	return effects.Holds(ev.Voice, float64(p.rate), opt)
}

// Most is how many all of a set's effects may hold. A kit that asks gives them room in the order they
// begin in, so that a set is the same each time; one from before that does not ask.
func (p *player) Most() (int64, string) {
	p.counted = true
	return effects.MostMemory, advice
}

// period is the phase: of each effect that moves by itself, as it is where a set gives none.
var period = map[string]float64{"slicer": 0.25, "panslicer": 0.25, "wobble": 0.5, "tremolo": 4, "ixi_techno": 4, "flanger": 4}

// What every effect of Sonic Pi's has round it (def-fx in its core.clj).
const (
	preAmp = iota
	preMix
	mix
	amp
)

var aroundNames = [...]string{preAmp: "pre_amp", preMix: "pre_mix", mix: "mix", amp: "amp"}

// share is what Sonic Pi makes of mix: and pre_mix: before they slide.
func share(x float64) float64 { return min(max(x, 0), 1) }

// effect is an effect with what def-fx has round it: pre_amp: turns what comes in up, pre_mix: is
// how much of that the effect hears, the rest going round it, and mix: joins the two at equal power. The
// options of these go to the effect too: whammy's design has pre_amp: once more inside, gverb's amp:
// and reverb's mix:.
type effect struct {
	name   string
	unit   fx.Unit
	rate   float64
	opt    map[string]float64 // all that the set has said of it
	around [4]ugens.Slide
	gains  [4]float64 // what comes in, how much of it the effect hears, and the two as they are joined
	steps  [4]float64 // to the next frame
	t      int64
	held   []float32 // what came in, for as long as the effect holds it back
	at     int
	dry    [2 * voicehelp.Block]float32
	wet    [2 * voicehelp.Block]float32
}

const controlBlock = 64

// next goes on by a frame. The four options are read once for each control block, and the gains get
// there over it, as SuperCollider's do.
func (e *effect) next() {
	for i := range e.gains {
		e.gains[i] += e.steps[i]
	}
	if e.t%controlBlock == 0 {
		pre, part, joined, up := e.around[preAmp].Next(), e.around[preMix].Next(), e.around[mix].Next(), e.around[amp].Next()
		sin, cos := math.Sincos(joined * math.Pi / 2)
		for i, to := range [...]float64{pre, part, cos * up, sin * up} {
			if e.t == 0 {
				e.gains[i] = to
			}
			e.steps[i] = (to - e.gains[i]) / controlBlock
		}
	}
	e.t++
}

// Process has the sound go through it (voicehelp.Effect).
func (e *effect) Process(x []float32) {
	for len(x) > 0 {
		n := min(len(x), len(e.dry))
		e.block(x[:n])
		x = x[n:]
	}
}

func (e *effect) block(x []float32) {
	dry, wet := e.dry[:len(x)], e.wet[:len(x)]
	var by, in, out [voicehelp.Block]float32 // the gains of what goes round it, of what came in, and of the rest
	for i := 0; i < len(x); i += 2 {
		e.next()
		pre, part := float32(e.gains[0]), float32(e.gains[1])
		by[i/2], in[i/2], out[i/2] = 1-part, float32(e.gains[2]), float32(e.gains[3])
		x[i], x[i+1] = x[i]*pre, x[i+1]*pre
		dry[i], dry[i+1] = x[i]*part, x[i+1]*part
	}
	e.unit.Process(wet, dry)
	for i := 0; i < len(x); i += 2 {
		if e.held != nil {
			x[i], e.held[e.at] = e.held[e.at], x[i]
			x[i+1], e.held[e.at+1] = e.held[e.at+1], x[i+1]
			e.at = (e.at + 2) % len(e.held)
		}
		for c := i; c < i+2; c++ {
			x[c] = x[c]*in[i/2] + (wet[c]+x[c]*by[i/2])*out[i/2]
		}
	}
}

// Change has its options go on as a control of the set says, with their slides (voicehelp.Effect).
func (e *effect) Change(options []lang.Option) {
	changed := make(map[string]float64, len(options))
	for _, o := range options {
		changed[o.Name], e.opt[o.Name] = o.Value, o.Value
	}
	for i := range e.around {
		e.around[i].Change(changed, e.opt, e.rate/controlBlock)
	}
	if s, ok := e.unit.(effects.Slider); ok {
		s.Change(options)
	} else {
		e.unit.Set(changed)
	}
}

// Skip has its options be where they are so many frames on, and what moves by itself too.
func (e *effect) Skip(frames int) {
	for range frames / controlBlock {
		for i := range e.around {
			e.around[i].Next()
		}
	}
	if s, ok := e.unit.(interface{ Skip(frames int) }); ok {
		s.Skip(frames)
	}
	if each, moves := period[e.name]; moves {
		e.catchUp(int64(frames), get(e.opt, "phase", each), get(e.opt, "probability", 0) != 0)
	}
}

// Release is that it is done with (voicehelp.Releaser).
func (e *effect) Release() {
	if r, ok := e.unit.(interface{ Release() }); ok {
		r.Release()
	}
}

// Rings is how long it goes on after its sounds (voicehelp.Effect).
func (e *effect) Rings() float64 { return e.unit.KillDelay() + float64(len(e.held)/2)/e.rate }

// catchUp has an effect that moves by itself be where it is so many frames after it was opened: the
// part of a set that begins later in it hears the same swing as those before. What is
// the same each time round is not gone through again and again.
func (e *effect) catchUp(after int64, phase float64, chance bool) {
	const most = 60                                                              // seconds
	if each := phase * e.rate; each >= 1 && float64(after) > 2*each && !chance { // once round, for what is smoothed
		after = int64(math.Round(each + math.Mod(float64(after), each)))
	}
	after = min(after, most*int64(e.rate))
	for after > 0 {
		n := min(after, voicehelp.Block)
		clear(e.dry[:])
		e.unit.Process(e.wet[:2*n], e.dry[:2*n])
		after -= n
	}
}
