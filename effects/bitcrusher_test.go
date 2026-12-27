package effects

import (
	"math"
	"testing"
)

// crushed is what bitcrusher makes of in, the same in both channels, given
// to it in blocks of a length that fits nothing.
func crushed(t *testing.T, sr float64, in []float64, o map[string]float64) []float64 {
	t.Helper()
	f := NewFX("bitcrusher", sr, o)
	st := make([]float32, 2*len(in))
	for i, x := range in {
		st[2*i], st[2*i+1] = float32(x), float32(-x)
	}
	got := make([]float32, len(st))
	for at := 0; at < len(st); at += 2 * 77 {
		end := min(len(st), at+2*77)
		f.Process(got[at:end], st[at:end])
	}
	out := make([]float64, len(in))
	for i := range out {
		out[i] = float64(got[2*i])
		if got[2*i+1] != -got[2*i] {
			t.Fatalf("frame %d: left %g, right %g: the channels are not treated alike", i, got[2*i], got[2*i+1])
		}
	}
	return out
}

func sweep(n int) []float64 {
	x := make([]float64, n)
	for i := range x {
		x[i] = 0.9 * math.Sin(float64(i)*0.02+float64(i*i)*1e-6)
	}
	return x
}

// It gives what the maths says: sample k is taken at the first frame at or
// after k*N, held to the next, and is the nearest whole number of steps.
func TestBitcrusherIsItsMaths(t *testing.T) {
	const sr = 48000
	in := sweep(sr / 2)
	for _, c := range []struct{ rate, bits float64 }{{10000, 8}, {4000, 4}, {24000, 8}, {48000, 3}, {96000, 6}, {11025, 5.5}, {8000, 1}, {7000, 40}} {
		got := crushed(t, sr, in, map[string]float64{"sample_rate": c.rate, "bits": c.bits})
		hold, step := math.Max(1, sr/c.rate), 2/math.Pow(2, c.bits)
		k := 0
		for i := range in {
			for float64(k+1)*hold <= float64(i)+1e-6 {
				k++
			}
			x := float64(float32(in[int(math.Ceil(float64(k)*hold-1e-6))]))
			want := x
			if c.bits < 32 {
				want = step * math.Round(x/step)
			}
			if math.Abs(got[i]-want) > 1e-6 {
				t.Errorf("rate %g, bits %g: frame %d is %g, and the maths says %g", c.rate, c.bits, i, got[i], want)
				break
			}
		}
	}
}

// The low-pass: nothing at 0, and with a cutoff half the power at that note,
// nearly all well below it, and 12 dB less for each octave above it.
func TestBitcrusherCutoff(t *testing.T) {
	const sr = 48000
	level := func(hz, cutoff float64) float64 {
		in := make([]float64, sr)
		for i := range in {
			in[i] = 0.5 * math.Sin(2*math.Pi*hz*float64(i)/sr)
		}
		sum := 0.0
		for _, y := range crushed(t, sr, in, map[string]float64{"sample_rate": sr, "bits": 32, "cutoff": cutoff})[sr/2:] {
			sum += y * y
		}
		return 10 * math.Log10(sum/(sr/2)/0.125)
	}
	for _, c := range []struct{ hz, cutoff, db, near float64 }{{440, 0, 0, 0.01}, {440, 69, -3.01, 0.05}, {55, 69, 0, 0.05}, {1760, 69, -24.1, 0.3}} {
		if db := level(c.hz, c.cutoff); math.Abs(db-c.db) > c.near {
			t.Errorf("%g Hz with cutoff %g: %.2f dB, want %.2f", c.hz, c.cutoff, db, c.db)
		}
	}
}

// A rate that changes as it plays is heard from there on, and silence stays
// silence.
func TestBitcrusherChanges(t *testing.T) {
	f := NewFX("bitcrusher", 48000, map[string]float64{"sample_rate": 1, "bits": 32})
	in, out := make([]float32, 200), make([]float32, 200)
	for i := range in {
		in[i] = float32(i/2) / 200
	}
	f.Process(out, in)
	if out[198] != in[0] {
		t.Errorf("held for a second: %g", out[198])
	}
	f.Set(map[string]float64{"sample_rate": 48000})
	f.Process(out, in)
	if out[198] != in[198] {
		t.Errorf("at the sound's own rate: %g, want %g", out[198], in[198])
	}
	for _, y := range crushed(t, 48000, make([]float64, 1000), nil) {
		if y != 0 {
			t.Fatal("silence is not silent")
		}
	}
}
