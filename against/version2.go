package main

import (
	"encoding/binary"
	"math"
)

// version2 makes a file with one compiled design of version 3 one of version 2, which SuperCollider 3.13 reads. Version 3
// says before each design how long that is and how many buffers of its own it has; and each of those (LocalBuf) says which
// it is. In version 2 a unit at the beginning says how many there may be (MaxLocalBufs).
func version2(b []byte) []byte {
	r := reader{b: b[14:]}
	out := append([]byte("SCgf\x00\x00\x00\x02"), b[8:10]...)
	put := func(n int) { out = binary.BigEndian.AppendUint32(out, uint32(n)) }
	out = append(out, r.name()...)

	constants := r.next(4 * r.count())
	n := len(constants) / 4
	put(n + 1)
	out = append(out, constants...)
	at := len(out) // of the constant that says how many buffers
	put(0)

	from := r.at
	r.next(4 * r.count()) // the controls
	for range r.count() { // and their names
		r.name()
		r.next(4)
	}
	out = append(out, r.b[from:r.at]...)

	units := r.count()
	put(units + 1)
	out = append(out, "\x0cMaxLocalBufs\x00"...)
	put(1)
	put(1)
	out = append(out, 0, 0)
	put(-1)
	put(n)
	out = append(out, 0)
	buffers := 0
	for range units {
		name, rate := r.name(), r.next(1)
		ins, outs, special := r.count(), r.count(), r.next(2)
		inputs := r.next(8 * ins)
		if string(name[1:]) == "LocalBuf" {
			buffers++
			ins, inputs = ins-1, inputs[8:]
		}
		out = append(append(out, name...), rate...)
		put(ins)
		put(outs)
		out = append(out, special...)
		for ; len(inputs) > 0; inputs = inputs[8:] {
			unit := int(int32(binary.BigEndian.Uint32(inputs)))
			if unit >= 0 {
				unit++ // for the one that is now the first
			}
			put(unit)
			out = append(out, inputs[4:8]...)
		}
		out = append(out, r.next(outs)...)
	}
	binary.BigEndian.PutUint32(out[at:], math.Float32bits(float32(buffers)))
	return append(out, r.b[r.at:]...) // the variants
}

type reader struct {
	b  []byte
	at int
}

func (r *reader) next(n int) []byte { r.at += n; return r.b[r.at-n : r.at] }
func (r *reader) count() int        { return int(binary.BigEndian.Uint32(r.next(4))) }
func (r *reader) name() []byte      { return r.next(1 + int(r.b[r.at])) }
