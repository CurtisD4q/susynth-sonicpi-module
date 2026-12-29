package voices_test

import (
	"encoding/binary"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// A sample played in each of these ways is as loud as in Sonic Pi in every tenth of a second and on
// both sides. testdata/sonicpi-samples.tsv has how loud its compiled players are when SuperCollider
// plays them (go run ./against samples, which compares the sounds themselves).
func TestASampleIsPlayedAsInSonicPi(t *testing.T) {
	b, err := os.ReadFile("testdata/sonicpi-samples.tsv")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]float64{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n")[1:] {
		f := strings.Split(line, "\t")
		for _, x := range f[1:] {
			v, err := strconv.ParseFloat(x, 64)
			if err != nil {
				t.Fatal(err)
			}
			want[f[0]] = append(want[f[0]], v)
		}
	}
	if len(want) != len(voicetest.SampleSettings) {
		t.Errorf("%d settings, and the levels of %d", len(voicetest.SampleSettings), len(want))
	}
	both := map[bool]*voices.Sample{false: voicetest.TestSample(false), true: voicetest.TestSample(true)}
	for _, p := range voicetest.SampleSettings {
		x, err := p.Play(both[p.Stereo])
		if err != nil {
			t.Fatal(p, err)
		}
		is, was := sound.Levels(x), want[p.String()]
		if len(is) != len(was) {
			t.Errorf("%s: %d levels, and not %d", p, len(is), len(was))
			continue
		}
		for i, w := range was {
			if d := is[i] - w; math.Abs(d) > 0.1 && max(is[i], w) > sound.Quiet+10 {
				t.Errorf("%s: %+.2f dB from Sonic Pi's at %.1f s, side %d", p, d, float64(i/2)/10, i%2)
			}
		}
	}
}

// A sample is as loud beside a synth as in Sonic Pi: both have the level of the design and no
// other, and a steady one comes out of the middle at the same part of full as beep.
func TestASampleBesideASynth(t *testing.T) {
	s := &voices.Sample{Rate: voicetest.Rate, Left: make([]float32, voicetest.Rate)}
	for i := range s.Left {
		s.Left[i] = float32(math.Sin(2 * math.Pi * 261.6256 * float64(i) / voicetest.Rate))
	}
	x, err := voicetest.SampleSetting{Amp: 1}.Play(s)
	if err != nil {
		t.Fatal(err)
	}
	var loud float64
	for _, f := range x[4800:40000] {
		loud = max(loud, math.Abs(float64(f[0])))
	}
	if beep := peak(held(t, "beep", 60, nil)); math.Abs(loud-beep) > 0.01 {
		t.Errorf("the sample comes to %.3f, and beep to %.3f", loud, beep)
	}
}

// What cannot be played is an error, and not another sound.
func TestASampleThatCannotBePlayed(t *testing.T) {
	s := voicetest.TestSample(false)
	for _, o := range []map[string]float64{{"rate": 0}, {"attack": math.NaN()}, {"finish": math.Inf(1)}} {
		if _, err := voices.NewPlayer(s, voicetest.Rate, 0, voices.Params{Amp: 1, Opt: o}, 1); err == nil {
			t.Errorf("%v: no error", o)
		}
	}
	if _, err := voices.NewPlayer(nil, voicetest.Rate, 0, voices.Params{Amp: 1}, 1); err == nil {
		t.Error("no sample: no error")
	}
}

// Whatever numbers the options have, the sound is finite and comes to an end.
func TestNoOptionStopsAPlayer(t *testing.T) {
	s := voicetest.TestSample(true)
	names := []string{"rate", "start", "finish", "attack", "decay", "sustain", "release", "attack_level", "sustain_level", "env_curve", "lpf", "hpf", "cutoff",
		"lpf_attack", "lpf_min", "lpf_attack_level", "hpf_max", "hpf_release", "lpf_env_curve", "norm", "compress", "threshold", "slope_below", "slope_above",
		"clamp_time", "relax_time", "pre_amp", "pitch", "pitch_dis", "time_dis", "window_size"}
	for _, k := range names {
		for _, x := range []float64{0, -1, 1e-9, 2, 5, 1e4, -1e4, 1e300, -1e300} {
			if k == "rate" && x == 0 {
				continue
			}
			o := map[string]float64{k: x, "compress": 1}
			if k == "env_curve" {
				o["attack"] = 0.1
			}
			v, err := voices.NewPlayer(s, voicetest.Rate, 0, voices.Params{Amp: 1, Opt: o}, 1)
			if err != nil {
				t.Errorf("%s: %g: %v", k, x, err)
				continue
			}
			for i := 0; i < 5000 && !v.Done(); i++ {
				l, r := v.Next()
				if math.IsNaN(float64(l)+float64(r)) || math.IsInf(float64(l)+float64(r), 0) {
					t.Errorf("%s: %g gives %g, %g", k, x, l, r)
					break
				}
			}
		}
	}
}

// A player waits for its delay, is ended by a kill, and takes no memory as it plays.
func TestAPlayerAsAVoice(t *testing.T) {
	s := voicetest.TestSample(true)
	start := func(delay int) *voices.Player {
		v, err := voices.NewPlayer(s, voicetest.Rate, delay, voices.Params{Amp: 1, Opt: map[string]float64{"norm": 1, "compress": 1, "lpf": 90}}, 1)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	a, b := start(0), start(777)
	for range 777 {
		if l, r := b.Next(); l != 0 || r != 0 {
			t.Fatal("it sounds before its delay is over")
		}
	}
	for i := range 20000 {
		l, r := a.Next()
		if m, n := b.Next(); l != m || r != n {
			t.Fatalf("with a delay it is another sound at %d", i)
		}
	}
	c := voices.NoControl()
	c.Kill = true
	a.Control(c, 100)
	n := 0
	for ; !a.Done(); n++ {
		a.Next()
	}
	if n < 300 || n > 500 { // 100, what is left of a block, and 5 ms
		t.Errorf("a kill after 100 frames ends it after %d", n)
	}
	if n := testing.AllocsPerRun(5000, func() { b.Next() }); n > 0 {
		t.Errorf("it takes memory %g times a frame", n)
	}
}

// Control on a sample does what control on a synth does: a change of level goes over its slide.
func TestControlOnASample(t *testing.T) {
	s := &voices.Sample{Rate: voicetest.Rate, Left: make([]float32, voicetest.Rate)}
	for i := range s.Left {
		s.Left[i] = 1
	}
	v, err := voices.NewPlayer(s, voicetest.Rate, 0, voices.Params{Amp: 1}, 1)
	if err != nil {
		t.Fatal(err)
	}
	c := voices.NoControl()
	c.Amp, c.AmpSlide = 0, 0.2
	v.Control(c, 9600)
	var x []float32
	for range 24000 {
		l, _ := v.Next()
		x = append(x, l)
	}
	for at, want := range map[int]float64{9000: 1, 14400: 0.5, 20000: 0} {
		if is := float64(x[at]) * math.Sqrt2; math.Abs(is-want) > 0.02 {
			t.Errorf("at %d it is at %.3f, and not at %g", at, is, want)
		}
	}
}

// A sample is read from FLAC: here from a file of one frame made by hand, not packed at all.
func TestReadSample(t *testing.T) {
	left, right := make([]int16, 192), make([]int16, 192)
	for i := range left {
		left[i], right[i] = int16(i*100-9000), int16(-i*50)
	}
	s, err := voices.ReadSample(flacOf(left, right))
	if err != nil {
		t.Fatal(err)
	}
	if s.Rate != 44100 || len(s.Left) != 192 || len(s.Right) != 192 {
		t.Fatalf("%d a second, %d and %d frames", s.Rate, len(s.Left), len(s.Right))
	}
	for i := range left {
		if s.Left[i] != float32(left[i])/32768 || s.Right[i] != float32(right[i])/32768 {
			t.Fatalf("at %d: %g, %g", i, s.Left[i], s.Right[i])
		}
	}
	for _, b := range [][]byte{nil, []byte("fLaC"), []byte("RIFF....WAVE")} {
		if _, err := voices.ReadSample(b); err == nil {
			t.Errorf("%q is read", b)
		}
	}
}

// flacOf is a FLAC file with one frame of 192 samples a side, kept as they are.
func flacOf(left, right []int16) []byte {
	info := make([]byte, 34)
	binary.BigEndian.PutUint16(info[0:], 192)
	binary.BigEndian.PutUint16(info[2:], 192)
	// 20 bits of rate, 3 of channels less one, 5 of bits less one, 36 of frames
	binary.BigEndian.PutUint64(info[10:], 44100<<44|1<<41|15<<36|192)
	file := append([]byte("fLaC\x80\x00\x00\x22"), info...)
	// sync; 192 samples and the rate of the file's head; left and right, 16 bits; frame 0
	frame := []byte{0xff, 0xf8, 0x10, 0x18, 0x00}
	frame = append(frame, byte(crc(frame, 0x07, 8)))
	for _, side := range [][]int16{left, right} {
		frame = append(frame, 0x02) // as they are
		for _, x := range side {
			frame = binary.BigEndian.AppendUint16(frame, uint16(x))
		}
	}
	frame = binary.BigEndian.AppendUint16(frame, uint16(crc(frame, 0x8005, 16)))
	return append(file, frame...)
}

func crc(b []byte, poly, bits uint32) (c uint32) {
	for _, x := range b {
		c ^= uint32(x) << (bits - 8)
		for range 8 {
			if c <<= 1; c>>bits != 0 {
				c ^= poly
			}
			c &= 1<<bits - 1
		}
	}
	return c
}

// compress: does not let a burst through as a sound begins, however slow its clamp is.
func TestASamplesCompressorNeverBursts(t *testing.T) {
	for _, stereo := range []bool{false, true} {
		for _, clamp := range []float64{0.01, 0.5} {
			o := map[string]float64{"compress": 1, "slope_below": 0, "clamp_time": clamp}
			v, err := voices.NewPlayer(voicetest.TestSample(stereo), voicetest.Rate, 0, voices.Params{Amp: 1, Opt: o}, 1)
			if err != nil {
				t.Fatal(err)
			}
			var most float64
			for !v.Done() {
				l, r := v.Next()
				most = max(most, math.Abs(float64(l)), math.Abs(float64(r)))
			}
			if most > 2 {
				t.Errorf("clamp_time: %g comes to %g", clamp, most)
			}
		}
	}
}

// A sample that is taken on is where it would be in the sample, and is over as it would be.
func TestASampleThatIsTakenOn(t *testing.T) {
	s := &voices.Sample{Rate: 48000, Left: make([]float32, 96000)}
	for i := range s.Left {
		s.Left[i] = float32(i) / 96000
	}
	for name, opt := range map[string]map[string]float64{"plain": {}, "slower": {"rate": 0.75}, "the other player": {"compress": 0, "pitch": 0, "rate": 1.25, "lpf": 130}} {
		begin := func() *voices.Player {
			p, err := voices.NewPlayer(s, 48000, 0, voices.Params{Amp: 1, Opt: opt}, 1)
			if err != nil {
				t.Fatal(err)
			}
			for range 640 {
				p.Next()
			}
			return p
		}
		all, on := begin(), begin()
		for range 48000 {
			all.Next()
		}
		if !on.Skip(48000) {
			t.Fatalf("%s: it is over", name)
		}
		for i := range 60000 {
			a, _ := all.Next()
			b, _ := on.Next()
			if i > 480 && math.Abs(float64(a-b)) > 2e-3 {
				t.Errorf("%s: %d after it is at %v, want %v", name, i, b, a)
				break
			}
			if i > 480 && all.Done() != on.Done() {
				t.Errorf("%s: over at another time", name)
				break
			}
		}
		if on := begin(); on.Skip(480000) || !on.Done() {
			t.Errorf("%s: it sounds yet when it is over", name)
		}
	}
}
