package effects

import "math"

// autotuner is Sonic Pi's (autotuner.sc), after PitchShiftPA by Marcin Pączkowski: SuperCollider's Pitch follows
// the pitch of what comes in, its two sides added up. An Impulse at the pitch that is wanted starts grains, each of
// them grains_period cycles long, and a GrainBuf reads them from the same place in the cycle, so that they join.
// Reading them faster or slower (formant_ratio) moves the formants and not the pitch.
//
// It goes by control blocks: the pitch is that of the whole block, so its sound is a block late (latency).
type autotune struct {
	sr, rate float64 // of samples, and of blocks
	in       [krBlock]float32
	out      [krBlock]float32
	pos      int

	pitch *pitchFollower
	ring  []float32 // what came in
	w     int

	saw        float64 // the place in the cycle, -1 to 1
	mul, by    ramp    // of what the grains are behind
	lag        float64 // the correction in semitones, after retune:
	phase, inc float64 // of the Impulse
	noise      float64 // time_dispersion's, and how many blocks it lasts
	noiseFor   int
	rng        uint64
	trig       bool
	grains     []tuneGrain
}

// tuneGrain is a grain of GrainBuf's: where it reads, and its window, the square of a sine that is worked out from
// the two values before.
type tuneGrain struct {
	phase, rate float64
	b1, y1, y2  float64
	left        int
}

const (
	atRing   = 1 << 19 // the longest ring there is, in samples
	atGrains = 512     // GrainBuf plays one fewer than this at once
	atOver   = 32      // the most grains over one another, where grains_period is over 4: with more it is only louder, and slower
)

// autotuneRing is how many samples the ring has.
func autotuneRing(sr, minHz, maxFormant float64) int {
	n := float64(float32(float32(sr)*float32(1/max(minHz, 0.01)))*float32(max(maxFormant, 0.01)) + krBlock)
	return int(clamp(math.Ceil(n), 2*krBlock, atRing))
}

func newAutotune(sr float64, ring int) *autotune {
	return &autotune{sr: sr, rate: sr / krBlock, pitch: newPitchFollower(sr), ring: make([]float32, ring), rng: 88172645463325252}
}

func (a *autotune) latency() int { return krBlock }

type tuneOpts struct {
	note, formant, minHz, maxFormant, period, transpose, retune, strength, dispersion float64
}

// run works out n samples. SuperCollider works out one as an effect starts, and then the first again.
func (a *autotune) run(o tuneOpts, hz float32, n int, first bool) {
	hz = max(hz, float32(max(o.minHz, 0.01)))
	midi := float32(math.Log2(float64(hz*float32(1.0/440))))*12 + 69
	target := float32(math.Floor(float64(midi) + 0.5))
	if o.note >= 1 {
		target = float32(o.note)
	}
	fix := float64((target - midi) * float32(clamp(o.strength, 0, 1)))
	b1 := 0.0
	if o.retune > 0 && !first {
		b1 = math.Exp(math.Log(0.001) / (o.retune * a.rate))
	}
	a.lag = fix + b1*(a.lag-fix)
	ratio := func(semitones float64) float32 {
		return float32(math.Pow(2, float64(float32(semitones)*float32(1.0/12))))
	}
	want := hz * (ratio(a.lag) * ratio(clamp(o.transpose, -120, 120)))

	cycle := 1 / hz
	length := float32(min(o.period, max(4, float64(atOver*hz/want)))) * cycle
	top := float32(max(o.maxFormant, 0.01))
	formant := min(max(float32(o.formant), 1/top), top)
	half, behind := float64(cycle*0.5), float64((max(formant, 1)-1)*length)
	if a.noiseFor--; a.noiseFor <= 0 {
		a.noiseFor = max(1, int(a.rate/max(float64(want), 0.001)))
		a.rng ^= a.rng << 13
		a.rng ^= a.rng >> 7
		a.rng ^= a.rng << 17
		a.noise = 2*float64(a.rng>>11)/(1<<53) - 1
	}
	inc := float64((float32(a.noise)*float32(o.dispersion) + want) * float32(1/a.sr))
	if first {
		a.inc = inc
	}
	a.mul.set(half)
	a.by.set(behind)
	slope := (inc - a.inc) / krBlock

	frames := float32(len(a.ring))
	seconds := frames / float32(a.sr)
	step := float64(hz * float32(2/a.sr))
	if first {
		a.saw, a.phase = 1, 1
		if inc < 0 {
			a.phase = 0
		}
	}
	saw, phase, now := a.saw, a.phase, a.inc
	for i := range n {
		a.ring[(a.w+i)%len(a.ring)] = a.in[i]
	}
	clear(a.out[:])
	live := a.grains[:0]
	for _, g := range a.grains {
		if g.play(a.ring, a.out[:n]); g.left > 0 {
			live = append(live, g)
		}
	}
	a.grains = live
	for i := range n {
		m := a.mul.next()
		late := float32(saw*m+m) + float32(a.by.next())
		if saw += step; saw >= 1 {
			saw -= 2
		}
		at := float32((a.w+i)%len(a.ring))/frames - late/seconds
		hit := phase >= 1 && now >= 0 || phase <= 0 && now < 0
		if hit {
			phase -= math.Floor(phase)
			if now < 0 && phase == 0 {
				phase = 1
			}
		}
		now += slope
		phase += now
		if hit && !a.trig && len(a.grains)+1 < atGrains {
			counter := max(4, float64(length)*a.sr)
			w := math.Pi / counter
			g := tuneGrain{phase: float64(at * frames), rate: float64(formant), b1: 2 * math.Cos(w), y1: math.Sin(w), left: int(counter)}
			if g.play(a.ring, a.out[i:n]); g.left > 0 {
				a.grains = append(a.grains, g)
			}
		}
		a.trig = hit
	}
	if !first {
		a.w = (a.w + n) % len(a.ring)
		a.saw, a.phase, a.inc = saw, phase, inc
	}
}

func (g *tuneGrain) play(ring, out []float32) {
	n, end := min(g.left, len(out)), float64(len(ring))
	for i := range n {
		if g.phase >= end || g.phase < 0 {
			g.phase -= end * math.Floor(g.phase/end)
			if g.phase >= end { // a hair under 0 rounds to it
				g.phase = 0
			}
		}
		k := int(g.phase)
		b, c := ring[k], ring[0]
		if k+1 < len(ring) {
			c = ring[k+1]
		}
		amp := float32(g.y1 * g.y1)
		out[i] += float32(float64(amp) * (float64(b) + (g.phase-float64(k))*float64(c-b)))
		g.y1, g.y2 = g.b1*g.y1-g.y2, g.y1
		g.phase += g.rate
	}
	g.left -= n
}

func init() {
	defFX("autotuner", 1, map[string]float64{"note": 0, "formant_ratio": 1, "min_freq": 10, "max_formant_ratio": 10,
		"grains_period": 2, "transpose": 0, "retune": 0, "strength": 1, "time_dispersion": 0},
		func(sr float64) any { return newAutotune(sr, autotuneRing(sr, 10, 10)) },
		func(f *simpleFX, out, in []float32) {
			a := f.st.(*autotune)
			o := tuneOpts{f.g("note"), f.g("formant_ratio"), f.g("min_freq"), f.g("max_formant_ratio"), clamp(f.g("grains_period"), 0, 1000),
				f.g("transpose"), f.g("retune"), f.g("strength"), f.g("time_dispersion")}
			if n := autotuneRing(f.sr, o.minHz, o.maxFormant); n != len(a.ring) {
				*a = *newAutotune(f.sr, n) // Sonic Pi's stays as it was made; here a set can change it, and it begins anew
			}
			for i := 0; i+1 < len(in); i += 2 {
				out[i] = a.out[a.pos]
				out[i+1] = out[i]
				a.in[a.pos] = in[i] + in[i+1]
				if a.pos++; a.pos == krBlock {
					a.pos = 0
					if a.pitch.fresh() {
						a.run(o, 0, 1, true)
					}
					a.run(o, a.pitch.run(a.in[:]), krBlock, false)
				}
			}
		})
}
