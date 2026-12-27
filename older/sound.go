package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math"
	"os"
)

const (
	rate  = 48000
	frame = 6 // bytes: two channels of 24 bits
)

// A measure is what is kept of an example's sound.
type measure struct {
	sum    string // SHA-256 of the WAV file
	peak   float64
	second []level
}

// A level is one second of it.
type level struct {
	left, right float64 // as an average (RMS), in dB under full scale
	crc         uint32  // of its bytes
}

func measureWAV(file string) (measure, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return measure{}, err
	}
	if len(b) != 44+seconds*rate*frame || string(b[:4]) != "RIFF" || string(b[36:40]) != "data" ||
		binary.LittleEndian.Uint32(b[24:]) != rate || binary.LittleEndian.Uint16(b[34:]) != 24 {
		return measure{}, fmt.Errorf("%s is not %d seconds of 24-bit stereo at %d", file, seconds, rate)
	}
	m := measure{sum: fmt.Sprintf("%x", sha256.Sum256(b))}
	top := 0.0
	for data := b[44:]; len(data) > 0; data = data[rate*frame:] {
		one := data[:rate*frame]
		var sum [2]float64
		for i := 0; i < len(one); i += 3 {
			v := float64(int32(one[i])<<8|int32(one[i+1])<<16|int32(one[i+2])<<24) / (1 << 31)
			sum[i/3%2] += float64(v * v)
			top = max(top, math.Abs(v))
		}
		m.second = append(m.second, level{db(math.Sqrt(sum[0] / rate)), db(math.Sqrt(sum[1] / rate)), crc32.ChecksumIEEE(one)})
	}
	m.peak = db(top)
	return m, nil
}

// db is a level in dB, no lower than the 24 bits go.
func db(v float64) float64 { return 20 * math.Log10(max(v, 1e-7)) }

func soundTable(names []string, ms []measure) []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, "example\tseconds\tpeak dB\tSHA-256 of the WAV file\n")
	for i, name := range names {
		fmt.Fprintf(&out, "%s\t%d\t%.2f\t%s\n", name, seconds, ms[i].peak, ms[i].sum)
	}
	return out.Bytes()
}

func levelTable(names []string, ms []measure) []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, "example\tsecond\tleft dB\tright dB\tCRC-32\n")
	for i, name := range names {
		for s, l := range ms[i].second {
			fmt.Fprintf(&out, "%s\t%d\t%.2f\t%.2f\t%08x\n", name, s, l.left, l.right, l.crc)
		}
	}
	return out.Bytes()
}
