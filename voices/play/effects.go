package play

import (
	"fmt"
	"math"
	"slices"

	"github.com/CurtisD4q/susynth/kit/fx"
	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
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
	unit := effects.Source.New(ev.Voice, float64(p.rate), opt)
	if unit == nil {
		return nil, fmt.Errorf("there is no room for the effect :%s: a set's effects may hold %d MB. Use fewer, or a shorter max_phase: or room:", ev.Voice, effects.MostMemory>>20)
	}
	e := &effect{unit: unit, rate: float64(p.rate)}
	for i, d := range [...]float64{preAmp: 1, preMix: 1, mix: effects.Source.DefaultMix(ev.Voice), amp: 1} {
		e.around[i].now = around(i, get(opt, aroundNames[i], d))
		e.around[i].to = e.around[i].now
	}
	if l, ok := unit.(interface{ Latency() int }); ok && l.Latency() > 0 {
		e.held = make([]float32, 2*l.Latency())
	}
	if each, moves := period[ev.Voice]; moves {
		e.catchUp(after, get(opt, "phase", each), get(opt, "probability", 0) != 0)
	}
	return e, nil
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

// around is a value of one of them as it is used.
func around(i int, x float64) float64 {
	if i == preMix || i == mix {
		x = min(max(x, 0), 1)
	}
	return x
}

// effect is an effect with what def-fx has round it: pre_amp: turns what comes in up, pre_mix: is
// how much of that the effect hears, the rest going round it, and mix: joins the two at equal power.
type effect struct {
	unit   fx.Unit
	rate   float64
	around [4]ramp
	held   []float32 // what came in, for as long as the effect holds it back
	at     int
	dry    [2 * voicehelp.Block]float32
	wet    [2 * voicehelp.Block]float32
}

// ramp is a value that gets to where it is told over a control block, as SuperCollider has it.
type ramp struct {
	now, to, step float64
	left          int
}

const controlBlock = 64

func (r *ramp) move(to float64) {
	r.to, r.left = to, controlBlock
	r.step = (to - r.now) / controlBlock
}

func (r *ramp) next() float64 {
	if r.left > 0 {
		if r.left--; r.left == 0 {
			r.now = r.to
		} else {
			r.now += r.step
		}
	}
	return r.now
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
	var by [voicehelp.Block]float32 // how much goes round it
	for i := 0; i < len(x); i += 2 {
		pre, part := float32(e.around[preAmp].next()), float32(e.around[preMix].next())
		x[i], x[i+1], by[i/2] = x[i]*pre, x[i+1]*pre, 1-part
		dry[i], dry[i+1] = x[i]*part, x[i+1]*part
	}
	e.unit.Process(wet, dry)
	for i := 0; i < len(x); i += 2 {
		if e.held != nil {
			x[i], e.held[e.at] = e.held[e.at], x[i]
			x[i+1], e.held[e.at+1] = e.held[e.at+1], x[i+1]
			e.at = (e.at + 2) % len(e.held)
		}
		sin, cos := math.Sincos(e.around[mix].next() * math.Pi / 2)
		up := e.around[amp].next()
		in, out := float32(cos*up), float32(sin*up)
		x[i] = x[i]*in + (wet[i]+x[i]*by[i/2])*out
		x[i+1] = x[i+1]*in + (wet[i+1]+x[i+1]*by[i/2])*out
	}
}

// Change has its options change (voicehelp.Effect). An effect that has a Change of its own
// gets those that are its by it, slides and all; the others are there at once.
func (e *effect) Change(options []lang.Option) {
	own := make([]lang.Option, 0, len(options))
	for _, o := range options {
		if i := slices.Index(aroundNames[:], o.Name); i >= 0 {
			e.around[i].move(around(i, o.Value))
			continue
		}
		own = append(own, o)
	}
	if len(own) == 0 {
		return
	}
	if c, ok := e.unit.(voicehelp.Changer); ok {
		c.Change(own)
		return
	}
	set := make(map[string]float64, len(own))
	for _, o := range own {
		set[o.Name] = o.Value
	}
	e.unit.Set(set)
}

// Rings is how long it goes on after its sounds (voicehelp.Effect).
func (e *effect) Rings() float64 { return e.unit.KillDelay() + float64(len(e.held)/2)/e.rate }

// catchUp has an effect that moves by itself be where it is so many frames after it was opened: the
// part of a set that begins later in it hears the same swing as those before. What is
// the same each time round is not gone through again and again.
func (e *effect) catchUp(after int64, phase float64, chance bool) {
	const most = 60 // seconds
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
