package voices_test

import (
	"math"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// A note with no attack: starts as Sonic Pi's does: nothing for a control block, and up over the next, in
// a straight line. It has no other shortest attack, and no shortest release either.
func TestANoteWithNoAttack(t *testing.T) {
	// a quarter of a cycle on, a slow beep is all but level
	v, err := voices.New("beep", voicetest.Rate, 0, 0, voices.Params{Note: -20, Amp: 1, EnvShape: 1, Opt: map[string]float64{"phase_offset": 0.25}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	var x []float64
	for !v.Done() {
		l, _ := v.Next()
		x = append(x, float64(l)*math.Sqrt2)
	}
	// up over the 2nd block, held over two (its decay and sustain have one each), down over the 5th
	if len(x) < 5*64 || len(x) > 6*64 {
		t.Fatalf("it is %d frames long", len(x))
	}
	for at, want := range map[int]float64{0: 0, 63: 0, 64: 0, 96: 0.5, 128: 1, 160: 1, 200: 1, 288: 0.5} {
		if math.Abs(x[at]-want) > 0.03 {
			t.Errorf("frame %d is at %.3f, and not at %g", at, x[at], want)
		}
	}
}

// A part's sound goes through Sonic Pi's mixers: 0.3 of it is left, but for what they take of the lowest.
func TestAPartGoesThroughTheMixers(t *testing.T) {
	gain := func(hz float64) float64 {
		x := make([]float32, 4*voicetest.Rate)
		for i := range len(x) / 2 {
			x[2*i] = float32(math.Sin(2 * math.Pi * hz * float64(i) / voicetest.Rate))
			x[2*i+1] = -x[2*i]
		}
		m := voices.NewMixer(voicetest.Rate)
		for i := 0; i < len(x); i += 2 * 100 { // in pieces that are not control blocks
			m.Process(x[i:min(len(x), i+2*100)])
		}
		var p float64
		for i := len(x) / 2; i < len(x); i += 2 {
			if x[i] != -x[i+1] {
				t.Fatal("the two sides are not taken alike")
			}
			p += float64(x[i]) * float64(x[i])
		}
		return 10*math.Log10(2*p/float64(len(x)/4)) - 20*math.Log10(voices.RunLevel)
	}
	for hz, want := range map[float64]float64{27.5: -8.3, 32.7: -5.9, 50: -2.5, 100: -0.6, 220: -0.1, 1000: 0} {
		if g := gain(hz); math.Abs(g-want) > 0.15 {
			t.Errorf("at %g Hz %.2f dB, and not %g", hz, g, want)
		}
	}
	// two parts through one each are as their sum through one
	a, b, both := make([]float32, 9600), make([]float32, 9600), make([]float32, 9600)
	for i := range a {
		a[i], b[i] = float32(math.Sin(float64(i)*0.013)), float32(math.Sin(float64(i)*0.31))
		both[i] = a[i] + b[i]
	}
	for _, x := range [][]float32{a, b, both} {
		voices.NewMixer(voicetest.Rate).Process(x)
	}
	for i := range both {
		if math.Abs(float64(a[i]+b[i]-both[i])) > 1e-6 {
			t.Fatalf("at %d the parts come to %g, and their sum to %g", i, a[i]+b[i], both[i])
		}
	}
}

// What is no number, or without end, is silence in the mixer, and is forgotten.
func TestABrokenSoundDoesNotSilenceTheMixer(t *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.MaxFloat32} {
		m := voices.NewMixer(48000)
		x := make([]float32, 2*48000)
		for i := range x {
			x[i] = float32(math.Sin(float64(i/2) / 20))
		}
		x[1000], x[1001] = float32(bad), float32(bad)
		m.Process(x)
		var late float64
		for i, v := range x {
			if v != v || math.IsInf(float64(v), 0) {
				t.Fatalf("%g comes out as %g", bad, v)
			}
			if i > len(x)-4000 {
				late = max(late, float64(v))
			}
		}
		if bad != math.MaxFloat32 && math.Abs(late-voices.RunLevel) > 0.01 {
			t.Errorf("after %g it is at %g", bad, late)
		}
	}
}

// A control of amp: or pan: with no slide goes to the new level over one control block, as in Sonic Pi, and so does not
// click; with one it takes as long as the slide.
func TestAControlWithoutASlideDoesNotJump(t *testing.T) {
	const at = 1000
	play := func(c voices.Control) (l, r []float32) {
		v, err := voices.New("beep", 48000, 0, 48000, voices.Params{Note: 0, Amp: 1, Opt: map[string]float64{"phase_offset": 0.25}}, 1) // all but level
		if err != nil {
			t.Fatal(err)
		}
		v.Control(c, at)
		for range 9000 {
			a, b := v.Next()
			l, r = append(l, a), append(r, b)
		}
		return l, r
	}
	still, _ := play(voices.NoControl())
	ratio := func(x []float32, i int) float64 { return float64(x[i] / still[i]) }
	c := voices.NoControl()
	c.Amp = 0.5
	l, _ := play(c)
	from := (at/64 + 2) * 64 // it is heard of as a control block begins, and goes to its new value over the next
	for i, want := range map[int]float64{from: 1, from + 32: 0.75, from + 64: 0.5, from + 3000: 0.5} {
		if got := ratio(l, i); math.Abs(got-want) > 0.001 {
			t.Errorf("amp: is at %g on frame %d, want %g", got, i, want)
		}
	}
	c = voices.NoControl()
	c.Pan = 1
	l, r := play(c)
	if a, b := ratio(l, from+32), ratio(r, from+64); math.Abs(a-0.5) > 0.001 || math.Abs(b-math.Sqrt2) > 0.001 {
		t.Errorf("pan: %g halfway on the left, and %g at the end on the right", a, b)
	}
	c = voices.NoControl()
	c.Amp, c.AmpSlide = 0, 0.1
	if l, _ = play(c); math.Abs(ratio(l, from+2400)-0.5) > 0.02 || ratio(l, from+4900) != 0 {
		t.Errorf("a slide of 0.1 s is at %g halfway, and at %g after", ratio(l, from+2400), ratio(l, from+4900))
	}
}

// The organ's pan is inside its drive, as in its design: both sides are bent as they are after it. The levels are Sonic Pi's
// own, with the rotary speaker off, which leaves nothing to chance.
func TestTheOrgansDriveComesAfterItsPan(t *testing.T) {
	for pan, want := range map[float64][2]float64{0: {0.31632993, 0.31632993}, 1: {0, 0.43316874}} {
		v, err := voices.New("organ_tonewheel", 48000, 0, 48000, voices.Params{Note: 60, Amp: 1, Pan: pan, Release: 0.01, Opt: map[string]float64{"rs_freq": 0}}, 1)
		if err != nil {
			t.Fatal(err)
		}
		var most [2]float64
		for !v.Done() {
			l, r := v.Next()
			most[0], most[1] = max(most[0], float64(l)), max(most[1], float64(r))
		}
		for i := range want {
			if math.Abs(most[i]-want[i]) > 0.0005 {
				t.Errorf("pan %g, side %d: at %.4f, want %.4f", pan, i, most[i], want[i])
			}
		}
	}
}
