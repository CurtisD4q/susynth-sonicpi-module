// Command build makes the reader.wasm of the Sonic Pi language: Ruby, with the
// runtime in ../ loaded, as one WebAssembly file that susynth asks as it asks
// any reader.
//
//	go run ./language/build -o reader.wasm
//
// It takes Ruby, compiled to WebAssembly by the ruby.wasm project, and the
// tools that join WebAssembly files, Binaryen, from npm's registry: one version
// of each, held to its SHA-256 (sources, below). It needs go, node and, the
// first time, the internet; what it fetched is kept in -cache.
//
// What it does, in order:
//
//  1. Ruby's memset, a loop, is made the one instruction WebAssembly has for it.
//  2. Ruby, shim.wat (what susynth calls) and stand-ins for the JavaScript that
//     this build of Ruby can also be used from are joined into one file.
//  3. That is started, here, and Ruby loads the runtime and the tables of
//     random numbers (../chance).
//  4. The tables Ruby brings that state no licence are made zeros (leaveout.go),
//     and so are the gems that come with it, which no set needs (gems.go).
//  5. Ruby's memory as it is then is written into the file as its data. So a
//     module starts where this left off, and loads nothing.
//
// Everything Ruby is given as it starts is the same each time (a clock that
// stands at one moment and chances that are none, both wazero's), so the file
// is too: built twice, it is the same to the byte.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/CurtisD4q/susynth-sonicpi-module/language"
)

// source is a file from npm's registry, and what of it is used.
type source struct {
	url, sha256 string
	files       []string // under package/
}

var (
	ruby = source{
		"https://registry.npmjs.org/@ruby/4.0-wasm-wasi/-/4.0-wasm-wasi-2.10.1.tgz",
		"48ba7538badb10f829c13be0f79e109c7ed14a1d29f45a42a5d384eef18dc2ce",
		[]string{"dist/ruby.wasm"},
	}
	binaryen = source{
		"https://registry.npmjs.org/binaryen/-/binaryen-134.0.0.tgz",
		"2b6d8f751d06b3631dc3ee7ffc91d5d76c13eb6352fb3743e98858036cb9705e",
		[]string{"bin/package.json", "bin/wasm-as", "bin/wasm-merge"},
	}
)

//go:embed shim.wat
var shimWat []byte

//go:embed canonical.wat
var canonicalWat []byte

//go:embed javascript.wat
var javascriptWat []byte

func main() {
	home, _ := os.UserCacheDir()
	out := flag.String("o", "reader.wasm", "the file to write")
	cache := flag.String("cache", filepath.Join(home, "susynth-sonicpi-module"), "a folder to keep what is fetched in")
	tables := flag.String("tables", "", "a folder of other tables of random numbers (white.s16 and the rest), for a test: what is built is not to be given out")
	flag.Parse()
	start := time.Now()
	b, err := build(*cache, *tables)
	if err == nil {
		err = os.WriteFile(*out, b, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
	fmt.Printf("%s: %d bytes, sha256 %x, in %v\n", *out, len(b), sha256.Sum256(b), time.Since(start).Round(time.Second))
}

func build(cache, tables string) ([]byte, error) {
	program, err := language.Program(tables)
	if err != nil {
		return nil, err
	}
	rb, err := ruby.get(cache)
	if err != nil {
		return nil, err
	}
	tools, err := binaryen.get(cache)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "sonicpi-build")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	plain, err := fastMemset(rb["dist/ruby.wasm"])
	if err != nil {
		return nil, err
	}
	for name, b := range tools {
		if err := write(filepath.Join(dir, name), b); err != nil {
			return nil, err
		}
	}
	for name, b := range map[string][]byte{"ruby.wasm": plain, "shim.wat": shimWat, "canonical.wat": canonicalWat, "javascript.wat": javascriptWat} {
		if err := write(filepath.Join(dir, name), b); err != nil {
			return nil, err
		}
	}
	node := func(tool string, args ...string) error {
		cmd := exec.Command("node", append([]string{filepath.Join("bin", tool)}, args...)...)
		cmd.Dir = dir
		if b, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s %s: %w\n%s", tool, strings.Join(args, " "), err, b)
		}
		return nil
	}
	for _, name := range []string{"shim", "canonical", "javascript"} {
		if err := node("wasm-as", name+".wat", "-o", name+".wasm"); err != nil {
			return nil, err
		}
	}
	// the features are those Ruby is compiled for, and no more
	if err := node("wasm-merge", "ruby.wasm", "ruby", "canonical.wasm", "canonical_abi", "javascript.wasm", "rb-js-abi-host", "shim.wasm", "shim",
		"--enable-bulk-memory", "--enable-sign-ext", "--enable-nontrapping-float-to-int", "--enable-mutable-globals", "-o", "joined.wasm"); err != nil {
		return nil, err
	}
	joined, err := os.ReadFile(filepath.Join(dir, "joined.wasm"))
	if err != nil {
		return nil, err
	}
	mem, err := started(context.Background(), joined, program)
	if err != nil {
		return nil, err
	}
	if err := leaveOut(mem); err != nil {
		return nil, err
	}
	if err := leaveGems(mem); err != nil {
		return nil, err
	}
	return finish(joined, mem)
}

func write(name string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, b, 0o644)
}

// get is the files of a source, from the cache or fetched. Bytes that are not
// those it is held to are used for nothing.
func (s source) get(cache string) (map[string][]byte, error) {
	kept := filepath.Join(cache, s.sha256+".tgz")
	b, err := os.ReadFile(kept)
	if err != nil || sum(b) != s.sha256 {
		resp, err := http.Get(s.url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("%s: %s", s.url, resp.Status)
		}
		if b, err = io.ReadAll(io.LimitReader(resp.Body, 200<<20)); err != nil {
			return nil, err
		}
		if got := sum(b); got != s.sha256 {
			return nil, fmt.Errorf("%s is not the file it was: its sha256 is %s, and not %s", s.url, got, s.sha256)
		}
		if err := write(kept, b); err != nil {
			return nil, err
		}
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, f := range s.files {
		want[path.Join("package", f)] = true
	}
	out := map[string][]byte{}
	for tr := tar.NewReader(zr); len(out) < len(s.files); {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s does not hold all of %v", s.url, s.files)
		}
		if err != nil {
			return nil, err
		}
		if !want[h.Name] {
			continue
		}
		f, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		out[strings.TrimPrefix(h.Name, "package/")] = f
	}
	return out, nil
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
