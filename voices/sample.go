package voices

import (
	"errors"
	"fmt"

	"github.com/CurtisD4q/susynth-sonicpi-module/samples/flac"
)

// Sample is a recorded sound, one side or two, from -1 to 1. Any number of players
// can play it at a time: it is only read.
type Sample struct {
	Rate        int // frames a second
	Left, Right []float32
	// Right is nil where the sound has one side
}

// ReadSample reads a sample from the FLAC file that Sonic Pi has it as.
func ReadSample(file []byte) (*Sample, error) {
	f, err := flac.Decode(file)
	if err != nil {
		return nil, err
	}
	if f.Channels < 1 || f.Channels > 2 {
		return nil, fmt.Errorf("a sample of %d channels: it has to be one or two", f.Channels)
	}
	if len(f.Samples[0]) < 4 || f.Rate <= 0 {
		return nil, errors.New("a sample with no sound in it")
	}
	side := func(c int) []float32 {
		out := make([]float32, len(f.Samples[c]))
		scale := 1 / float32(int64(1)<<(f.Bits-1))
		for i, x := range f.Samples[c] {
			out[i] = float32(x) * scale
		}
		return out
	}
	s := &Sample{Rate: f.Rate, Left: side(0)}
	if f.Channels == 2 {
		s.Right = side(1)
	}
	return s, nil
}

// Seconds is how long it is, at its own speed.
func (s *Sample) Seconds() float64 { return float64(len(s.Left)) / float64(s.Rate) }
