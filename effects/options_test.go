package effects

import (
	"math"
	"runtime"
	"testing"
	"time"
)

// Whatever number a set gives an option, the effect is made, and made
// again as it plays, in little time and memory. What it sounds like then
// is the set's affair.
func TestNoOptionStopsAnEffect(t *testing.T) {
	in, out := make([]float32, 1024), make([]float32, 1024)
	for i := range in {
		in[i] = float32(math.Sin(float64(i)/9)) * 0.5
	}
	known := map[string][]string{ // the effects that keep their options as fields
		"echo": {"phase", "max_phase", "decay"}, "ping_pong": {"phase", "max_phase", "feedback", "pan_start"}, "reverb": {"mix", "room", "damp"},
	}
	try := func(name, option string, v float64, o map[string]float64) {
		defer func() {
			if e := recover(); e != nil {
				t.Errorf("%s %s %g: %v", name, option, v, e)
			}
		}()
		var was, is runtime.MemStats
		runtime.ReadMemStats(&was)
		start := time.Now()
		o[option] = v
		f := NewFX(name, 48000, o)
		f.Process(out, in)
		o[option] = v / 2
		f.Set(o)
		f.Process(out, in)
		runtime.ReadMemStats(&is)
		if used := (is.TotalAlloc - was.TotalAlloc) >> 20; used > 100 || time.Since(start) > 2*time.Second {
			t.Errorf("%s %s %g: %d MB and %v", name, option, v, used, time.Since(start))
		}
	}
	for _, name := range FXUnits() {
		options := known[name]
		if f, ok := NewFX(name, 48000, nil).(*simpleFX); ok {
			for k := range f.o {
				options = append(options, k)
			}
		} else if options == nil {
			t.Errorf("%s: its options are not known here", name)
		}
		for _, k := range options {
			for _, v := range []float64{0, 1e-9, 1e4, -1e4, 1e9, -1e9, 1e300, -1e300, math.Inf(1), math.Inf(-1), math.NaN()} {
				try(name, k, v, map[string]float64{})
			}
		}
	}
	for _, k := range []string{"pitch", "mix", "window_size", "pitch_dis", "time_dis", "quality"} { // pvshift.go
		for _, v := range []float64{0, 1e4, -1e4, 1e300, -1e300, math.Inf(1), math.NaN()} {
			try("pitch_shift", k, v, map[string]float64{"quality": 1})
		}
	}
}
