#!/bin/sh
# names.sh writes names.txt: the names of Sonic Pi's synths, effects and
# samples, as susynth-sonicpi (the older program) has them, and the length of
# each sample, which it reads from the samples themselves. What a synth has when a
# set does not say (its note, and the options of its envelope) comes from Sonic Pi's
# own compiled designs, and not from the older program: that keeps a list by hand,
# which follows an earlier Sonic Pi. Which options go by the tempo is read from its
# list of synths by tempo.rb.
#
#   ./language/names.sh
#
# It needs git, go, ruby and the internet, and is run again only when another commit
# of the older program, or of Sonic Pi, is to be followed.
set -eu
cd "$(dirname "$0")"
commit=269f15e289cfe5b9ad4484b10c286aadb40722e2
sonicpi=68a38d07b8bd7e261e05649228f365635641b55c # 24 December 2026, as ./against has it
designs=etc/synthdefs/compiled
ruby=app/server/ruby
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git clone -q https://github.com/CurtisD4q/susynth-sonicpi "$tmp/older"
git -C "$tmp/older" checkout -q "$commit"
git clone -q --no-checkout --filter=blob:none https://github.com/sonic-pi-net/sonic-pi "$tmp/sonicpi"
git -C "$tmp/sonicpi" checkout -q "$sonicpi" -- "$designs" "$ruby/paths.rb" "$ruby/lib/sonicpi"
mkdir "$tmp/older/cmd/names"
cat >"$tmp/older/cmd/names/main.go" <<'GO'
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/susynth/susynth-sonicpi/internal/synth"
)

// options are what is written of a design, in this order, and what the language takes
// each to be where nothing is written.
var options = []struct {
	name string
	is   float32
}{{"amp", 1}, {"attack", 0}, {"attack_level", 1}, {"decay", 0}, {"decay_level", -1}, {"release", 1}, {"sustain", 0}, {"sustain_level", 1}}

// design reads what the options of a compiled design are when none is given
// (SuperCollider's "Synth Definition File Format", versions 1 and 2: a count has 16 bits
// in the first).
func design(name string) map[string]float32 {
	b, err := os.ReadFile(filepath.Join(os.Args[1], "sonic-pi-"+name+".scsyndef"))
	if err != nil {
		log.Fatal(err)
	}
	version := binary.BigEndian.Uint32(b[4:])
	if string(b[:4]) != "SCgf" || version != 1 && version != 2 {
		log.Fatal(name, ": not a design of version 1 or 2")
	}
	b = b[10:]
	text := func() string {
		s := string(b[1 : 1+b[0]])
		b = b[1+b[0]:]
		return s
	}
	number := func() uint32 {
		n := binary.BigEndian.Uint32(b)
		b = b[4:]
		return n
	}
	count := func() uint32 {
		if version == 2 {
			return number()
		}
		n := binary.BigEndian.Uint16(b)
		b = b[2:]
		return uint32(n)
	}
	text()
	b = b[4*count():] // its constants
	values := make([]float32, count())
	for i := range values {
		values[i] = math.Float32frombits(number())
	}
	is := map[string]float32{}
	for range count() {
		s := text()
		is[s] = values[count()]
	}
	return is
}

func main() {
	fmt.Println(strings.Join(synth.SynthNames(), ","))
	entries, rest, _ := strings.Cut(synth.Catalogue(), "~")
	all := strings.Split(entries, ",")
	for i, e := range all {
		name, _, _ := strings.Cut(e, "|")
		is := design(name)
		text := func(x float32) string { return strconv.FormatFloat(float64(x), 'f', -1, 32) }
		note := ""
		if n, ok := is["note"]; ok && n != 52 {
			note = text(n)
		}
		var own []string
		for _, o := range options {
			// a drum machine's decay is in its voice here
			if x, ok := is[o.name]; ok && x != o.is && !(o.name == "decay" && strings.HasPrefix(name, "sc808_")) {
				own = append(own, o.name+"="+text(x))
			}
		}
		all[i] = name + "|" + note + "|" + strings.Join(own, ";")
	}
	fmt.Println(strings.Join(all, ",") + "~" + rest)
	var samples []string
	for _, name := range synth.SampleNames() {
		// all of its digits: what is stretched to so many beats goes by them
		if s, ok := synth.SampleSeconds(name); ok {
			name += "=" + strconv.FormatFloat(s, 'f', -1, 64)
		}
		samples = append(samples, name)
	}
	fmt.Println(strings.Join(samples, ","))
}
GO
(cd "$tmp/older" && GOFLAGS=-mod=vendor go run ./cmd/names "$tmp/sonicpi/$designs") >"$tmp/lines"
ruby -E UTF-8 tempo.rb "$tmp/sonicpi/$ruby/lib" >"$tmp/tempo"
{
	grep '^#' names.txt
	# the cowbell's note is 79.59 in Sonic Pi's own synthinfo.rb, which is MIT. Its
	# design has 79.5898, the number of one whose original has no licence
	sed -e 's/sc808_cowbell|79\.5898|/sc808_cowbell|79.59|/' -e "2r $tmp/tempo" "$tmp/lines"
} >names.txt.new
mv names.txt.new names.txt
