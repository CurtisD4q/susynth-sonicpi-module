package voices

import "math"

// Envelope is Sonic Pi's envelope, which SuperCollider's EnvGen makes at control rate: it has a level for
// each control block of 64 frames, and the sound goes to that over the block. So a note is silent for its first
// block and rises over the second, where a set gives it no attack:. That is what keeps such a note from
// clicking in Sonic Pi, and nothing else does.
type Envelope struct {
	st      stages
	now, by float64
	level   float64 // as the last block ended
	i       int     // frames into the block
	last    bool    // the block that ends the note
	done    bool
}

// EnvTimes are an envelope's times in seconds and its levels. A level of 0
// means its default: 1 for attack and sustain, and the sustain level for
// decay (as in Sonic Pi). Use a tiny value for a level that really is 0.
type EnvTimes struct {
	Attack, Decay, Sustain, Release       float64
	AttackLevel, DecayLevel, SustainLevel float64
	// Shape is SuperCollider's envelope shape for every move (1 linear, 2
	// exponential, 3 sine, 4 welch, 5 custom with Curve, 6 squared, 7
	// cubed); 0 is 1.
	Shape int
	Curve float64
}

// NewEnvelope builds an envelope at sample rate sr.
func NewEnvelope(sr float64, e EnvTimes) Envelope {
	al, sl := orOne(e.AttackLevel), orOne(e.SustainLevel)
	dl := e.DecayLevel
	if dl == 0 {
		dl = sl
	}
	t := func(s float64) float64 { return float64(float32(clamp(s, 0, 3600))) }
	st := newStages(sr/blockLen, 0, [4]float64{al, dl, sl, 0}, [4]float64{t(e.Attack), t(e.Decay), t(e.Sustain), t(e.Release)}, e.Shape)
	st.curve = e.Curve
	return Envelope{st: st}
}

func orOne(v float64) float64 {
	if v == 0 {
		return 1
	}
	return math.Max(0, v)
}

// Done reports that the release has finished.
func (e *Envelope) Done() bool { return e.done }

// Next returns the level for this frame and moves on one.
func (e *Envelope) Next() float32 {
	if e.done {
		return 0
	}
	if e.i == 0 {
		to := e.st.next()
		e.now, e.by, e.level = e.level, (to-e.level)/blockLen, to
		e.last = e.st.done
	}
	x := e.now
	e.now += e.by
	if e.i++; e.i == blockLen {
		e.i, e.done = 0, e.last
	}
	return float32(x)
}

// shapeAt is the level a SuperCollider envelope segment has pos (0..1) of the
// way from one level to the next.
func shapeAt(shape int, curve, from, to, pos float64) float64 {
	switch shape {
	case 2: // exponential
		a, b := math.Max(from, 1e-4), math.Max(to, 1e-4)
		return a * math.Pow(b/a, pos)
	case 3: // sine
		return from + (to-from)*(0.5-0.5*math.Cos(math.Pi*pos))
	case 4: // welch
		if from < to {
			return from + (to-from)*math.Sin(math.Pi/2*pos)
		}
		return to - (to-from)*math.Sin(math.Pi/2*(1-pos))
	case 5: // custom curve
		if math.Abs(curve) < 0.001 {
			return from + (to-from)*pos
		}
		return from + (to-from)*(1-math.Exp(curve*pos))/(1-math.Exp(curve))
	case 6: // squared
		a, b := math.Sqrt(math.Max(from, 0)), math.Sqrt(math.Max(to, 0))
		x := a + (b-a)*pos
		return x * x
	case 7: // cubed
		a, b := math.Cbrt(math.Max(from, 0)), math.Cbrt(math.Max(to, 0))
		x := a + (b-a)*pos
		return x * x * x
	}
	return from + (to-from)*pos
}
