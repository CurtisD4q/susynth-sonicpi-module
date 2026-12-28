package voices

import (
	"math"
	"testing"
)

// The wave of a mod_ synth turns in the control block that SuperCollider's turns in. Its step is a 32-bit float, so
// after many periods it is not where the time alone would have it: by that, a period of 0.25 s, which is 187.5 blocks,
// would be up again with block 375. A saw begins with its other end.
func TestAModsWaveTurnsWithSuperColliders(t *testing.T) {
	none := func(_ string, d float64) float64 { return d }
	m := newSweep(48000, none)
	var turns []int
	was := 0.0
	for i := range 800 {
		x := m.next()
		if x != was {
			turns = append(turns, i)
		}
		was = x
	}
	exact := []int{}
	was = 0
	for i := range 800 {
		p := float64(i) * 64 / 48000 / 0.25
		x := 0.0
		if p-math.Floor(p) < 0.5 {
			x = 5
		}
		if x != was {
			exact = append(exact, i)
		}
		was = x
	}
	t.Log(turns, exact)
	if len(turns) != len(exact) {
		t.Fatalf("it turns at %v, and by the time alone at %v", turns, exact)
	}
	differ := 0
	for i := range turns {
		if d := turns[i] - exact[i]; d == 1 {
			differ++
		} else if d != 0 {
			t.Errorf("it turns with block %d, and by the time alone with %d", turns[i], exact[i])
		}
	}
	if differ == 0 {
		t.Errorf("it turns as the time alone has it: %v", turns)
	}
	saw := newSweep(48000, func(k string, d float64) float64 {
		if k == "mod_wave" {
			return 0
		}
		return d
	})
	if a, b := saw.next(), saw.next(); a != 0 || b < 4.9 {
		t.Errorf("a saw begins with %g and %g", a, b)
	}
}
