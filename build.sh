#!/bin/sh
# Builds the module as susynth takes it: a folder, dist/sonicpi, holding the
# effects helper for each kind of computer and a module.json that names each
# with its SHA-256. The licences go with them.
#
#   ./build.sh            # then: susynth modules add dist/sonicpi
set -eu
version=${VERSION:-0.1.0}
out=dist/sonicpi
rm -rf "$out"
mkdir -p "$out"
files=""
for target in linux/amd64 linux/arm64; do
	os=${target%/*}
	arch=${target#*/}
	name="susynth-sonicpi-fx-$os-$arch"
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -buildid=' -o "$out/$name" ./cmd/susynth-sonicpi-fx
	sum=$(sha256sum "$out/$name" | cut -d' ' -f1)
	[ -n "$files" ] && files="$files,"
	files="$files
    \"helper-$os-$arch\": { \"name\": \"$name\", \"sha256\": \"$sum\" }"
done
cat > "$out/module.json" <<JSON
{
  "susynth": 1,
  "name": "sonicpi",
  "kind": "effects",
  "version": "$version",
  "about": "The effects ported from Sonic Pi's: reverb, echo, distortion, the filters and the rest.",
  "license": "GPL-3.0",
  "source": "https://github.com/CurtisD4q/susynth-sonicpi-module",
  "files": {$files
  }
}
JSON
cp LICENSE THIRD-PARTY.md LICENSE-TEXTS.txt "$out/"
echo "built $out:"
ls -l "$out"
