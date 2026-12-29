package voices

import (
	_ "embed"
	"math"
)

// newPiano is Sonic Pi's piano, which is SuperCollider's MdaPiano: fifteen notes of a recorded piano,
// from Paul Kellett's plug-in mda Piano. The nearest is played faster or slower, and goes round its last part for
// as long as the note lasts. A note is one key struck: a control of note: does nothing, as in Sonic Pi.
func newPiano(v *Voice, o func(string, float64) float64) *native {
	unit := func(name string, d float64) float32 { return float32(clamp(o(name, d), 0, 1)) }
	p := newMdaPiano(v.sr, v.note.now, int32(unit("vel", 0.2)*127), float32(o("decay", 0)), unit("hard", 0.5)*6-3,
		float32(o("velcurve", 0.8)), float32(o("stereo_width", 0)))
	return &native{lr: func() (l, r float64) {
		x, y := p.next()
		return float64(x * 60), float64(y * 60)
	}}
}

// pianoWaves are the recordings, one after the other, in 16 bits, low byte first.
//
//go:embed piano.pcm
var pianoWaves string

func pianoWave(i int32) int32 {
	return int32(int16(uint16(pianoWaves[2*i]) | uint16(pianoWaves[2*i+1])<<8))
}

// pianoKeys says which recording is of which note, the highest note it plays, where it is, and how long the part is
// that it goes round.
var pianoKeys = [...]struct{ root, high, pos, end, loop int32 }{
	{36, 37, 0, 36275, 14774},
	{40, 41, 36278, 83135, 16268},
	{43, 45, 83137, 146756, 33541},
	{48, 49, 146758, 204997, 21156},
	{52, 53, 204999, 244908, 17191},
	{55, 57, 244910, 290978, 23286},
	{60, 61, 290980, 342948, 18002},
	{64, 65, 342950, 391750, 19746},
	{67, 69, 391752, 436915, 22253},
	{72, 73, 436917, 468807, 8852},
	{76, 77, 468809, 492772, 9693},
	{79, 81, 492774, 532293, 10596},
	{84, 85, 532295, 560192, 6011},
	{88, 89, 560194, 574121, 3414},
	{93, 999, 574123, 586343, 2399},
}

// mdaPiano is MdaPiano as the design plays it: struck once, and never let go.
type mdaPiano struct {
	delta, frac, pos, end, loop int32
	env, dec                    float32
	ff, f0, f1                  float32 // the muffle filter
	outL, outR                  float32
	comb                        [256]float32 // for stereo_width:
	at, last                    int32
	wide                        float32
}

// newMdaPiano strikes a key. What the design never changes is written in: velhard, muffle and velmuff 0.8, random and
// stretch 0. velocity is 0 to 127, hard -3 to 3.
func newMdaPiano(sr, midi float64, velocity int32, decay, hard, curve, stereo float32) *mdaPiano {
	const velHard, muffle, velMuffle, volume = float32(0.8), float32(0.8), float32(0.8), float32(0.2)
	dur := 1 / sr
	midi = clamp(midi, -100, 200)
	rounded := math.Floor(midi + 0.5)
	tune := float32(midi-rounded) + 0.5
	key := max(0, int32(rounded))
	p := &mdaPiano{last: 0x7F, wide: stereo * stereo}
	if sr > 64000 {
		p.last = 0xFF
	}

	l := tune - 0.5
	if key > 60 {
		l += float32(0.000434) * -0.5 * float32((key-60)*(key-60))
	}
	size := int32(12*hard - 6)
	if velocity > 40 {
		size += int32(float32(0.12) * velHard * float32(velocity-40))
	}
	k := 0
	for k < len(pianoKeys)-1 && key > pianoKeys[k].high+size {
		k++
	}
	g := pianoKeys[k]
	l += float32(key - g.root)
	speed := 22050 * dur * float64(float32(math.Exp(0.05776226505*float64(l))))
	p.delta = int32(clamp(float64(65536*float32(speed)), 0, float64(g.loop)*65536)) // no further than once round
	p.pos, p.end, p.loop = g.pos, g.end, g.loop

	sens := 1 + curve + curve
	if curve < 0.25 {
		sens -= 0.75 - 3*curve
	}
	p.env = (0.5 + sens) * float32(math.Pow(float64(float32(0.0078)*float32(velocity)), float64(sens)))

	l = 50 + muffle*muffle*160 + velMuffle*velMuffle*5*float32(velocity-64)
	l = min(max(l, 55+0.25*float32(key)), 210)
	p.ff = float32(float64(l*l) * dur)

	l = volume * (1.5 - 0.79*p.wide)
	p.outR = l + l*min(0.04*stereo, 0.03)*float32(min(max(key, 12), 108)-60)
	p.outL = l + l - p.outR

	l = 2 * decay
	if l < 1 {
		l += 0.25 - 0.5*decay
	}
	p.dec = float32(math.Exp(-dur * math.Exp(-0.6+0.033*float64(min(max(key, 44), 108))-float64(l))))
	p.next() // SuperCollider works out one frame as it starts a unit, and MdaPiano does not go back
	return p
}

func (p *mdaPiano) next() (l, r float32) {
	if p.env < 1e-15 { // rung out, and slow to work out as its numbers get too small
		return 0, 0
	}
	p.frac += p.delta
	p.pos += p.frac >> 16
	p.frac &= 0xFFFF
	if p.pos > p.end {
		p.pos -= p.loop
	}
	a := pianoWave(p.pos)
	x := p.env * float32(a+(p.frac*(pianoWave(p.pos+1)-a))>>16) / 32768
	p.env *= p.dec
	p.f0 += p.ff * (x + p.f1 - p.f0)
	p.f1 = x
	l, r = p.outL*p.f0, p.outR*p.f0
	p.comb[p.at] = l + r
	p.at = (p.at + 1) & p.last
	x = p.wide * p.comb[p.at]
	return l + x, r - x
}
