package play_test

import (
	"archive/zip"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
)

const rate = 48000

func note(voice string, options ...any) lang.Event {
	ev := lang.Event{At: 1, Kind: lang.EventNote, Part: "a", Voice: voice, Pitch: 60, Level: 1, Line: 3}
	for i := 0; i < len(options); i += 2 {
		ev.Options = append(ev.Options, lang.Option{Name: options[i].(string), Value: options[i+1].(float64)})
	}
	return ev
}

// heard is a note's whole sound, asked for so many frames at a time.
func heard(t *testing.T, v voicehelp.Voices, ev lang.Event, chunk int) []float32 {
	t.Helper()
	x, err := v.Start(ev)
	if err != nil {
		t.Fatalf("%s: %v", ev.Voice, err)
	}
	var out []float32
	for more := true; more; {
		if len(out) > 2*60*rate {
			t.Fatalf("%s has no end", ev.Voice)
		}
		b := make([]float32, 2*chunk)
		more = x.Make(b)
		out = append(out, b...)
	}
	return out
}

// A note is the synth's own sound, with the options as the language gives them,
// at its own level, whatever the size it is asked for in.
func TestANoteIsTheSynths(t *testing.T) {
	v := play.New(nil).Open(rate)
	ev := note("saw", "amp", 0.5, "pan", -0.5, "attack", 0.01, "sustain", 0.1, "release", 0.2, "cutoff", 90.0, "env_curve", 3.0)
	got := heard(t, v, ev, 480)
	p := voices.Params{Note: 60, Amp: 0.5, Pan: -0.5, Attack: 0.01, Release: 0.2, Opt: map[string]float64{"cutoff": 90}}
	p.EnvShape, p.EnvCurve = voices.Shape("saw", 3, true)
	want, err := voices.New("saw", rate, 0, int(0.11*rate), p, 1) // a saw leaves nothing to chance
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(got); i += 2 {
		if want.Done() {
			if got[i] != 0 {
				t.Fatalf("it goes on at frame %d", i/2)
			}
			continue
		}
		l, r := want.Next()
		if got[i] != l || got[i+1] != r {
			t.Fatalf("frame %d is %v and %v, want %v and %v", i/2, got[i], got[i+1], l, r)
		}
	}
	if !want.Done() {
		t.Error("it ends before the synth does")
	}
	for _, name := range voices.Names() { // chance too: the same note is the same sound
		a, b := heard(t, v, note(name, "release", 0.2), 480), heard(t, v, note(name, "release", 0.2), 77)
		if n := min(len(a), len(b)); !slices.Equal(a[:n], b[:n]) {
			t.Errorf("%s is another sound when it is asked for in other pieces", name)
		}
		if slices.Max(a) < 0.001 {
			t.Errorf("%s is silent", name)
		}
	}
}

// The level and the filters of Sonic Pi's mixers are the last stage of a part, over all its notes together, and
// what trails off in them comes to an end.
func TestAPartGoesThroughSonicPisMixers(t *testing.T) {
	v := play.New(nil).Open(rate)
	x := make([]float32, 2*8*rate)
	for _, name := range []string{"saw", "beep"} {
		copy32(x, heard(t, v, note(name, "release", 0.5), 480))
	}
	want := slices.Clone(x)
	voices.NewMixer(rate).Process(want)
	stage := v.(voicehelp.Parts).Part()
	for i := 0; i < len(x); i += 2 * 77 {
		stage.Process(x[i:min(i+2*77, len(x))])
	}
	if !slices.Equal(x, want) {
		t.Error("in other pieces it is another sound, or not the mixers'")
	}
	if peak := slices.Max(x); peak < 0.1 || peak > 0.6 {
		t.Errorf("two notes come to %v", peak)
	}
	if x[len(x)-1] != 0 || x[len(x)-2] != 0 {
		t.Error("it never ends")
	}
}

func copy32(to, x []float32) {
	for i, v := range x {
		to[i] += v
	}
}

// A level that a set gives as 0 is silence, and not a level left as it is.
func TestALevelOfNothing(t *testing.T) {
	x := heard(t, play.New(nil).Open(rate), note("beep", "sustain", 0.5, "sustain_level", 0.0, "decay", 0.0, "attack_level", 0.0, "release", 0.1), 480)
	if peak := slices.Max(x); peak > 1e-6 {
		t.Errorf("it is at %v", peak)
	}
}

// What is left out says so and has no name here. It plays nothing else.
func TestWhatIsNotHere(t *testing.T) {
	s := play.New(archive(t, "kick"))
	n := s.Names()
	if slices.Contains(n.Voices, "blade") || !slices.Contains(n.Voices, "tb303") || !slices.Equal(n.Samples, []string{"kick"}) {
		t.Errorf("names: %+v", n)
	}
	sample := func(name string, options ...any) lang.Event {
		ev := note(name, options...)
		ev.Drum = name
		return ev
	}
	for want, ev := range map[string]lang.Event{
		"the synth :blade does not exist":    note("blade"),
		"the sample :bd_haus does not exist": sample("bd_haus"),
		"the sample :kick: rate: is 0":       sample("kick", "rate", 0.0),
		"stretch_mode: is not played yet":    sample("kick", "stretch", 2.0),
	} {
		if v, err := s.Open(rate).Start(ev); err == nil || v != nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v (%v), want %q", err, v, want)
		}
	}
}

// A sample is played by its player, from the archive, with the options as the
// language gives them; those that are not the player's are not its concern.
func TestASample(t *testing.T) {
	samples := archive(t, "kick")
	v := play.New(samples).Open(rate)
	ev := note("kick", "rate", 0.5, "amp", 0.8, "pan", 0.0, "index", 1.0)
	ev.Drum = "kick"
	v.(voicehelp.Preparer).Prepare(ev)
	got := heard(t, v, ev, 480)
	s, err := samples.Get("kick")
	if err != nil {
		t.Fatal(err)
	}
	want, err := voices.NewPlayer(s, rate, 0, voices.Params{Amp: 0.8, Opt: map[string]float64{"rate": 0.5}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	var peak float32
	for i := 0; i < len(got) && !want.Done(); i += 2 {
		if l, _ := want.Next(); got[i] != l {
			t.Fatalf("frame %d is %v, want %v", i/2, got[i], l)
		}
		peak = max(peak, got[i])
	}
	if peak < 0.05 {
		t.Errorf("it is at %v", peak)
	}
}

// archive is an archive with these samples, each a tone of 4 blocks of 192 frames.
func archive(t *testing.T, names ...string) *play.Samples {
	t.Helper()
	file := filepath.Join(t.TempDir(), play.ArchiveName)
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, n := range names {
		w, err := z.Create(n + ".flac")
		if err != nil {
			t.Fatal(err)
		}
		w.Write(flac())
	}
	if z.Close() != nil || f.Close() != nil {
		t.Fatal("the archive is not written")
	}
	s, err := play.OpenSamples(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// flac is a FLAC file of one side, with one frame of 192 samples kept as they are.
func flac() []byte {
	b := []byte("fLaC\x80\x00\x00\x22\x00\xc0\x00\xc0\x00\x00\x00\x00\x00\x00")
	b = binary.BigEndian.AppendUint64(b, 48000<<44|0<<41|15<<36|192)
	b = append(b, make([]byte, 16)...)
	b = append(b, 0xff, 0xf8, 0x1a, 0x08, 0x00) // 192 samples, 48000 a second, one side, 16 bits, frame 0
	crc := byte(0)
	for _, x := range b[len(b)-5:] {
		crc ^= x
		for range 8 {
			if crc&0x80 != 0 {
				crc = crc<<1 ^ 0x07
			} else {
				crc <<= 1
			}
		}
	}
	b = append(b, crc, 0x02) // and the side, word for word
	for i := range 192 {
		b = binary.BigEndian.AppendUint16(b, uint16(int16(20000*math.Sin(2*math.Pi*float64(i)/48))))
	}
	return append(b, 0, 0)
}

// A sample of the person's own is played as Sonic Pi plays one of its own, with its options, at the
// rate its file has.
func TestTheirOwnSampleIsPlayedAsSonicPisAre(t *testing.T) {
	v := play.New(nil).Open(rate).(voicehelp.Sampler)
	x := make([]float32, 22050/10)
	for i := range x {
		x[i] = float32(0.5 * math.Sin(2*math.Pi*441*float64(i)/22050))
	}
	hear := func(options ...any) (out []float32) {
		ev := note("mine", options...)
		ev.Drum = "mine"
		n, err := v.Sample(ev, &voicehelp.Sound{Rate: 22050, Left: x})
		if err != nil {
			t.Fatal(err)
		}
		for more := true; more && len(out) < 4*rate; {
			b := make([]float32, 960)
			more = n.Make(b)
			out = append(out, b...)
		}
		return out
	}
	loud := func(x []float32) (last int, peak float32) {
		for i, v := range x {
			if v > 1e-3 || v < -1e-3 {
				last = i / 2
			}
			peak = max(peak, v, -v)
		}
		return last, peak
	}
	last, peak := loud(hear())
	if math.Abs(float64(last)-0.1*rate) > 200 || peak < 0.3 || peak > 0.51 {
		t.Errorf("it ends at frame %d, and its peak is %v", last, peak)
	}
	if slow, _ := loud(hear("rate", 0.5)); math.Abs(float64(slow)-0.2*rate) > 200 {
		t.Errorf("at rate: 0.5 it ends at frame %d", slow)
	}
	if _, half := loud(hear("amp", 0.5)); math.Abs(float64(half/peak)-0.5) > 0.01 {
		t.Errorf("at amp: 0.5 its peak is %v, and was %v", half, peak)
	}
	if _, shut := loud(hear("lpf", 40.0)); shut > peak/3 {
		t.Errorf("with lpf: 40 its peak is %v, and was %v", shut, peak)
	}
}
