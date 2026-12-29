package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

// server plays Sonic Pi's compiled designs on SuperCollider's scsynth, not as they sound but
// as fast as it can, into a file.
type server struct {
	scsynth  string // the program
	plugins  string // its folders of plug-ins; "" is where it looks by itself
	compiled string // Sonic Pi's folder of compiled designs
	work     string // a folder to write in
	samples  string // a folder with Sonic Pi's samples; "" is that there is none
	only     string // with slides: how the settings begin that are to be played; "" is all
	sonicpi  string // with examples: a folder with Sonic Pi's etc
	reader   string // and the language, built
	archive  string // and the module's samples, packed
	wav      string // a folder to keep the sounds in, to listen to; "" is not to
}

// A play is one design started at a time, in seconds, with its options.
type play struct {
	at     float64
	design string
	opt    map[string]float64
	set    []change // what is changed as it sounds
}

type change struct {
	at  float64
	opt map[string]float64
}

const rate = 48000

// A packet is a message to scsynth at a time, in seconds.
type packet struct {
	at  float64
	msg []byte
}

// render plays them for a number of seconds, and gives the two channels. in, if
// there is any, is the sound on the bus that inBus names. buffers are sound files
// that a design can play, the first of them as buffer 0.
func (s server) render(seconds float64, plays []play, in [][2]float32, buffers []string) ([][2]float32, error) {
	var score []packet
	seen := map[string]bool{}
	for i, b := range buffers {
		score = append(score, packet{0, message("/b_allocRead", int32(i), b, int32(0), int32(0))})
	}
	for i, p := range plays {
		if !seen[p.design] {
			seen[p.design] = true
			path, err := s.design(p.design)
			if err != nil {
				return nil, err
			}
			score = append(score, packet{0, message("/d_load", path)})
		}
		id := int32(1000 + i)
		score = append(score, packet{p.at, message("/s_new", append([]any{p.design, id, int32(1), int32(0)}, options(p.opt)...)...)})
		for _, c := range p.set {
			score = append(score, packet{c.at, message("/n_set", append([]any{id}, options(c.opt)...)...)})
		}
	}
	return s.perform(seconds, score, in)
}

// perform has scsynth do what a score says, for a number of seconds.
func (s server) perform(seconds float64, score []packet, in [][2]float32) ([][2]float32, error) {
	score = append(score, packet{seconds, message("/c_set", int32(0), int32(0))}) // it ends here
	slices.SortStableFunc(score, func(a, b packet) int {
		switch {
		case a.at < b.at:
			return -1
		case a.at > b.at:
			return 1
		}
		return 0
	})
	var osc bytes.Buffer
	for _, p := range score {
		bundle := append([]byte("#bundle\x00"), 0, 0, 0, 0, 0, 0, 0, 0)
		binary.BigEndian.PutUint64(bundle[8:], uint64(math.Round(p.at*(1<<32))))
		bundle = binary.BigEndian.AppendUint32(bundle, uint32(len(p.msg)))
		bundle = append(bundle, p.msg...)
		binary.Write(&osc, binary.BigEndian, uint32(len(bundle)))
		osc.Write(bundle)
	}
	dir, err := os.MkdirTemp(s.work, "score-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	file, from, to := filepath.Join(dir, "score.osc"), "_", filepath.Join(dir, "out.wav")
	if err := os.WriteFile(file, osc.Bytes(), 0o644); err != nil {
		return nil, err
	}
	if in != nil {
		from = filepath.Join(dir, "in.wav")
		if err := writeWAV(from, in); err != nil {
			return nil, err
		}
	}
	args := []string{"-N", file, from, to, fmt.Sprint(rate), "WAV", "float", "-o", "2", "-i", "2", "-m", "262144", "-a", "2048", "-n", "8192"}
	if s.plugins != "" {
		args = append(args, "-U", s.plugins)
	}
	b, err := exec.Command(s.scsynth, args...).CombinedOutput()
	// a sound that is changed, or let go, after it is over is no failure
	said := bytes.ReplaceAll(bytes.ReplaceAll(b, []byte("FAILURE IN SERVER /n_set Node"), nil), []byte("FAILURE IN SERVER /n_free Node"), nil)
	if err != nil || bytes.Contains(said, []byte("FAILURE")) {
		return nil, fmt.Errorf("%s: %w\n%s", s.scsynth, errors.Join(err, errors.New("it could not play")), b)
	}
	return readWAV(to)
}

// design is the file of a compiled design. Those that Sonic Pi compiled last are of version 3, which
// SuperCollider 3.13 does not read (version2.go).
func (s server) design(name string) (string, error) {
	path := filepath.Join(s.compiled, name+".scsyndef")
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 14 || string(b[:4]) != "SCgf" {
		return path, err
	}
	own := filepath.Join(s.work, name+".scsyndef")
	if scope := []byte("\x09ScopeOut2"); bytes.Contains(b, scope) {
		// it draws on a screen, and without one it falls over: here it writes to a bus that nobody hears
		b = bytes.Replace(b, scope, []byte("\x09OffsetOut"), 1)
		if err := os.WriteFile(own, b, 0o644); err != nil {
			return "", err
		}
		path = own
	}
	if binary.BigEndian.Uint32(b[4:]) != 3 {
		return path, nil
	}
	path = own
	return path, os.WriteFile(path, version2(b), 0o644)
}

func options(opt map[string]float64) (out []any) {
	names := make([]string, 0, len(opt))
	for k := range opt {
		names = append(names, k)
	}
	slices.Sort(names)
	for _, k := range names {
		out = append(out, k, float32(opt[k]))
	}
	return out
}

// message is an OSC message, of int32, float32 and string.
func message(path string, args ...any) []byte {
	word := func(b []byte, s string) []byte {
		b = append(b, s...)
		return append(b, make([]byte, 4-len(s)%4)...)
	}
	tags, body := ",", []byte(nil)
	for _, a := range args {
		switch a := a.(type) {
		case int32:
			tags += "i"
			body = binary.BigEndian.AppendUint32(body, uint32(a))
		case float32:
			tags += "f"
			body = binary.BigEndian.AppendUint32(body, math.Float32bits(a))
		case string:
			tags += "s"
			body = word(body, a)
		}
	}
	return append(word(word(nil, path), tags), body...)
}

// keep writes a sound to the folder that is to have them.
func (s server) keep(name string, x [][2]float32) error {
	if s.wav == "" {
		return nil
	}
	return errors.Join(os.MkdirAll(s.wav, 0o755), writeWAV(filepath.Join(s.wav, name+".wav"), x))
}

// writeWAV writes stereo sound as 32-bit floats.
func writeWAV(path string, x [][2]float32) error {
	sides := [][]float32{make([]float32, len(x)), make([]float32, len(x))}
	for i, f := range x {
		sides[0][i], sides[1][i] = f[0], f[1]
	}
	return writeWAVOf(path, rate, sides)
}

// writeWAVOf writes a sound of one side or two.
func writeWAVOf(path string, rate int, sides [][]float32) error {
	var b bytes.Buffer
	c := len(sides)
	n := uint32(len(sides[0]) * c * 4)
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, 36+n)
	b.WriteString("WAVEfmt ")
	binary.Write(&b, binary.LittleEndian, struct {
		Size               uint32
		Format, Channels   uint16
		Rate, Bytes        uint32
		Block, BitsASample uint16
	}{16, 3, uint16(c), uint32(rate), uint32(rate * c * 4), uint16(c * 4), 32})
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, n)
	flat := make([]float32, 0, len(sides[0])*c)
	for i := range sides[0] {
		for _, s := range sides {
			flat = append(flat, s[i])
		}
	}
	binary.Write(&b, binary.LittleEndian, flat)
	return os.WriteFile(path, b.Bytes(), 0o644)
}

// readWAV reads what scsynth writes: stereo, 32-bit floats.
func readWAV(path string) ([][2]float32, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, fmt.Errorf("%s is no WAV file", path)
	}
	for b = b[12:]; len(b) >= 8; {
		n := int(binary.LittleEndian.Uint32(b[4:]))
		if string(b[:4]) == "data" {
			b = b[8:min(8+n, len(b))]
			x := make([][2]float32, len(b)/8)
			return x, binary.Read(bytes.NewReader(b[:len(x)*8]), binary.LittleEndian, x)
		}
		b = b[min(len(b), 8+n+n%2):]
	}
	return nil, fmt.Errorf("%s has no sound in it", path)
}
