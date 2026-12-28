package voices

import "math"

// The synths that are a plain wave, or two of one: made here, by the program's
// own band-limited tables (tables.go). Their names and options are Sonic Pi's.

type wave int

const (
	none wave = iota
	sine
	saw
	square
	tri
	fm
	twoPulses
	twoTris
)

// plain is the wave's next sample, before the envelope, which fm also has as
// its index.
func (v *Voice) plain(env float32) float32 {
	switch v.wave {
	case sine:
		v.phase += v.freq * 2 * math.Pi / v.sr
		return float32(math.Sin(v.phase))
	case tri:
		dt := v.freq / v.sr
		v.phase += dt
		v.phase -= math.Floor(v.phase)
		return float32(triBL(v.phase, dt))
	case square:
		dt := v.freq / v.sr
		v.phase += dt
		v.phase -= math.Floor(v.phase)
		s := float32(-0.6 * pulseRamp(v.phase, dt, v.so.pw)) // high for pulse_width:
		v.lp += 0.35 * (s - v.lp)
		return v.lp
	case fm:
		// Sonic Pi's fm: the modulator is the note divided by divisor, and it
		// swings the carrier by depth times the note's own frequency, shaped
		// by the envelope, which is an index of depth*divisor
		return float32(v.fm(v.so.depth*v.so.divisor*float64(env))) * 0.8
	case twoPulses, twoTris: // detune semitones apart
		dt1, dt2 := v.freq/v.sr, v.freq*math.Pow(2, v.so.detune/12)/v.sr
		v.phase += dt1
		v.phase -= math.Floor(v.phase)
		v.phase2 += dt2
		v.phase2 -= math.Floor(v.phase2)
		var a, b float64
		if v.wave == twoPulses {
			a, b = -pulseRamp(v.phase, dt1, v.so.pw), -pulseRamp(v.phase2, dt2, v.so.dpw)
		} else {
			a, b = triBL(v.phase, dt1), triBL(v.phase2, dt2)
		}
		v.lp += 0.3 * (float32(a+b)*0.5 - v.lp)
		return float32(float64(v.lp) * 1.2)
	}
	dt := v.freq / v.sr // saw
	v.phase += dt
	v.phase -= math.Floor(v.phase)
	v.lp += 0.3 * (float32(rampBL(v.phase, dt)) - v.lp)
	return v.lp
}

// fm is one sample of Sonic Pi's fm at index idx. Its sidebands spread a
// modulator's width apart, out to about (index + 1) of them either side
// (Carson's rule): high notes at a large depth: pass half the sample rate
// and fold back as tones that are not in the note (depth 10 at C7 left
// them 38 dB down). Such a note is made at twice the rate and filtered
// back down; the others, most notes, cost nothing more.
func (v *Voice) fm(idx float64) float64 {
	if !v.fmDone {
		v.fmDone = true
		mod := v.freq / v.so.divisor
		if v.freq+(v.so.depth*v.so.divisor+1)*mod > 0.45*v.sr {
			v.fmDown = newHBDown(halfband(stageTaps(0)))
		}
	}
	at := func(steps float64) float64 {
		v.phase2 += v.freq / v.so.divisor * 2 * math.Pi / v.sr / steps
		v.phase += v.freq * 2 * math.Pi / v.sr / steps
		if v.phase > 2*math.Pi {
			v.phase -= 2 * math.Pi
		}
		if v.phase2 > 2*math.Pi {
			v.phase2 -= 2 * math.Pi
		}
		return math.Sin(v.phase + idx*math.Sin(v.phase2))
	}
	if v.fmDown == nil {
		return at(1)
	}
	v.fmDown.push(at(2))
	v.fmDown.push(at(2))
	return v.fmDown.out()
}
