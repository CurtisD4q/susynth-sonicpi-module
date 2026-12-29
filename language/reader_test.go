package language_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"testing"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/modwire"

	"github.com/CurtisD4q/susynth-sonicpi-module/language/chance"
)

// The tests ask the reader.wasm that is built from this tree, in a sandbox as
// susynth's is: no files, no arguments, no environment, 512 MB. READER names
// one that is built already.
var (
	readerFile string
	sandbox    wazero.Runtime
	compiled   wazero.CompiledModule
)

func TestMain(m *testing.M) { os.Exit(tests(m)) }

func tests(m *testing.M) int {
	// a copy that is done with is a third of a gigabyte that Go lets go of in its own time
	debug.SetMemoryLimit(1 << 30)
	ctx := context.Background()
	fail := func(err error) int { fmt.Fprintln(os.Stderr, err); return 1 }
	if readerFile = os.Getenv("READER"); readerFile == "" {
		dir, err := os.MkdirTemp("", "sonicpi-reader")
		if err != nil {
			return fail(err)
		}
		defer os.RemoveAll(dir)
		readerFile = filepath.Join(dir, "reader.wasm")
		cmd := exec.Command("go", "run", "./build", "-o", readerFile)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fail(fmt.Errorf("building the reader: %w", err))
		}
	}
	b, err := os.ReadFile(readerFile)
	if err != nil {
		return fail(err)
	}
	cfg := wazero.NewRuntimeConfig().WithCloseOnContextDone(true).WithMemoryLimitPages(8192).WithMemoryCapacityFromMax(true) // so that it is not copied as it grows
	if dir := os.Getenv("READER_CACHE"); dir != "" {                                                                         // compiled once for many runs
		c, err := wazero.NewCompilationCacheWithDir(dir)
		if err != nil {
			return fail(err)
		}
		cfg = cfg.WithCompilationCache(c)
	}
	sandbox = wazero.NewRuntimeWithConfig(ctx, cfg)
	defer sandbox.Close(ctx)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, sandbox); err != nil {
		return fail(err)
	}
	if compiled, err = sandbox.CompileModule(ctx, b); err != nil {
		return fail(err)
	}
	return m.Run()
}

// What this tree builds is the same file everywhere: shut/reader.sha256 has its sum,
// and a change to what goes into it changes that too.
func TestTheReaderIsTheSameEverywhere(t *testing.T) {
	b, err := os.ReadFile(readerFile)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile("shut/reader.sha256")
	if got := fmt.Sprintf("%x\n", sha256.Sum256(b)); got != string(want) {
		t.Errorf("the reader's SHA-256 is %sand shut/reader.sha256 says %sIf something that goes into it was changed, write the new one there.", got, want)
	}
	if !bytes.Contains(b, chance.Table("white")[1000:2000]) {
		t.Error("it does not have this module's own table of random numbers")
	}
}

// reader is a new instance of the module, asked as susynth asks it.
type reader struct {
	modwire.Asked
	m    api.Module
	call func([]byte) ([]byte, error)
	raw  *[]byte // its last answer, as it crosses
}

func (r reader) Close() error { return r.m.Close(context.Background()) }

func opened() (reader, error) {
	ctx := context.Background()
	m, err := sandbox.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize").WithSysNanotime().WithSysWalltime())
	if err != nil {
		return reader{}, err
	}
	raw := new([]byte)
	call := func(q []byte) ([]byte, error) {
		at, err := m.ExportedFunction("susynth_alloc").Call(ctx, uint64(len(q)))
		if err != nil {
			return nil, err
		}
		if !m.Memory().Write(uint32(at[0]), q) {
			return nil, errors.New("no room for a question")
		}
		got, err := m.ExportedFunction("susynth_call").Call(ctx, at[0], uint64(len(q)))
		if err != nil {
			return nil, err
		}
		b, ok := m.Memory().Read(uint32(got[0]>>32), uint32(got[0]))
		if !ok {
			return nil, errors.New("an answer that is not in its memory")
		}
		b = append([]byte(nil), b...)
		*raw = b
		_, err = m.ExportedFunction("susynth_free").Call(ctx, got[0]>>32)
		return b, err
	}
	return reader{modwire.Asked{Ask: modwire.Asker(call)}, m, call, raw}, nil
}

func open(t *testing.T) reader {
	t.Helper()
	r, err := opened()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func openLang() (lang.Reader, error) {
	r, err := opened()
	if err != nil {
		return nil, err
	}
	return r, nil
}
