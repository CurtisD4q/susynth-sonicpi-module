package voices

import (
	"math"
	"testing"
)

// The lowest sounds are turned down as much as in Sonic Pi's main mixer, by what
// THIRD-PARTY.md says of it, and a level that is held does not get through.
func TestTheBassIsAsInTheMainMixer(t *testing.T) {
	const rate = 48000
	for freq, down := range map[float64]float64{27.5: 8.3, 32.7: 5.9, 50: 2.5, 100: 0.6, 220: 0.1, 5000: 0} {
		b := NewBass(rate)
		var peak [2]float64
		for i := range 2 * rate {
			x := math.Sin(2 * math.Pi * freq * float64(i) / rate)
			l, r := b.Run(float32(x), float32(-x/2))
			if i > rate {
				peak[0], peak[1] = max(peak[0], float64(l)), max(peak[1], float64(r))
			}
		}
		if got := -20 * math.Log10(peak[0]); math.Abs(got-down) > 0.06 || math.Abs(peak[1]-peak[0]/2) > 1e-3 {
			t.Errorf("%g Hz is %.2f dB down, want %g (%v)", freq, got, down, peak)
		}
	}
	b := NewBass(rate)
	var l float32
	for range rate {
		l, _ = b.Run(1, 1)
	}
	if math.Abs(float64(l)) > 1e-4 {
		t.Errorf("a held level is at %v", l)
	}
}
