package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/language"
)

// table is where a family of Ruby's converters between encodings keeps what it
// knows: two arrays of the program's data, and the converters that read them.
type table struct {
	from, to [2]int // the arrays, each from and to
	of       []string
}

// leaveOut takes the tables of language.LeftOut out of Ruby's memory: they are
// zeros in the file that is built. Ruby has been told already that there are no
// such converters (language.Program).
//
// Each is known by a converter it is for. A Ruby where one of them is not found,
// or where there is a family nobody has looked at, is not built with.
func leaveOut(mem []byte) error {
	tables := converters(mem)
	want := map[string]string{}
	for lib, converter := range language.LeftOut {
		want[converter] = lib
	}
	kept := slices.Clone(language.Kept)
	for _, t := range tables {
		out := ""
		for _, c := range t.of {
			if lib, ok := want[c]; ok {
				out = lib
				delete(want, c)
			}
		}
		if out != "" {
			clear(mem[t.from[0]:t.from[1]])
			clear(mem[t.to[0]:t.to[1]])
			continue
		}
		i := slices.IndexFunc(kept, func(c string) bool { return slices.Contains(t.of, c) })
		if i < 0 {
			return fmt.Errorf("this Ruby has converters whose licence nobody has looked at: %v", t.of)
		}
		kept = slices.Delete(kept, i, i+1)
	}
	if len(want) > 0 || len(kept) > 0 {
		return fmt.Errorf("Ruby's converters are not where they were: %v and %v are not found", want, kept)
	}
	return nil
}

// converters finds every family of converters. A converter is a struct
// rb_transcoder (Ruby's transcode_data.h): the names of its two encodings, where
// it starts, an array of bytes and its length, an array of words and its length,
// the size of a word, and four small numbers.
func converters(mem []byte) (out []table) {
	const words = 12
	at := func(i int) int { return int(binary.LittleEndian.Uint32(mem[i:])) }
	name := func(p int) (string, bool) {
		if p < 1<<16 || p >= len(mem)-40 {
			return "", false
		}
		n := bytes.IndexByte(mem[p:p+40], 0)
		if n < 0 || strings.ContainsFunc(string(mem[p:p+n]), func(r rune) bool { return r <= ' ' || r > '~' }) {
			return "", false
		}
		return string(mem[p : p+n]), true
	}
	// the program's data, which is before anything Ruby made as it ran
	for i := 0; i+4*words <= min(len(mem), 32<<20); i += 4 {
		if at(i+28) != 4 {
			continue
		}
		b, bn, w, wn := at(i+12), at(i+16), at(i+20), at(i+24)
		if in, most, least := at(i+32), at(i+36), at(i+40); in < 1 || in > 4 || most < 1 || most > 32 || least > 32 || at(i+44) > 2 {
			continue
		}
		if b < 1<<16 || w < 1<<16 || bn < 1 || wn < 1 || bn > 1<<22 || wn > 1<<22 || b+bn > len(mem) || w+4*wn > len(mem) {
			continue
		}
		src, ok := name(at(i))
		dst, ok2 := name(at(i + 4))
		if !ok || !ok2 || src == dst {
			continue
		}
		t := table{from: [2]int{b, b + bn}, to: [2]int{w, w + 4*wn}}
		k := slices.IndexFunc(out, func(x table) bool { return x.from == t.from && x.to == t.to })
		if k < 0 {
			out, k = append(out, t), len(out)
		}
		out[k].of = append(out[k].of, src+">"+dst)
	}
	return out
}
