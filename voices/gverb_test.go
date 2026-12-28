package voices

import (
	"math"
	"testing"
)

// The reverb fades by 60 dB in the time it is given, where nothing takes its highs, and its
// two sides are not the same.
func TestGVerb(t *testing.T) {
	const sr = 48000
	for _, seconds := range []float64{1, 3} {
		g := newGVerb(sr, 20, seconds, 0, 0.5, 15, 0, 0, 0.5)
		x := 1.0
		var early, late, apart float64
		for i := range int(seconds * sr) {
			l, r := g.run(x)
			x = 0
			switch at := float64(i) / sr / seconds; {
			case at >= 0.2 && at < 0.3:
				early += l * l
				apart += (l - r) * (l - r)
			case at >= 0.7 && at < 0.8:
				late += l * l
			}
		}
		if db := 10 * math.Log10(late/early); math.Abs(db+30) > 2 {
			t.Errorf("half of %g seconds takes %.1f dB, and not 30", seconds, -db)
		}
		if apart < early/2 {
			t.Error("the two sides are all but the same")
		}
	}
	for n, want := range map[int]int{9882: 9883, 7: 7, 1411: 1409, 2: 2} {
		if p := nearPrime(n); p != want {
			t.Errorf("the prime by %d is %d, and not %d", n, p, want)
		}
	}
}
