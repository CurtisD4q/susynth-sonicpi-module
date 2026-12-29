package ugens

import (
	"math"
	"testing"
)

// A slide goes to where it is to go through what lies between, negative numbers too, whatever its shape.
func TestASlideGoesThroughNegativeValues(t *testing.T) {
	for _, c := range []struct {
		shape         int
		from, to, mid float64
	}{{6, 0, -1, -0.25}, {6, -1, 1, 0}, {6, 1, -1, 0}, {7, 0, -1, -0.125}, {7, -1, 1, 0}, {7, -1, 0, -0.125}, {6, 0, 1, 0.25}, {7, 0, 1, 0.125},
		{2, -0.01, -1, -0.1}, {2, 0, 1, 0.01}, {2, 0, -1, -0.01}, {2, 1, 0, 0.01}} {
		s := NewSlide("pan", c.from, nil)
		s.Change(map[string]float64{"pan": c.to}, map[string]float64{"pan": c.to, "pan_slide": 1, "pan_slide_shape": float64(c.shape)}, 200)
		was := c.from
		for i := range 220 {
			x := s.Next()
			if (x-was)*(c.to-c.from) < -1e-3 || math.Abs(x) > 1.001 {
				t.Errorf("shape %d from %v to %v: it goes from %v to %v at %d", c.shape, c.from, c.to, was, x, i)
			}
			if i == 100 && math.Abs(x-c.mid) > 0.01 {
				t.Errorf("shape %d from %v to %v: half way it is at %v, want %v", c.shape, c.from, c.to, x, c.mid)
			}
			was = x
		}
		if math.Abs(was-c.to) > 1e-9 {
			t.Errorf("shape %d from %v to %v: it ends at %v", c.shape, c.from, c.to, was)
		}
	}
}
