package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// The sections of a WebAssembly file that are changed here.
const (
	secImport    = 2
	secMemory    = 5
	secExport    = 7
	secCode      = 10
	secData      = 11
	secDataCount = 12
	secCustom    = 0
)

type section struct {
	id   byte
	body []byte
}

const magic = "\x00asm\x01\x00\x00\x00"

func sections(wasm []byte) (out []section, err error) {
	if !bytes.HasPrefix(wasm, []byte(magic)) {
		return nil, errors.New("not a WebAssembly file")
	}
	for r := (reader{b: wasm, i: len(magic)}); r.i < len(wasm); {
		id := r.byte()
		body := r.bytes(int(r.uint()))
		if r.bad {
			return nil, errors.New("a WebAssembly file that is cut short")
		}
		out = append(out, section{id, body})
	}
	return out, nil
}

func joinedSections(secs []section) []byte {
	out := []byte(magic)
	for _, s := range secs {
		out = binary.AppendUvarint(append(out, s.id), uint64(len(s.body)))
		out = append(out, s.body...)
	}
	return out
}

// reader reads a section's numbers and names.
type reader struct {
	b   []byte
	i   int
	bad bool
}

func (r *reader) byte() byte {
	if r.i >= len(r.b) {
		r.bad = true
		return 0
	}
	r.i++
	return r.b[r.i-1]
}

func (r *reader) uint() uint64 {
	v, n := binary.Uvarint(r.b[min(r.i, len(r.b)):])
	if n <= 0 {
		r.bad = true
		return 0
	}
	r.i += n
	return v
}

func (r *reader) bytes(n int) []byte {
	if n < 0 || r.i+n > len(r.b) {
		r.bad = true
		return nil
	}
	r.i += n
	return r.b[r.i-n : r.i]
}

func (r *reader) name() string { return string(r.bytes(int(r.uint()))) }

func (r *reader) limits() {
	if r.byte()&1 != 0 {
		r.uint()
	}
	r.uint()
}

// imports are the modules and names of what a file imports, and how many of
// them are functions.
func imports(body []byte) (names []string, funcs int, err error) {
	r := reader{b: body}
	for n := r.uint(); n > 0 && !r.bad; n-- {
		names = append(names, r.name()+" "+r.name())
		switch r.byte() {
		case 0:
			r.uint()
			funcs++
		case 1:
			r.byte()
			r.limits()
		case 2:
			r.limits()
		case 3:
			r.bytes(2)
		default:
			r.bad = true
		}
	}
	if r.bad {
		return nil, 0, errors.New("a file whose imports are not read")
	}
	return names, funcs, nil
}

// Ruby's memset (wasi-libc's) is a loop that stores a word at a time. It is made
// WebAssembly's own memory.fill, which does the same in one instruction: Ruby
// clears 256 MB as it starts, and that took two seconds of the build, and it
// clears memory as it plays.
//
// It is known by its place and the hash of its body in this build of Ruby. A
// Ruby where that is something else is not built with: find it again, or do
// without.
const (
	memsetIndex = 429 // among the functions, the imported ones first
	memsetHash  = "32a340076e6db01fc1662a9c8640682097564c2d57cae4ec07aa06332ff173f0"
)

// memsetBody is memset(dst, c, n) -> dst: no locals; local.get 0, 1, 2;
// memory.fill 0; local.get 0; end.
var memsetBody = []byte{0x00, 0x20, 0x00, 0x20, 0x01, 0x20, 0x02, 0xfc, 0x0b, 0x00, 0x20, 0x00, 0x0b}

func fastMemset(wasm []byte) ([]byte, error) {
	secs, err := sections(wasm)
	if err != nil {
		return nil, err
	}
	imported := 0
	for i, s := range secs {
		switch s.id {
		case secImport:
			if _, imported, err = imports(s.body); err != nil {
				return nil, err
			}
		case secCode:
			r := reader{b: s.body}
			for n, k := r.uint(), uint64(imported); n > 0 && !r.bad; n, k = n-1, k+1 {
				from := r.i
				body := r.bytes(int(r.uint()))
				if k != memsetIndex {
					continue
				}
				if h := sha256.Sum256(body); hex.EncodeToString(h[:]) != memsetHash {
					break
				}
				out := binary.AppendUvarint(slices.Clone(s.body[:from]), uint64(len(memsetBody)))
				secs[i].body = append(append(out, memsetBody...), s.body[r.i:]...)
				return joinedSections(secs), nil
			}
		}
	}
	return nil, errors.New("Ruby's memset is not where it was: this is another build of Ruby")
}

// What a module exports, by what the joined file calls it.
var exported = map[string]string{
	"memory":             "memory",
	"susynth_alloc":      "susynth_alloc",
	"susynth_call":       "susynth_call",
	"susynth_free":       "susynth_free",
	"susynth_initialize": "_initialize",
}

const page = 64 << 10

// finish is a file with mem as its memory from the start, and nothing exported
// but what susynth asks for.
func finish(wasm, mem []byte) ([]byte, error) {
	secs, err := sections(wasm)
	if err != nil {
		return nil, err
	}
	out := secs[:0]
	for _, s := range secs {
		switch s.id {
		case secCustom, secDataCount:
			continue // the names of its functions; how much data there was
		case secImport:
			names, _, err := imports(s.body)
			if err != nil {
				return nil, err
			}
			for _, n := range names {
				if !strings.HasPrefix(n, "wasi_snapshot_preview1 ") {
					return nil, fmt.Errorf("it still asks for %s", n)
				}
			}
		case secMemory: // one, that starts as large as mem is and has no most
			s.body = binary.AppendUvarint([]byte{1, 0}, uint64(len(mem)/page))
		case secExport:
			if s.body, err = exports(s.body); err != nil {
				return nil, err
			}
		case secData:
			continue
		}
		out = append(out, s)
	}
	return joinedSections(append(out, section{secData, data(mem)})), nil
}

func exports(body []byte) ([]byte, error) {
	r := reader{b: body}
	var out []byte
	kept := 0
	for n := r.uint(); n > 0 && !r.bad; n-- {
		name := r.name()
		from := r.i
		r.byte()
		r.uint()
		if as, ok := exported[name]; ok {
			kept++
			out = append(binary.AppendUvarint(out, uint64(len(as))), as...)
			out = append(out, r.b[from:r.i]...)
		}
	}
	if r.bad || kept != len(exported) {
		return nil, fmt.Errorf("it exports %d of the %d things it is to", kept, len(exported))
	}
	return append(binary.AppendUvarint(nil, uint64(kept)), out...), nil
}

// data is a data section that has a new memory be mem: a piece for each run of
// it that is not zero. A run of fewer zeros than a piece costs is left in.
func data(mem []byte) []byte {
	const gap = 32
	var out []byte
	n := 0
	for i := 0; i < len(mem); {
		if i%page == 0 && i+page <= len(mem) && bytes.Equal(mem[i:i+page], zeros[:]) {
			i += page
			continue
		}
		if mem[i] == 0 {
			i++
			continue
		}
		from, last := i, i
		for i++; i < len(mem) && i-last <= gap; i++ {
			if mem[i] != 0 {
				last = i
			}
		}
		n++
		out = append(out, 0, 0x41) // at i32.const
		out = appendSigned(out, int64(int32(uint32(from))))
		out = append(out, 0x0b)
		out = binary.AppendUvarint(out, uint64(last+1-from))
		out = append(out, mem[from:last+1]...)
	}
	return append(binary.AppendUvarint(nil, uint64(n)), out...)
}

var zeros [page]byte

// appendSigned adds a number as WebAssembly writes one with a sign.
func appendSigned(b []byte, v int64) []byte {
	for {
		c := byte(v & 0x7f)
		v >>= 7
		if v == 0 && c&0x40 == 0 || v == -1 && c&0x40 != 0 {
			return append(b, c)
		}
		b = append(b, c|0x80)
	}
}
