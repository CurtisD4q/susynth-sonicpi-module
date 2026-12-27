#!/bin/sh
# names.sh writes names.txt: the names of Sonic Pi's synths, effects and
# samples, as susynth-sonicpi (the older program) has them, and the length of
# each sample, which it reads from the samples themselves.
#
#   ./language/names.sh
#
# It needs git, go and the internet, and is run again only when another commit
# of the older program is to be followed.
set -eu
cd "$(dirname "$0")"
commit=269f15e289cfe5b9ad4484b10c286aadb40722e2
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git clone -q https://github.com/CurtisD4q/susynth-sonicpi "$tmp/older"
git -C "$tmp/older" checkout -q "$commit"
mkdir "$tmp/older/cmd/names"
cat >"$tmp/older/cmd/names/main.go" <<'GO'
package main

import (
	"fmt"
	"strings"

	"github.com/susynth/susynth-sonicpi/internal/synth"
)

func main() {
	fmt.Println(strings.Join(synth.SynthNames(), ","))
	fmt.Println(synth.Catalogue())
	fmt.Println(strings.Join(synth.SampleTable(), ","))
}
GO
{
	grep '^#' names.txt
	# the cowbell's note is 79.59 in Sonic Pi's own synthinfo.rb, which is MIT. The
	# older program has 79.5898, the number of a design whose original has no licence
	(cd "$tmp/older" && GOFLAGS=-mod=vendor go run ./cmd/names) |
		sed 's/sc808_cowbell|79\.5898|/sc808_cowbell|79.59|/'
} >names.txt.new
mv names.txt.new names.txt
