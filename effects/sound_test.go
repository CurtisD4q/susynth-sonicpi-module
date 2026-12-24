package effects

import (
	"crypto/sha256"
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/fpu"
)

var record = flag.Bool("record-sound", false, "write testdata/sound.txt anew: only with the owner's word")

// The sound of every effect is as it was when it left susynth: the same
// input, the same options changed on the way, and every sample that comes
// out, to the bit. testdata/sound.txt holds a hash for each, taken on
// linux/amd64 from code that gave, sample for sample, what the effects
// compiled into susynth gave, with the processor set as susynth's render
// threads set it (kit/fpu). It is not recorded again without its
// owner's word: a change here changes how sets that exist sound.
func TestTheSoundOfEveryEffectIsAsItWas(t *testing.T) {
	// as susynth's render threads run, and as the helper runs each effect:
	// numbers too small to matter are zero
	defer fpu.NoDenormals()()
	const sr, frames, blocks = 48000, 256, 400
	var got []string
	for _, name := range Source.Names() {
		opts := map[string]float64{"cutoff": 1800, "mix": 0.7, "phase": 0.2, "room": 0.6}
		Source.FromHz(name, opts)
		f := Source.New(name, sr, opts)
		if f == nil {
			t.Fatalf("%s is not made", name)
		}
		h := sha256.New()
		in, out := make([]float32, 2*frames), make([]float32, 2*frames)
		var seed uint32 = 12345
		phase := 0.0
		for b := range blocks {
			for i := 0; i < frames; i++ {
				seed = seed*1664525 + 1013904223
				noise := float32(int32(seed>>8)&0xffff-0x8000) / 65536
				phase += 2 * math.Pi * 220 / sr
				var x float32
				if b < blocks/2 { // then silence: what rings on is heard
					x = 0.5*float32(math.Sin(phase)) + 0.2*noise
				}
				in[2*i], in[2*i+1] = x, x*0.7
			}
			if b == blocks/4 {
				change := map[string]float64{"cutoff": 600, "decay": 1.5}
				Source.FromHz(name, change)
				f.Set(change)
			}
			f.Process(out, in)
			var buf [4]byte
			for _, v := range out {
				binary.LittleEndian.PutUint32(buf[:], math.Float32bits(v))
				h.Write(buf[:])
			}
		}
		got = append(got, fmt.Sprintf("%s %x", name, h.Sum(nil)))
	}
	text := strings.Join(got, "\n") + "\n"
	if *record {
		if err := os.WriteFile("testdata/sound.txt", []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile("testdata/sound.txt")
	if err != nil {
		t.Fatal(err)
	}
	wants := strings.Split(strings.TrimSpace(string(want)), "\n")
	if len(wants) != len(got) {
		t.Fatalf("%d effects, and %d were recorded", len(got), len(wants))
	}
	for i, w := range wants {
		if got[i] != w {
			t.Errorf("%s does not sound as it did", strings.Fields(got[i])[0])
		}
	}
}
