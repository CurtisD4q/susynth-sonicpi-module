package voices

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/ugens"
	"github.com/CurtisD4q/susynth/kit/lang"
)

// Player is one sounding sample: Sonic Pi's sample players (samplers.clj), of which it has
// two. A sample that is given no more than what plain lists goes through the plain one, and any
// other through the one that has filters with envelopes of their own, a normaliser and a
// compressor. The two do not read the sample alike.
//
// It goes by control blocks of 64 frames, as SuperCollider does: a level or a cutoff has a new value
// for each block, and goes to it over the block. So a sample is silent for its first block and
// rises over the second, where a set gives it no attack:.
//
// Create it with NewPlayer, and read it with Next, as a Voice.
type Player struct {
	s      *Sample
	sr     float64
	wait   int // frames before it starts
	pend   []pendingSet
	at     int // the next frame of the block
	block  [2][blockLen]float64
	left   int // blocks that are still to be made
	done   bool
	killed int // frames since it was killed; 0: it was not

	opt map[string]float64

	plain    bool
	step     float64 // plain: frames of the sample a frame
	pos      float64
	from, to float64 // the other: frames of the sample, in a straight line over n frames
	n, i     int

	env                stages
	amp, pan           ugens.Slide
	lpf, hpf           ugens.Slide
	lpfMin, hpfMax     ugens.Slide
	preAmp             ugens.Slide
	pitch              [3]ugens.Slide // pitch, pitch_dis, time_dis
	shift              [2]*ugens.PitchShift
	comp               [5]ugens.Slide // threshold, slope_below, slope_above, clamp_time, relax_time
	lowEnv, highEnv    stages
	moveLow, moveHigh  bool // the filters' envelopes
	low, high          [2]blockFilter
	norm               [2]*normalizer
	compress           compander
	doNorm, doCompress bool

	level   float64    // the envelope as the last block ended
	gain    [2]float64 // the sides' gains as the last block ended
	havePan bool
	stereo  bool
}

const blockLen = 64

type pendingSet struct {
	wait int
	opt  map[string]float64
	kill bool
}

// simple are the options that the plain player has, by Sonic Pi's own list
// (simple_sampler_args in lang/sound.rb), without those that slide something.
var simple = map[string]bool{"amp": true, "pan": true, "cutoff": true, "lpf": true, "hpf": true, "rate": true, "slide": true,
	"beat_stretch": true, "rpitch": true, "attack": true, "decay": true, "sustain": true, "release": true,
	"attack_level": true, "decay_level": true, "sustain_level": true, "env_curve": true}

var sliding = []string{"_slide_shape", "_slide_curve", "_slide"}

// NewPlayer starts a sample. delay is the number of frames before it sounds. Of p it takes Amp, Pan
// and Opt: Opt has the options that the set gives, by Sonic Pi's names, with times in seconds. One
// that is not there is as Sonic Pi's design has it, and so is one that Sonic Pi works out before it plays
// a sample (beat_stretch:, onset:, slice: and so on come here as rate:, start: and finish:).
// seed is what pitch_dis: and time_dis: throw their dice with: the same seed gives the same sound.
func NewPlayer(s *Sample, sr, delay int, p Params, seed uint32) (*Player, error) {
	if s == nil || len(s.Left) < 4 || s.Right != nil && len(s.Right) != len(s.Left) || s.Rate <= 0 {
		return nil, errors.New("there is no sample to play")
	}
	v := &Player{s: s, sr: float64(sr), wait: max(0, delay), at: blockLen, plain: true, stereo: s.Right != nil,
		opt: map[string]float64{}}
	for k, x := range p.Opt {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, fmt.Errorf("%s: is not a number", k)
		}
		k = strings.Replace(k, "cutoff", "lpf", 1)
		base := k
		for _, end := range sliding {
			if b, ok := strings.CutSuffix(k, end); ok {
				base = b
				break
			}
		}
		if !simple[base] || base == "lpf" && strings.HasPrefix(k, "lpf_") && !strings.HasPrefix(k, "lpf_slide") {
			v.plain = false
		}
		v.opt[k] = x
	}
	v.opt["amp"], v.opt["pan"] = ampOf(p.Amp), p.Pan
	o := v.o
	rate := o("rate", 1)
	if rate == 0 {
		return nil, errors.New("rate: is 0, and has to be something else")
	}
	// SuperCollider's inputs are 32-bit floats. A time that is just short of a whole number of blocks, or
	// just over, comes out as in Sonic Pi only when it is worked out in them.
	f32 := func(x float64) float64 { return float64(float32(x)) }
	seconds := f32(f32(1/f32(math.Abs(rate))) * f32(s.Seconds()))
	frames := float64(len(s.Left))
	if v.plain {
		v.step = float64(float32(rate * float64(s.Rate) / v.sr))
		if rate < 0 {
			v.pos = frames - 1
		}
	} else {
		start, finish := clamp(o("start", 0), 0, 1), clamp(o("finish", 1), 0, 1)
		seconds = f32(f32(f32(s.Seconds())*f32(math.Abs(f32(finish)-f32(start)))) / f32(math.Abs(rate)))
		v.from, v.to = start*(frames-1), finish*(frames-1)
		if rate < 0 {
			v.from, v.to = v.to, v.from
		}
		v.n = max(1, int(math.Min(seconds*v.sr+0.5, 1e12)))
	}

	kr := v.sr / blockLen
	curve := int(o("env_curve", 1))
	att, dec, rel, sus := f32(o("attack", 0)), f32(o("decay", 0)), f32(o("release", 0)), f32(o("sustain", -1))
	given := sus
	if sus == -1 {
		sus = f32(f32(f32(seconds-att)-rel) - dec)
	}
	sl := o("sustain_level", 1)
	dl := o("decay_level", -1)
	if dl == -1 {
		dl = sl
	}
	v.env = newStages(kr, 0, [4]float64{o("attack_level", 1), dl, sl, 0}, [4]float64{att, dec, sus, rel}, curve)
	// a line of 30 ms more than the sound frees it
	v.left = max(1, int(math.Min(f32(0.03+math.Min(seconds, f32(f32(f32(att+sus)+dec)+rel)))*kr+0.5, 1e9)))

	v.amp, v.pan = v.lag("amp", 1), v.lag("pan", 0)
	if v.plain {
		// off is 0 in the compiled plain players, and not -1 as in their source
		v.lpf, v.hpf = v.lag("lpf", 0), v.lag("hpf", 0)
		return v, nil
	}
	v.lpf, v.hpf = v.lag("lpf", -1), v.lag("hpf", -1)
	v.lpfMin, v.hpfMax = v.lag("lpf_min", -1), v.lag("hpf_max", -1)
	v.preAmp = v.lag("pre_amp", 1)
	for i, k := range compOptions {
		v.comp[i] = v.lag(k.name, k.is)
	}
	v.pitch = [3]ugens.Slide{v.lag("pitch", 0), v.lag("pitch_dis", 0), v.lag("time_dis", 0)}
	// it hears the sound from the start, as pitch: can come later
	for c := range v.shift {
		v.shift[c] = ugens.NewPitchShift(o("window_size", 0.2), v.sr, seed+uint32(c))
	}
	v.doNorm, v.doCompress = o("norm", 0) != 0, o("compress", 0) != 0
	if v.doNorm {
		v.norm = [2]*normalizer{newNormalizer(1, 0.01, v.sr), newNormalizer(1, 0.01, v.sr)}
	}

	// The envelope of a filter: what is not given is taken from the level that
	// comes after it, and in the end from the cutoff; its times from the sound's own.
	filter := func(k string, cutoff, first float64) stages {
		or := func(name string, off, otherwise float64) float64 {
			if x := o(k+name, off); x != off {
				return x
			}
			return otherwise
		}
		release := or("_release_level", -1, cutoff)
		sustain := or("_sustain_level", -1, release)
		decay := or("_decay_level", -1, sustain)
		attack := or("_attack_level", -1, decay)
		first = or("_init_level", -1, first)
		a, d, r, s := f32(or("_attack", 0, att)), f32(or("_decay", 0, dec)), f32(or("_release", 0, rel)), f32(or("_sustain", -1, given))
		if s == -1 {
			s = f32(f32(f32(seconds-a)-r) - d)
		}
		return newStages(kr, first, [4]float64{attack, decay, sustain, release}, [4]float64{a, d, s, f32(0.1 + r)}, int(o(k+"_env_curve", 1)))
	}
	any := func(k string, names ...string) bool {
		for _, n := range names {
			off := -1.0
			if n == "_attack" || n == "_decay" || n == "_release" {
				off = 0
			}
			if o(k+n, off) != off {
				return true
			}
		}
		return false
	}
	is := func(x, otherwise float64) float64 {
		if x == -1 {
			return otherwise
		}
		return x
	}
	// lpf_init_level: and lpf_release_level: alone do not turn the envelope on, though hpf's do
	v.moveLow = any("lpf", "_attack_level", "_decay_level", "_sustain_level", "_attack", "_decay", "_release", "_sustain", "_min")
	v.moveHigh = any("hpf", "_init_level", "_attack_level", "_decay_level", "_sustain_level", "_release_level", "_attack", "_decay",
		"_release", "_sustain", "_max")
	v.lowEnv = filter("lpf", is(o("lpf", -1), 130), is(o("lpf_min", -1), 30))
	v.highEnv = filter("hpf", is(o("hpf", -1), 50), 130)
	return v, nil
}

var compOptions = [5]struct {
	name string
	is   float64
}{{"threshold", 0.2}, {"slope_below", 1}, {"slope_above", 0.5}, {"clamp_time", 0.01}, {"relax_time", 0.01}}

func (v *Player) o(k string, d float64) float64 {
	if x, ok := v.opt[k]; ok {
		return x
	}
	return d
}

func (v *Player) lag(name string, d float64) ugens.Slide { return ugens.NewSlide(name, d, v.opt) }

// SetDelay sets the frames before it starts.
func (v *Player) SetDelay(frames int) { v.wait = max(0, frames) }

// SetSlides sets the slides that a later Control has, where it does not give its own.
// The first, of a note, does nothing.
func (v *Player) SetSlides(_, amp, pan, cutoff float64) {
	v.opt["amp_slide"], v.opt["pan_slide"], v.opt["lpf_slide"] = amp, pan, cutoff
	for _, l := range v.lags() {
		l.Slid = v.opt[l.Name+"_slide"]
	}
}

// Control schedules a change, as a Voice's does. A sample has no note.
func (v *Player) Control(c Control, wait int) {
	opt := c.options()
	delete(opt, "note")
	v.pend = append(v.pend, pendingSet{max(0, wait), opt, c.Kill})
}

// Set schedules what control does, with any of Sonic Pi's names: amp, pan, lpf (or cutoff), hpf, lpf_min,
// hpf_max, pre_amp, pitch, pitch_dis, time_dis, threshold, clamp_time, slope_above, slope_below and relax_time, and each with
// _slide, _slide_shape and _slide_curve. It happens as the first control block after wait frames begins.
func (v *Player) Set(opt map[string]float64, wait int) {
	own := map[string]float64{}
	for k, x := range opt {
		if !math.IsNaN(x) && !math.IsInf(x, 0) {
			own[strings.Replace(k, "cutoff", "lpf", 1)] = x
		}
	}
	v.pend = append(v.pend, pendingSet{wait: max(0, wait), opt: own})
}

func (v *Player) apply(opt map[string]float64) {
	changed := make(map[string]float64, len(opt))
	for k, x := range opt {
		if x, ok := plainly(k, x); ok {
			k = strings.Replace(k, "cutoff", "lpf", 1)
			changed[k], v.opt[k] = x, x
		}
	}
	for _, l := range v.lags() {
		l.Change(changed, v.opt, v.sr/blockLen)
	}
}

// lags are the options that can be changed as it sounds.
func (v *Player) lags() []*ugens.Slide {
	all := []*ugens.Slide{&v.amp, &v.pan, &v.lpf, &v.hpf, &v.lpfMin, &v.hpfMax, &v.preAmp}
	for i := range v.comp {
		all = append(all, &v.comp[i])
	}
	for i := range v.pitch {
		all = append(all, &v.pitch[i])
	}
	return all
}

// Change has options of the sample go on from the next control block as a language says them (Voice.Change).
func (v *Player) Change(options []lang.Option) {
	opt, kill := optionsOf(options)
	if kill {
		v.Kill()
	}
	v.apply(opt)
}

// Kill fades it out over a few milliseconds.
func (v *Player) Kill() {
	if v.killed == 0 {
		v.killed = 1
	}
}

// Done reports that it has finished and can be dropped.
func (v *Player) Done() bool { return v.done }

// Next returns the next stereo frame.
func (v *Player) Next() (float32, float32) {
	if v.done {
		return 0, 0
	}
	due := false
	for i := range v.pend {
		v.pend[i].wait--
		due = due || v.pend[i].wait < 0
	}
	if v.wait > 0 {
		v.wait--
		return 0, 0
	}
	if v.at == blockLen {
		if due {
			keep := v.pend[:0]
			for _, p := range v.pend {
				if p.wait >= 0 {
					keep = append(keep, p)
					continue
				}
				if p.kill {
					v.Kill()
				}
				v.apply(p.opt)
			}
			v.pend = keep
		}
		if v.left == 0 {
			v.done = true
			return 0, 0
		}
		v.left--
		v.make()
		v.at = 0
	}
	l, r := v.block[0][v.at], v.block[1][v.at]
	v.at++
	if v.killed > 0 {
		fade := 1 - float64(v.killed)/(0.005*v.sr)
		v.killed++
		if fade <= 0 {
			v.done = true
			return 0, 0
		}
		l, r = l*fade, r*fade
	}
	return clean(l), clean(r)
}

// clean is a sound that a wild option made no number of, as silence: so does the
// first thing in Sonic Pi's main mixer (Sanitize).
func clean(x float64) float32 {
	f := float32(x)
	if d := f - f; d != 0 { // no number, or without end
		return 0
	}
	return f
}

// make makes the next block.
// Skip has it be so many frames on, to the nearest control block, without making them: where it is in the sample, its
// envelope and its options, as they slide. It reports whether it sounds yet.
func (v *Player) Skip(frames int) (more bool) {
	n := min(v.wait, frames)
	v.wait -= n
	for range (frames - n + blockLen/2) / blockLen {
		if v.left == 0 || v.killed > 0 {
			v.done = true
			break
		}
		v.left--
		if v.plain {
			v.readPlain()
		} else {
			v.readAlong()
		}
		v.level = v.env.next()
		for _, l := range v.lags() {
			l.Next()
		}
		if v.at < blockLen { // what was made of the block it was in is not of this moment
			clear(v.block[0][:])
			clear(v.block[1][:])
		}
	}
	return !v.done
}

func (v *Player) make() {
	sides := 1
	if v.stereo {
		sides = 2
	}
	if v.plain {
		v.readPlain()
		v.filterPlain(sides)
	} else {
		v.readAlong()
		pre := v.preAmp.Next()
		for c := range sides {
			for i := range v.block[c] {
				v.block[c][i] *= pre
			}
		}
		v.shiftPitch(sides)
		v.filterMoving(sides)
		if v.doNorm {
			for c := range sides {
				for i, x := range v.block[c] {
					v.block[c][i] = v.norm[c].run(x)
				}
			}
		}
	}
	level := v.env.next()
	by := (level - v.level) / blockLen
	for i := range blockLen {
		g := v.level + by*float64(i)
		for c := range sides {
			v.block[c][i] *= g
		}
	}
	v.level = level
	if !v.plain {
		var is [5]float64
		for i := range v.comp {
			is[i] = v.comp[i].Next()
		}
		if v.doCompress {
			v.compress.run(&v.block, sides, is, v.sr)
		}
	}
	if !v.stereo {
		v.block[1] = v.block[0]
	}
	// Pan2 and Balance2: equal power, in 2048 steps from side to side
	am, pn := v.amp.Next(), v.pan.Next()
	p := clamp(math.Floor(1024*pn+1024.5), 0, 2048) / 2048 * math.Pi / 2
	to := [2]float64{am * math.Cos(p), am * math.Sin(p)}
	if !v.havePan {
		v.havePan, v.gain = true, to
	}
	for c := range v.block {
		by := (to[c] - v.gain[c]) / blockLen
		for i := range v.block[c] {
			v.block[c][i] *= v.gain[c] + by*float64(i)
		}
	}
	v.gain = to
}

// readPlain is SuperCollider's PlayBuf: four points of the sample for each frame.
// Before its start and past its end the frame there is held.
func (v *Player) readPlain() {
	last := len(v.s.Left) - 1
	for i := range blockLen {
		if v.pos > float64(last) {
			v.pos = float64(last)
		} else if v.pos < 0 {
			v.pos = 0
		}
		k := int(v.pos)
		f := float32(v.pos - float64(k))
		k0, k2, k3 := k-1, k+1, k+2
		switch {
		case k == 0:
			k0 = 1
		case k == last-1:
			k3 = k2
		case k == last:
			k2, k3 = k, k
		}
		v.block[0][i] = float64(cubic(f, v.s.Left[k0], v.s.Left[k], v.s.Left[k2], v.s.Left[k3]))
		if v.stereo {
			v.block[1][i] = float64(cubic(f, v.s.Right[k0], v.s.Right[k], v.s.Right[k2], v.s.Right[k3]))
		}
		v.pos += v.step
	}
}

func cubic(x, y0, y1, y2, y3 float32) float32 {
	c1 := 0.5 * (y2 - y0)
	c2 := y0 - 2.5*y1 + 2*y2 - 0.5*y3
	c3 := 0.5*(y3-y0) + 1.5*(y1-y2)
	return ((c3*x+c2)*x+c1)*x + y1
}

// readAlong is SuperCollider's BufRd, two points of the sample for each frame, along a
// Line. Where that is comes as a 32-bit float, so in a long sample it is not
// between two frames in more than some steps.
func (v *Player) readAlong() {
	last := len(v.s.Left) - 1
	for i := range blockLen {
		at := v.to
		if v.i < v.n {
			at = v.from + (v.to-v.from)*float64(v.i)/float64(v.n)
			v.i++
		}
		at = float64(float32(at))
		k := min(int(at), last)
		f := float32(at - float64(k))
		k2 := k + 1
		if k2 > last {
			k2 = 0
		}
		v.block[0][i] = float64(v.s.Left[k] + f*(v.s.Left[k2]-v.s.Left[k]))
		if v.stereo {
			v.block[1][i] = float64(v.s.Right[k] + f*(v.s.Right[k2]-v.s.Right[k]))
		}
	}
}

func (v *Player) shiftPitch(sides int) {
	pitch, dis, time := v.pitch[0].Next(), v.pitch[1].Next(), v.pitch[2].Next()
	for c := range sides {
		v.shift[c].Set(math.Pow(2, clamp(pitch, -120, 120)/12), dis, time)
		for i, x := range v.block[c] {
			if y := v.shift[c].Run(x); pitch != 0 {
				v.block[c][i] = y
			}
		}
	}
}

func (v *Player) filterPlain(sides int) {
	low, high := v.lpf.Next(), v.hpf.Next()
	for c := range sides {
		// a filter that is off hears the sound all the same
		v.low[c].run(&v.block[c], midicps(low), v.sr, false, low != 0)
	}
	for c := range sides {
		v.high[c].run(&v.block[c], midicps(high), v.sr, true, high != 0)
	}
}

func (v *Player) filterMoving(sides int) {
	low, high, least, most := v.lpf.Next(), v.hpf.Next(), v.lpfMin.Next(), v.hpfMax.Next()
	l, h := v.lowEnv.next(), v.highEnv.next()
	useLow, useHigh := low != -1 || v.moveLow, high != -1 || v.moveHigh
	or := func(x, otherwise float64) float64 {
		if x == -1 {
			return otherwise
		}
		return x
	}
	lowHz, highHz := midicps(or(low, 130)), midicps(or(high, 50))
	if v.moveLow {
		lowHz = math.Min(lowHz, math.Max(midicps(l), midicps(or(least, 30))))
	}
	if v.moveHigh {
		highHz = math.Max(highHz, math.Min(midicps(h), midicps(or(most, 200))))
	}
	for c := range sides {
		v.low[c].run(&v.block[c], lowHz, v.sr, false, useLow)
		v.high[c].run(&v.block[c], highHz, v.sr, true, useHigh)
	}
}

// blockFilter is SuperCollider's LPF, or its HPF, at a cutoff that is new for each control block:
// its coefficients go to the new ones over the block, in steps of three frames.
type blockFilter struct {
	hz         float64
	on         bool
	a0, b1, b2 float64
	y1, y2     float64
}

// run filters a block. Where it is not heard, the block stays as it was.
func (f *blockFilter) run(x *[blockLen]float64, hz, sr float64, high, heard bool) {
	f.filter(x[:], hz, sr, high, heard)
}

// runs filters some sound, which can be less than a block where the cutoff stays as it is.
func (f *blockFilter) runs(x []float64, hz, sr float64, high bool) { f.filter(x, hz, sr, high, true) }

func (f *blockFilter) filter(x []float64, hz, sr float64, high, heard bool) {
	const steps = blockLen / 3
	var a0, b1, b2, da, d1, d2 float64
	moves := !f.on || hz != f.hz
	if moves {
		c := math.Tan(clamp(hz, 0.01, sr*0.49) * math.Pi / sr)
		if !high {
			c = 1 / c
		}
		a0 = 1 / (1 + math.Sqrt2*c + c*c)
		b1, b2 = 2*(1-c*c)*a0, -(1-math.Sqrt2*c+c*c)*a0
		if !high {
			b1 = -b1
		}
		if !f.on {
			f.on, f.a0, f.b1, f.b2 = true, a0, b1, b2
		}
		f.hz = hz
		da, d1, d2 = (a0-f.a0)/steps, (b1-f.b1)/steps, (b2-f.b2)/steps
	}
	mid := 2.0
	if high {
		mid = -2
	}
	for i, in := range x {
		y0 := in + f.b1*f.y1 + f.b2*f.y2
		if heard {
			x[i] = f.a0 * (y0 + mid*f.y1 + f.y2)
		}
		f.y2, f.y1 = f.y1, y0
		if moves && i%3 == 2 {
			f.a0, f.b1, f.b2 = f.a0+da, f.b1+d1, f.b2+d2
		}
	}
	if moves {
		f.a0, f.b1, f.b2 = a0, b1, b2
	}
	if d := f.y1 - f.y1 + f.y2 - f.y2; d != 0 { // no number, or without end
		f.y1, f.y2 = 0, 0
	}
}

// compander is SuperCollider's Compander: it follows the level through a whole block, and
// then plays that block with a gain that goes to what the block's end asks for.
type compander struct {
	max, gain float64
	on        bool
}

// run compresses a block. is has the values of compOptions.
func (k *compander) run(x *[2][blockLen]float64, sides int, is [5]float64, sr float64) {
	threshold, below, above := is[0], is[1], is[2]
	coef := func(t float64) float64 {
		if t <= 0 {
			return 0
		}
		return math.Exp(math.Log(0.1) / (t * sr))
	}
	up, down := coef(is[3]), coef(is[4])
	wanted := func() float64 { return ugens.CompanderGain(k.max, threshold, below, above) }
	follow := func(i int) {
		c := x[0][i]
		if sides == 2 {
			c = (c + x[1][i]) / 2
		}
		if c = math.Abs(c); c < k.max {
			k.max = c + (k.max-c)*down
		} else {
			k.max = c + (k.max-c)*up
		}
	}
	if !k.on { // SuperCollider makes a frame as it starts, and begins again
		k.on = true
		follow(0)
		k.gain = wanted() / blockLen
	}
	for i := range blockLen {
		follow(i)
	}
	to := wanted()
	by := (to - k.gain) / blockLen
	var peak float64
	for c := range sides {
		for _, y := range x[c] {
			peak = max(peak, math.Abs(y))
		}
	}
	most := ugens.CompanderMost(peak, threshold, below, above) // no burst, as in effects/fxdsp3.go
	if to < k.gain {
		most = min(most, max(1, to))
	}
	for i := range blockLen {
		g := min(k.gain+by*float64(i), most)
		for c := range sides {
			x[c][i] *= g
		}
	}
	k.gain = to
}

// stages are the four stages of an envelope at control rate (EnvGen), of one shape.
type stages struct {
	level, time [4]float64
	kr          float64
	shape, i    int
	curve       float64
	seg         ugens.Segments
	done        bool
}

func newStages(kr, first float64, level, time [4]float64, shape int) stages {
	e := stages{level: level, time: time, kr: kr, shape: shape}
	e.seg.Level = first
	return e
}

func (e *stages) next() float64 {
	for e.seg.Count == 0 && !e.done {
		if e.i == len(e.level) {
			e.done = true
			e.seg.Level = e.level[e.i-1]
			break
		}
		e.seg.Begin(e.level[e.i], e.time[e.i]*e.kr, e.shape, e.curve)
		e.i++
	}
	if e.done {
		return e.seg.Level
	}
	return e.seg.Next()
}
