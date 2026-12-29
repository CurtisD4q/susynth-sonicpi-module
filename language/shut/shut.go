// Package shut runs the language's reader.wasm for susynth in the module's
// helper, shut in.
//
// A set is a program, and may be anybody's. The helper is a program like any
// other, with the rights of whoever runs susynth; so what runs sets is not the
// helper but a sandbox in it, wazero, as in susynth itself. A set in it has:
//
//   - no files, no network and no other programs: a WebAssembly file can only do
//     what it is given a function for, and it is given WASI's, with no folder, no
//     connection, no arguments, no environment, and nowhere to write;
//   - a clock, and 512 MB;
//   - as long to answer in as susynth says with each question. One that takes
//     longer is stopped, wherever it is.
//
// These are what susynth's own sandbox gives a module (its internal/modhost), and
// the tests hold this one to them.
package shut

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"

	"github.com/CurtisD4q/susynth/kit/langhelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/language/chance"
)

// maxPages is the most memory a copy may have, in pages of 64 KB: 512 MB.
const maxPages = 8192

// File is the reader's name, beside the helper.
const File = "reader.wasm"

//go:embed reader.sha256
var readerSum string

// Beside opens copies of the reader that lies beside the program that runs,
// which has to be the very file that this program was built for. Once it has read
// it, and before it opens a copy, the program gives up its right to everything it
// has no more use for (wall_linux.go): it is for a program that does nothing else.
func Beside() langhelp.Open {
	l := &loading{sum: strings.TrimSpace(readerSum), where: func() (string, error) {
		self, err := os.Executable()
		if err != nil {
			return "", err
		}
		return filepath.Join(filepath.Dir(self), File), nil
	}, find: func() *chance.Tables {
		self, err := os.Executable()
		if err != nil {
			return nil
		}
		home, _ := os.UserHomeDir()
		return chance.Find(self, home)
	}, then: func() {
		// where it cannot be, the sandbox is what it is everywhere
		_ = giveUp()
	}}
	return l.open
}

// Open opens copies of the reader in the file that where gives, whose SHA-256 is
// sum. The file is read and compiled once, when the first copy is asked for.
// tables are of random numbers, in place of the module's own; nil: none.
func Open(where func() (string, error), sum string, tables *chance.Tables) langhelp.Open {
	l := &loading{where: where, sum: sum, find: func() *chance.Tables { return tables }}
	return l.open
}

// loading is a reader's file that is asked for.
type loading struct {
	where func() (string, error)
	sum   string
	find  func() *chance.Tables // a person's own tables of random numbers, read here and not in the sandbox; nil: none
	then  func()                // done once the file is read and compiled, before a copy is opened; nil: nothing

	mu   sync.Mutex
	last *loaded // the last try; nil: none, or it failed
}

// loaded is a reader's file, read and compiled.
type loaded struct {
	done chan struct{} // closed when what is below is set
	rt   wazero.Runtime
	mod  wazero.CompiledModule
	err  error

	tables *chance.Tables // a person's own, for each copy; nil: none
	placed sync.Mutex
	own    map[string][]byte // the module's own
	at     map[string][]int  // and where in a new copy's memory each is
}

func (l *loading) open(ctx context.Context, cache string) (langhelp.Language, error) {
	l.mu.Lock()
	f := l.last
	if f == nil {
		f = &loaded{done: make(chan struct{})}
		l.last = f
		// it goes on though whoever asked gives up: the first time it takes many
		// seconds, and what is done is there for who asks next
		go func() {
			defer close(f.done)
			defer debug.FreeOSMemory() // the file, and what compiling took
			if f.rt, f.mod, f.err = l.load(cache); f.err != nil {
				return
			}
			if l.find != nil {
				f.tables = l.find()
			}
			if l.then != nil {
				l.then()
			}
		}()
	}
	l.mu.Unlock()
	select {
	case <-f.done:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if f.err != nil {
		l.mu.Lock()
		if l.last == f {
			l.last = nil // tried again when it is next asked for
		}
		l.mu.Unlock()
		return nil, f.err
	}
	c, err := opened(ctx, f.rt, f.mod, given())
	if err != nil {
		return nil, err
	}
	if f.tables == nil {
		return c, nil
	}
	// before anything of a set is in it
	if err := f.give(ctx, c); err != nil {
		c.Close()
		return nil, fmt.Errorf("it does not take the tables of random numbers: %w", err)
	}
	return c, nil
}

// give gives a new copy a person's tables: each is written over the module's own, which is as long, wherever that is
// in the copy's memory, and nothing else of the memory is touched. The copy has no file for it and no function that it had not. Then it is
// told, by a question like any other, whose tables they are.
func (f *loaded) give(ctx context.Context, c copied) error {
	f.placed.Lock()
	defer f.placed.Unlock()
	if f.at == nil {
		f.own, f.at = map[string][]byte{}, map[string][]int{}
	}
	for _, name := range chance.Names {
		numbers := f.tables.Table(name)
		if numbers == nil {
			continue
		}
		if f.own[name] == nil {
			f.own[name] = chance.Table(name)
		}
		own, mem := f.own[name], c.m.Memory()
		if len(numbers) != len(own) {
			return fmt.Errorf("%s is %d bytes, and not %d", name, len(numbers), len(own))
		}
		all, ok := mem.Read(0, mem.Size())
		if !ok {
			return errors.New("its memory cannot be read")
		}
		at := f.at[name] // the same in every new copy: looked for once
		is := func(i int) bool { return i+len(own) <= len(all) && bytes.Equal(all[i:i+len(own)], own) }
		if len(at) == 0 || slices.ContainsFunc(at, func(i int) bool { return !is(i) }) {
			at = nil
			for from := 0; ; {
				i := bytes.Index(all[from:], own)
				if i < 0 {
					break
				}
				at, from = append(at, from+i), from+i+len(own)
			}
			f.at[name] = at
		}
		if len(at) == 0 {
			return fmt.Errorf("it has no table %s", name)
		}
		for _, i := range at {
			if !mem.Write(uint32(i), numbers) {
				return errors.New("its memory cannot be written")
			}
		}
	}
	if said, err := c.Ask(ctx, f.tables.Question()); err != nil || string(said) != "{}" {
		return errors.Join(errors.New("it does not know whose they are"), err)
	}
	return nil
}

// opened starts a copy of a reader, which is given what world has.
func opened(ctx context.Context, rt wazero.Runtime, mod wazero.CompiledModule, world wazero.ModuleConfig) (copied, error) {
	m, err := rt.InstantiateModule(inPlace(ctx), mod, world)
	if err != nil {
		return copied{}, firstLine(err)
	}
	c := copied{m: m, alloc: m.ExportedFunction("susynth_alloc"), call: m.ExportedFunction("susynth_call"), free: m.ExportedFunction("susynth_free")}
	if c.alloc == nil || c.call == nil || c.free == nil || m.Memory() == nil {
		c.Close()
		return copied{}, errors.New("it does not export susynth_alloc, susynth_call and susynth_free")
	}
	return c, nil
}

// given is all that a copy is given of the world: a clock, which Ruby does not
// run without. There is no folder in it, no argument, nothing of the environment
// and no place to write; random numbers are wazero's own, the same each time.
func given() wazero.ModuleConfig {
	return wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize").WithSysNanotime().WithSysWalltime()
}

func (l *loading) load(cache string) (wazero.Runtime, wazero.CompiledModule, error) {
	path, err := l.where()
	if err != nil {
		return nil, nil, err
	}
	wasm, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	// what is run is what was read here, and no other bytes
	if got := fmt.Sprintf("%x", sha256.Sum256(wasm)); got != l.sum {
		return nil, nil, fmt.Errorf("%s is not the file this program was built for (its sha256 differs)", filepath.Base(path))
	}
	if cache != "" {
		if c, err := wazero.NewCompilationCacheWithDir(cache); err == nil {
			if rt, mod, err := compile(wasm, c); err == nil {
				return rt, mod, nil
			}
			// what is kept there is no use, or there is no room: done without
		}
	}
	return compile(wasm, nil)
}

func compile(wasm []byte, cache wazero.CompilationCache) (wazero.Runtime, wazero.CompiledModule, error) {
	ctx := context.Background()
	cfg := wazero.NewRuntimeConfig().WithCloseOnContextDone(true).WithMemoryLimitPages(maxPages)
	if cache != nil {
		cfg = cfg.WithCompilationCache(cache)
	}
	rt := wazero.NewRuntimeWithConfig(ctx, cfg)
	fail := func(err error) (wazero.Runtime, wazero.CompiledModule, error) {
		rt.Close(ctx)
		return nil, nil, firstLine(err)
	}
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return fail(err)
	}
	mod, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		return fail(err)
	}
	return rt, mod, nil
}

// copied is a copy of the reader, open.
type copied struct {
	m                 api.Module
	alloc, call, free api.Function
}

func (c copied) Close() { c.m.Close(context.Background()) }

func (c copied) Ask(ctx context.Context, question []byte) ([]byte, error) {
	got, err := c.alloc.Call(ctx, uint64(len(question)))
	if err != nil {
		return nil, firstLine(err)
	}
	if !c.m.Memory().Write(uint32(got[0]), question) {
		return nil, errors.New("it gave no room for the question")
	}
	if got, err = c.call.Call(ctx, got[0], uint64(len(question))); err != nil {
		return nil, firstLine(err)
	}
	at, size := uint32(got[0]>>32), uint32(got[0])
	if size > langhelp.MostAnswer {
		return nil, errors.New("its answer is too large")
	}
	out, ok := c.m.Memory().Read(at, size)
	if !ok {
		return nil, errors.New("its answer is not in its memory")
	}
	out = append([]byte(nil), out...) // the memory is the copy's, and changes
	if _, err := c.free.Call(ctx, uint64(at)); err != nil {
		return nil, firstLine(err)
	}
	return out, nil
}

// inPlace has a copy's memory stay where it is as it grows (grow_unix.go). It is
// for InstantiateModule, which is what asks for memory.
func inPlace(ctx context.Context) context.Context {
	if a := grower(); a != nil {
		return experimental.WithMemoryAllocator(ctx, a)
	}
	return ctx
}

// firstLine is an error without where in the file it was.
func firstLine(err error) error {
	if line, _, more := strings.Cut(err.Error(), "\n"); more {
		return errors.New(strings.TrimSpace(line))
	}
	return err
}
