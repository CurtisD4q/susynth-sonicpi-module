#!/bin/sh
# Builds Sonic Pi the language as susynth takes one: a folder,
# dist/language/sonicpi, with the reader, its module.json and the licences.
#
#   ./build-language.sh   # then: susynth modules add dist/language/sonicpi
#
# It is not given out yet, and is not in build.sh's module: susynth takes a
# module that is a language or one that brings effects, and not yet one that is
# both. They have one name, so where the effects are added already this is added
# with -replace, and the effects are gone until they are added again.
#
# It needs go, node and, the first time, the internet (language/build).
set -eu
cd "$(dirname "$0")"
version=${VERSION:-0.2.0}
out=dist/language/sonicpi
rm -rf "$out"
mkdir -p "$out"
go run ./language/build -o "$out/reader.wasm"
sum=$(sha256sum "$out/reader.wasm" | cut -d' ' -f1)
cat > "$out/module.json" <<JSON
{
  "susynth": 1,
  "name": "sonicpi",
  "kind": "language",
  "version": "$version",
  "about": "Sonic Pi, the language: Ruby, with Sonic Pi's words.",
  "license": "GPL-3.0",
  "source": "https://github.com/CurtisD4q/susynth-sonicpi-module",
  "extensions": [".rb"],
  "files": {
    "reader": { "name": "reader.wasm", "sha256": "$sum" }
  }
}
JSON
cp LICENSE language/THIRD-PARTY.md "$out/"
line="=============================================================================="
{
	echo "Licences of what is in the Sonic Pi language for susynth."
	echo "The module's own licence, GPL-3.0, is in LICENSE. THIRD-PARTY.md says what each part below is."
	for f in ruby-BSDL ruby.wasm-LICENSE ruby.wasm-NOTICE sonic-pi.txt; do
		printf '\n%s\n%s\n%s\n\n' "$line" "$f" "$line"
		cat "language/licenses/$f"
	done
} >"$out/LICENSE-TEXTS.txt"
echo "built $out:"
ls -l "$out"
