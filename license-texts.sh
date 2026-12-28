#!/bin/sh
# license-texts.sh writes LICENSE-TEXTS.txt: the licence files of what the
# helper program holds that is not this module's own, and of what the effects
# follow. THIRD-PARTY.md says what each is.
#
#   ./license-texts.sh
#
# Run it again when go.mod changes; CI checks that it was. It needs go, and
# takes Go's two files from the Go in use (GO_LICENSES names another folder
# with them).
set -eu
cd "$(dirname "$0")"

# Only what is compiled in: this module, susynth's kit, and wazero with the one
# library it has. Anything more
# needs its licence here, and a row in THIRD-PARTY.md.
kit=github.com/CurtisD4q/susynth
wazero=github.com/tetratelabs/wazero
sys=golang.org/x/sys
for t in amd64 arm64; do
	for m in $(GOOS=linux GOARCH=$t CGO_ENABLED=0 go list -deps -f '{{with .Module}}{{.Path}}{{end}}' ./cmd/susynth-sonicpi-fx | sort -u); do
		case $m in
		"$kit" | "$kit-sonicpi-module" | "$wazero" | "$sys") ;;
		*)
			echo "license-texts.sh: $m is compiled in and is not listed here" >&2
			exit 1
			;;
		esac
	done
done
dir=$(go list -m -f '{{.Dir}}' "$kit")
version=$(go list -m -f '{{.Version}}' "$kit")
of() { go list -m -f "{{.$2}}" "$1"; } # of MODULE Dir or Version
golic=${GO_LICENSES:-$(go env GOROOT)}

part() { # part TITLE FILE
	printf '\n%s\n%s\n%s\n\n' "$line" "$1" "$line"
	cat "$2"
}
line="=============================================================================="
{
	cat <<EOF
Licences of what is in the Sonic Pi module for susynth
Written by license-texts.sh; do not change it by hand.

The module's own licence, GPL-3.0, is in LICENSE. THIRD-PARTY.md says what
each part below is.
EOF
	part "susynth's kit, $kit $version: LICENSE" "$dir/LICENSE"
	part "susynth's kit, $kit $version: NOTICE (of all of susynth)" "$dir/NOTICE"
	part "$wazero $(of $wazero Version): LICENSE" "$(of $wazero Dir)/LICENSE"
	part "$wazero $(of $wazero Version): NOTICE" "$(of $wazero Dir)/NOTICE"
	part "$sys $(of $sys Version): LICENSE" "$(of $sys Dir)/LICENSE"
	part "$sys $(of $sys Version): PATENTS" "$(of $sys Dir)/PATENTS"
	part "Go's standard library and runtime: LICENSE" "$golic/LICENSE"
	part "Go's standard library and runtime: PATENTS" "$golic/PATENTS"
	part "Sonic Pi's synth designs, which the effects were ported from" licenses/sonic-pi.txt
	part "The Eclipse Public License 2.0, as it is beside the Overtone designs" licenses/epl-2.0.txt
	part "Overtone, whose instruments some of Sonic Pi's synths follow" licenses/overtone.txt
} >LICENSE-TEXTS.txt.new
mv LICENSE-TEXTS.txt.new LICENSE-TEXTS.txt
echo "LICENSE-TEXTS.txt written, with $kit $version"
