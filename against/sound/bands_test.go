package sound

import (
	"math"
	"testing"
)

// A tone is in its own third of an octave, as loud as it is, on whichever side.
func TestATonesBand(t *testing.T) {
	var was float64
	for side := range 2 {
		x := make([][2]float32, Rate)
		for i := range x {
			x[i][side] = float32(0.5 * math.Sin(2*math.Pi*1000*float64(i)/Rate))
		}
		b := Bands(x)
		for i, hz := range Thirds() {
			if d := b[i] - b[16]; math.Abs(hz-1000) > 1 && d > -60 {
				t.Errorf("side %d: %.0f Hz is %.1f dB from the tone's", side, hz, d)
			}
		}
		if side == 1 && math.Abs(b[16]-was) > 1e-6 {
			t.Errorf("the right is %.3f dB, and the left %.3f", b[16], was)
		}
		was = b[16]
		if d := Whole(x) - 20*math.Log10(0.5/2); math.Abs(d) > 0.01 {
			t.Errorf("as a whole it is %.3f dB out", d)
		}
	}
}
