package effects

import (
	"math"
	"testing"

	"github.com/CurtisD4q/susynth/kit/audiotest"
)

// throughFX runs a mono signal through effect name with opts, and returns
// the mono result (the two channels averaged) from skip seconds in.
func throughFX(name string, opts map[string]float64, in []float64, skip float64) []float64 {
	l, r := throughFXLR(name, opts, in, skip)
	for i := range l {
		l[i] = (l[i] + r[i]) / 2
	}
	return l
}

// throughFXLR is throughFX, the two channels apart.
func throughFXLR(name string, opts map[string]float64, in []float64, skip float64) (l, r []float64) {
	f := NewFX(name, 48000, opts)
	bi, bo := make([]float32, 960), make([]float32, 960)
	for k := 0; k+480 <= len(in); k += 480 {
		for i := 0; i < 480; i++ {
			bi[2*i], bi[2*i+1] = float32(in[k+i]), float32(in[k+i])
		}
		f.Process(bo, bi)
		for i := 0; i < 480; i++ {
			l, r = append(l, float64(bo[2*i])), append(r, float64(bo[2*i+1]))
		}
	}
	return l[int(48000*skip):], r[int(48000*skip):]
}

// noiseOf is white noise at level a, n samples.
func noiseOf(n int, a float64) []float64 {
	x := make([]float64, n)
	var s uint32 = 99
	for i := range x {
		s ^= s << 13
		s ^= s >> 17
		s ^= s << 5
		x[i] = a * (float64(s)/math.MaxUint32*2 - 1)
	}
	return x
}

// whammy is as Sonic Pi's design has it: for an interval of ratio r it raises the pitch to
// 1 + r times what it was, so that transpose: 12 gives an octave and a fifth, and 0 an octave.
//
// Its grains restart some tens of times a second, and each restart jumps the
// tone's phase by its frequency times the grain's length: on a pure tone
// the partials land beside the note, unless that product is whole. So it is tested on tones whose
// phase comes round whole each grain (200, 240 and 280 Hz with 0.075 s grains), in each
// channel (the two run half a grain apart, and can be in opposite phase).
func TestWhammyIsAsInSonicPi(t *testing.T) {
	for _, tr := range []float64{12, 7, 0, -12} {
		for _, f := range []float64{200, 240, 280} {
			want := f * (1 + math.Pow(2, tr/12))
			l, r := throughFXLR("whammy", map[string]float64{"transpose": tr}, audiotest.Sine(48000, f, 48000*3), 0.5)
			for ch, x := range [][]float64{l, r} {
				if c := cents(pitchNear(x, want), want); math.Abs(c) > 2 {
					t.Errorf("whammy transpose %+.0f on %.0f Hz, channel %d: %+.1f cents from %.0f Hz", tr, f, ch, c, want)
				}
			}
		}
	}
	// its pre_amp: counts twice there
	in := audiotest.Sine(48000, 220, 48000)
	whole, half := audiotest.RMS(throughFX("whammy", nil, in, 0.5)), audiotest.RMS(throughFX("whammy", map[string]float64{"pre_amp": 0.5}, in, 0.5))
	if math.Abs(half/whole-0.25) > 0.001 {
		t.Errorf("with pre_amp: 0.5 there is %.3f of it, and not a quarter", half/whole)
	}
}

// ring_mod adds the sound to the sound times its carrier, as Sonic Pi's design does: a tone
// comes out with the sum and difference of the two either side of it, each half as loud.
func TestRingModIsAsInSonicPi(t *testing.T) {
	f0, fc := 440.0, midicps(30)
	in := audiotest.Sine(48000, f0, 48000*2)
	for i := range in {
		in[i] *= 0.3 // under its limiter
	}
	out := throughFX("ring_mod", map[string]float64{"freq": 30}, in, 0.5)
	at := func(f float64) float64 { return pitchMag(out, f) }
	for _, f := range []float64{f0 + fc, f0 - fc} {
		if r := at(f) / at(f0); math.Abs(r-0.5) > 0.01 {
			t.Errorf("at %.0f Hz there is %.3f of the tone itself, and not a half", f, r)
		}
	}
}

// pitch_shift keeps the level of what it shifts: within 1.2 dB on noise
// and a saw, and within 2 dB on any single tone. (It played noise 5 dB
// quiet and tones 6 to 84 dB: four grains read at fixed offsets added up
// in power, not amplitude, and at some pitches all but cancelled.) The
// tones are irregular in pitch, as music is, so none comes round whole
// between the grains by chance. Unshifted, it is unchanged in level.
func TestPitchShiftKeepsItsLevel(t *testing.T) {
	gain := func(pitch float64, in []float64) float64 {
		out := throughFX("pitch_shift", map[string]float64{"pitch": pitch}, in, 0.5)
		return audiotest.RMS(out) / audiotest.RMS(in[24000:])
	}
	dB := func(g float64) float64 { return 20 * math.Log10(g) }
	for _, p := range []float64{-12, -5, 3, 7, 12} {
		if g := dB(gain(p, noiseOf(48000*3, 0.2))); math.Abs(g) > 1.2 {
			t.Errorf("pitch_shift %+.0f on noise: %+.1f dB", p, g)
		}
		saw := make([]float64, 48000*3)
		for i := range saw {
			for h := 1; h < 40; h++ {
				saw[i] += 0.2 / float64(h) * math.Sin(2*math.Pi*220*float64(h*i)/48000)
			}
		}
		if g := dB(gain(p, saw)); math.Abs(g) > 1.2 {
			t.Errorf("pitch_shift %+.0f on a saw: %+.1f dB", p, g)
		}
		var pw float64
		freqs := []float64{113.7, 187.3, 263.9, 431.1, 707.9, 1123.3, 1777.7}
		for _, f := range freqs {
			g := gain(p, audiotest.Sine(48000, f, 48000*3))
			if math.Abs(dB(g)) > 2 {
				t.Errorf("pitch_shift %+.0f on %.1f Hz: %+.1f dB", p, f, dB(g))
			}
			pw += g * g
		}
		if g := 10 * math.Log10(pw/float64(len(freqs))); math.Abs(g) > 1 {
			t.Errorf("pitch_shift %+.0f on tones: %+.1f dB on average", p, g)
		}
	}
	if g := dB(gain(0, noiseOf(48000*3, 0.2))); math.Abs(g) > 0.5 {
		t.Errorf("pitch_shift 0: %+.1f dB", g)
	}
}

// pitchMag is the strength of the partial nearest f.
func pitchMag(x []float64, f float64) float64 {
	var re, im float64
	for i, v := range x {
		w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(len(x)-1))
		a := 2 * math.Pi * f * float64(i) / 48000
		re += w * v * math.Cos(a)
		im -= w * v * math.Sin(a)
	}
	return math.Hypot(re, im)
}

// pitch_shift at quality: 1 (what a render uses) shifts a tone to its new
// pitch within a cent, at its level within half a dB, and with whatever
// is not the tone 75 dB under it (the grains, 7 to 57); noise keeps its
// level within half a dB (below 10 kHz, so a shift up keeps all of it).
// With pitch_dis: or time_dis:, the grains' own character, it is the
// grain shifter still.
func TestHighQualityPitchShift(t *testing.T) {
	low := noiseOf(48000*4, 0.2)
	var lp butter
	for i := range low {
		low[i] = lp.low(low[i], 9000, 48000)
	}
	shifts, freqs := []float64{-12, -5, 3, 7, 12}, []float64{113.7, 431.1, 1777.7, 5003.1}
	if raceOn {
		shifts, freqs = []float64{-5, 12}, []float64{431.1, 5003.1}
	}
	for _, p := range shifts {
		opts := map[string]float64{"pitch": p, "quality": 1}
		for _, f := range freqs {
			in := audiotest.Sine(48000, f, 48000*4)
			out := throughFX("pitch_shift", opts, in, 1)
			want := f * math.Pow(2, p/12)
			if c := cents(pitchNear(out[:131072], want), want); math.Abs(c) > 1 {
				t.Errorf("quality 1, pitch %+.0f on %.1f Hz: %+.1f cents", p, f, c)
			}
			if g := 20 * math.Log10(audiotest.RMS(out)/audiotest.RMS(in[48000:])); math.Abs(g) > 0.5 {
				t.Errorf("quality 1, pitch %+.0f on %.1f Hz: %+.2f dB", p, f, g)
			}
			if c := audiotest.Inharmonic(out[:131072], 48000, want, 20000); c < 75 {
				t.Errorf("quality 1, pitch %+.0f on %.1f Hz: the rest only %.0f dB under", p, f, c)
			}
		}
		if g := 20 * math.Log10(audiotest.RMS(throughFX("pitch_shift", opts, low, 1))/audiotest.RMS(low[48000:])); math.Abs(g) > 0.5 {
			t.Errorf("quality 1, pitch %+.0f on noise: %+.2f dB", p, g)
		}
	}
	if _, ok := NewFX("pitch_shift", 48000, map[string]float64{"quality": 1, "time_dis": 0.1}).(*pvShift); ok {
		t.Error("with time_dis: the grains' character was lost")
	}
	if l := NewFX("pitch_shift", 48000, map[string]float64{"quality": 1}).(interface{ Latency() int }).Latency(); l != pvLatency {
		t.Errorf("reports %d samples of delay, want %d", l, pvLatency)
	}
}
