#!/bin/sh
# Builds the module as susynth takes it: a folder with the helper for each kind of
# computer, what it needs beside it, the licences, and a module.json that names
# each file with its SHA-256.
#
#   ./build.sh            # the module: dist/sonicpi
#   ./build.sh effects    # its effects alone: dist/effects/sonicpi
#   ./build.sh whole      # the module too, by its name of before: dist/whole/sonicpi
#
# Then: susynth modules add FOLDER
#
# The module is of module.json's form 2, which susynth takes from 2.1.0 on: an earlier
# one refuses it, and takes the effects alone, as they are now. The module is one program
# and two files more: the helper is the effects, the
# language, or what sounds the language's notes, by how susynth starts it;
# reader.wasm is what the language is, and samples.zip has Sonic Pi's samples. They
# are not packed into the helper, nor made smaller: what is in them can be read
# (check-licences.py).
#
# It needs go and the internet, and the language needs node too (language/build,
# samples). SAMPLES names an archive that go run ./samples made, to use it as it is.
#
# The version is that of RELEASE-NOTES.md with -dev after it, for what is built here is not
# the release of that number and may sound other than it. release.yml, which makes the
# releases, gives VERSION.
set -eu
cd "$(dirname "$0")"
next=$(sed -n '1s/^# Sonic Pi module //p' RELEASE-NOTES.md)
[ -n "$next" ] || {
	echo "build.sh: the first line of RELEASE-NOTES.md names no version" >&2
	exit 1
}
version=${VERSION:-$next-dev}
case ${1:-} in
effects)
	whole= out=dist/effects/sonicpi
	head='"susynth": 1,
  "name": "sonicpi",
  "kind": "effects",'
	about="The effects ported from Sonic Pi's: reverb, echo, distortion, the filters and the rest."
	;;
"" | whole)
	whole=yes out=dist/${1:+$1/}sonicpi
	head='"susynth": 2,
  "name": "sonicpi",
  "kind": "both",
  "extensions": [".rb"],
  "voices": true,'
	about="Sonic Pi: the language, its synths and samples, and its effects: reverb, echo, distortion and the rest."
	;;
*)
	echo "usage: build.sh [effects]" >&2
	exit 2
	;;
esac
rm -rf "$out"
mkdir -p "$out"
files=""
add() { # add ROLE FILE
	[ -n "$files" ] && files="$files,"
	files="$files
    \"$1\": { \"name\": \"$2\", \"sha256\": \"$(sha256sum "$out/$2" | cut -d' ' -f1)\" }"
}
for target in linux/amd64 linux/arm64; do
	os=${target%/*}
	arch=${target#*/}
	name="susynth-sonicpi-fx-$os-$arch"
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -buildid=' -o "$out/$name" ./cmd/susynth-sonicpi-fx
	add "helper-$os-$arch" "$name"
done
if [ -n "$whole" ]; then
	go run ./language/build -o "$out/reader.wasm"
	# the helper runs no other file than the one it was built for
	[ "$(sha256sum "$out/reader.wasm" | cut -d' ' -f1)" = "$(cat language/shut/reader.sha256)" ] || {
		echo "build.sh: what was built is not what language/shut/reader.sha256 says: write its new sum there, and build again" >&2
		exit 1
	}
	add ruby reader.wasm
	if [ -n "${SAMPLES:-}" ]; then
		cp "$SAMPLES" "$out/samples.zip"
	else
		go run ./samples -o "$out/samples.zip"
	fi
	# not "samples", which would have susynth play them itself, and not as Sonic Pi does
	add sonic-pi-samples samples.zip
fi
cat > "$out/module.json" <<JSON
{
  $head
  "version": "$version",
  "about": "$about",
  "license": "GPL-3.0",
  "source": "https://github.com/CurtisD4q/susynth-sonicpi-module",
  "files": {$files
  }
}
JSON
cp LICENSE THIRD-PARTY.md LICENSE-TEXTS.txt "$out/"
# the synths are in the helper, which is one program
{ echo; cat voices/THIRD-PARTY.md; } >> "$out/THIRD-PARTY.md"
if [ -n "$whole" ]; then
	cp SAMPLES.md "$out/"
	{ echo; cat language/THIRD-PARTY.md; } >> "$out/THIRD-PARTY.md"
	line="=============================================================================="
	{
		printf '\n%s\nIn reader.wasm, Sonic Pi the language. THIRD-PARTY.md says what each part below is.\n' "$line"
		for f in ruby-BSDL ruby.wasm-LICENSE ruby.wasm-NOTICE prism.txt rust.txt sonic-pi.txt; do
			printf '\n%s\n%s\n%s\n\n' "$line" "$f" "$line"
			cat "language/licenses/$f"
		done
	} >> "$out/LICENSE-TEXTS.txt"
fi
echo "built $out:"
ls -l "$out"
