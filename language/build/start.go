package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// The functions of Ruby that start it, as ruby.wasm's bindings name them.
const (
	fnRealloc = "cabi_realloc"
	fnInit    = "ruby-init: func(args: list<string>) -> ()"
	fnEval    = "rb-eval-string-protect: func(str: string) -> tuple<handle<rb-abi-value>, s32>"
)

// started starts Ruby, has it evaluate each of program, and gives its memory
// as it is then, with nothing running.
//
// Memory is all there is to keep. Beside it Ruby has the globals of the joined
// file: Asyncify's state and the place of what it last put aside, the stack's
// place, and the shim's one. With nothing running they are what a new instance
// has, which is checked, but for the second, which Asyncify sets before it
// reads it.
func started(ctx context.Context, wasm []byte, program []string) ([]byte, error) {
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig())
	defer rt.Close(ctx)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return nil, err
	}
	// no files, no arguments, no environment, wazero's clock that stands still
	// and its chances that are the same each time; what Ruby says is for here
	var said bytesBuffer
	m, err := rt.InstantiateWithConfig(ctx, wasm, wazero.NewModuleConfig().WithStartFunctions().WithStdout(&said).WithStderr(&said))
	if err != nil {
		return nil, err
	}
	before := globals(m)
	if _, err := m.ExportedFunction("_initialize").Call(ctx); err != nil {
		return nil, err
	}
	mem := m.Memory()
	put := func(s string) (uint64, uint64, error) {
		r, err := m.ExportedFunction(fnRealloc).Call(ctx, 0, 0, 1, uint64(len(s)+1))
		if err != nil {
			return 0, 0, err
		}
		if !mem.Write(uint32(r[0]), append([]byte(s), 0)) {
			return 0, 0, errors.New("Ruby's memory is too small")
		}
		return r[0], uint64(len(s)), nil
	}
	// -e gives Ruby a script, so that it does not look for one
	args := []string{"ruby", "--disable-gems", "-W0", "-e", "nil"}
	list, err := m.ExportedFunction(fnRealloc).Call(ctx, 0, 0, 4, uint64(8*len(args)))
	if err != nil {
		return nil, err
	}
	for i, a := range args {
		p, n, err := put(a)
		if err != nil {
			return nil, err
		}
		mem.WriteUint32Le(uint32(list[0])+uint32(8*i), uint32(p))
		mem.WriteUint32Le(uint32(list[0])+uint32(8*i+4), uint32(n))
	}
	if _, err := m.ExportedFunction(fnInit).Call(ctx, list[0], uint64(len(args))); err != nil {
		return nil, fmt.Errorf("Ruby does not start: %w\n%s", err, said.String())
	}
	for i, code := range program {
		p, n, err := put("begin; " + code + "; rescue Exception => e; $stderr.write(e.full_message(highlight: false)); end")
		if err != nil {
			return nil, err
		}
		r, err := m.ExportedFunction(fnEval).Call(ctx, p, n)
		if err != nil {
			return nil, fmt.Errorf("part %d of the program: %w\n%s", i, err, said.String())
		}
		b, ok := mem.Read(uint32(r[0]), 8)
		if !ok || binary.LittleEndian.Uint32(b[4:]) != 0 || said.String() != "" {
			return nil, fmt.Errorf("part %d of the program did not end well\n%s", i, said.String())
		}
	}
	after := globals(m)
	if len(after) == 4 {
		before[1], after[1] = 0, 0
	}
	if len(after) != 4 || fmt.Sprint(after) != fmt.Sprint(before) {
		return nil, fmt.Errorf("Ruby is not at rest: its globals are %v, and were %v", after, before)
	}
	b, _ := mem.Read(0, mem.Size())
	return append([]byte(nil), b...), nil
}

func globals(m api.Module) (out []uint64) {
	in := m.(experimental.InternalModule)
	for i := range in.NumGlobal() {
		out = append(out, in.Global(i).Get())
	}
	return out
}

// bytesBuffer is what Ruby writes.
type bytesBuffer struct{ b []byte }

func (b *bytesBuffer) Write(p []byte) (int, error) { b.b = append(b.b, p...); return len(p), nil }
func (b *bytesBuffer) String() string              { return string(b.b) }
