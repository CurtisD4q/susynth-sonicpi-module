// Package chance makes the module's own tables of random numbers.
//
// In Sonic Pi every number a set gets by chance (rrand, choose, shuffle) is
// read from a fixed table, one of five, so that a set plays the same each
// time. Sonic Pi's tables are not here. These are made by this file from
// nothing but itself: as long as Sonic Pi's (language/runtime.rb counts on
// that), and of the five kinds it names, each by a common way of making such
// noise. So a set plays the same each time here too, and other notes than in
// Sonic Pi.
//
// All of it is whole numbers, so that every computer makes the same tables. A
// change here changes the notes of every set that leaves something to chance:
// chance_test.go holds the tables to their sums.
package chance

import "math/bits"

// Len is how many numbers a table has.
const Len = 441000

// Names are the tables, by what use_random_source calls them.
var Names = []string{"white", "pink", "light_pink", "dark_pink", "perlin"}

// source is splitmix64: a count, stirred.
type source uint64

func (s *source) next() uint64 {
	*s += 0x9e3779b97f4a7c15
	z := uint64(*s)
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// centred is a number from -1<<15 to 1<<15-1.
func (s *source) centred() int64 { return int64(s.next()>>48) - 1<<15 }

// Table is the table called name: each number from 0 to 32767, which stands for
// 0 to just under 1, as two bytes, the low one first. It is nil for a name that
// is none of Names.
func Table(name string) []byte {
	v := make([]int64, Len)
	switch name {
	case "white": // each number as likely as any other, whatever came before
		s := source(1)
		for i := range v {
			v[i] = int64(s.next() >> 49)
		}
		return written(v)
	case "pink":
		octaves(v, 2, 15, 1)
	case "light_pink": // between white and pink
		octaves(v, 3, 6, 2)
	case "dark_pink": // a walk that is always drawn back to the middle
		s, x := source(4), int64(0)
		for i := range v {
			x += s.centred() << 8
			x -= x >> 6
			v[i] = x
		}
	case "perlin":
		slopes(v, 5)
	default:
		return nil
	}
	lo, hi := v[0], v[0]
	for _, x := range v {
		lo, hi = min(lo, x), max(hi, x)
	}
	for i, x := range v {
		v[i] = (x - lo) * 32767 / (hi - lo)
	}
	return written(v)
}

// octaves is noise in the way of Voss and McCartney: a sum of rows of random
// numbers, each row changing half as often as the one before it, and white
// noise, taken weight times.
func octaves(v []int64, seed source, rows int, weight int64) {
	row, sum := make([]int64, rows), int64(0)
	for i := range row {
		row[i] = seed.centred()
		sum += row[i]
	}
	for i := range v {
		if k := bits.TrailingZeros(uint(i + 1)); k < rows {
			sum -= row[k]
			row[k] = seed.centred()
			sum += row[k]
		}
		v[i] = sum + weight*seed.centred()
	}
}

// slopes is gradient noise in the way of Perlin: at every so many numbers a
// random slope, with a smooth way from each to the next, and four of these on
// top of one another, each half as far apart and half as high.
func slopes(v []int64, seed source) {
	const one = 1 << 12
	for octave := range 4 {
		apart := int64(128 >> octave)
		slope := make([]int64, Len/int(apart)+2)
		for i := range slope {
			slope[i] = seed.centred()
		}
		for i := range v {
			k, t := int64(i)/apart, int64(i)%apart*one/apart
			a, b := slope[k]*t, slope[k+1]*(t-one)
			// 6t^5 - 15t^4 + 10t^3
			smooth := t * t / one * t / one * (t*(6*t-15*one)/one + 10*one) / one
			v[i] += (a*(one-smooth) + b*smooth) / one >> octave
		}
	}
}

func written(v []int64) []byte {
	out := make([]byte, 0, 2*len(v))
	for _, x := range v {
		out = append(out, byte(x), byte(x>>8))
	}
	return out
}
