package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	rate  = 48000
	frame = 6 // bytes: two channels of 24 bits
)

// measureWAV is a sound's checksum, and the list of its levels: each second's
// average (RMS), left and right, in dB under full scale.
func measureWAV(file string) (sum string, levels []byte, err error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", nil, err
	}
	if len(b) != 44+seconds*rate*frame || string(b[:4]) != "RIFF" || string(b[36:40]) != "data" ||
		binary.LittleEndian.Uint32(b[24:]) != rate || binary.LittleEndian.Uint16(b[34:]) != 24 {
		return "", nil, fmt.Errorf("%s is not %d seconds of 24-bit stereo at %d", file, seconds, rate)
	}
	var list bytes.Buffer
	fmt.Fprintf(&list, "second\tleft dB\tright dB\n")
	for s := range seconds {
		one := b[44+s*rate*frame:][:rate*frame]
		var sum [2]float64
		for i := 0; i < len(one); i += 3 {
			v := float64(int32(one[i])<<8|int32(one[i+1])<<16|int32(one[i+2])<<24) / (1 << 31)
			sum[i/3%2] += float64(v * v)
		}
		fmt.Fprintf(&list, "%d\t%.2f\t%.2f\n", s, db(math.Sqrt(sum[0]/rate)), db(math.Sqrt(sum[1]/rate)))
	}
	return sumOf(b), list.Bytes(), nil
}

// db is a level in dB, no lower than the 24 bits go.
func db(v float64) float64 { return 20 * math.Log10(max(v, 1e-7)) }

func sumOf(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

// sumsOf are the checksums of the lists in dir, one for each example.
func sumsOf(names []string, dir string) ([]string, error) {
	out := make([]string, len(names))
	for i, name := range names {
		b, err := os.ReadFile(filepath.Join(dir, name+".tsv"))
		if err != nil {
			return nil, err
		}
		out[i] = sumOf(b)
	}
	return out, nil
}

func sumTable(what string, names, sums []string) []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, "example\tSHA-256 of %s\n", what)
	for i, name := range names {
		fmt.Fprintf(&out, "%s\t%s\n", name, sums[i])
	}
	return out.Bytes()
}

// readSums is a list of checksums, by example: one for every example, or an
// error.
func readSums(file string) (map[string]string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	sums := map[string]string{}
	for i, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if i == 0 {
			continue // what the columns are
		}
		name, sum, _ := strings.Cut(l, "\t")
		if len(sum) != 2*sha256.Size || sums[name] != "" {
			return nil, fmt.Errorf("%s, line %d: not an example and its checksum, or one that is there already", file, i+1)
		}
		sums[name] = sum
	}
	if len(sums) != examples {
		return nil, fmt.Errorf("%s has %d examples, not %d", file, len(sums), examples)
	}
	return sums, nil
}
