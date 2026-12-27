// Command guest is a language's reader that is not Ruby, for the tests of
// language/shut: it asks the system for what a set must not have, with nothing
// between it and the sandbox. (Ruby carries a file system of its own, and says
// that there is no such file whether or not the sandbox would give it.)
package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"unsafe"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/modguest"
)

//go:wasmimport wasi_snapshot_preview1 fd_prestat_get
func prestat(fd int32, buf unsafe.Pointer) uint32

//go:wasmimport wasi_snapshot_preview1 path_open
func pathOpen(fd, look int32, path unsafe.Pointer, n uint32, flags int32, rights, more uint64, fdflags int32, opened unsafe.Pointer) uint32

//go:wasmimport wasi_snapshot_preview1 fd_read
func fdRead(fd int32, iovs unsafe.Pointer, n uint32, got unsafe.Pointer) uint32

//go:wasmimport wasi_snapshot_preview1 fd_write
func fdWrite(fd int32, iovs unsafe.Pointer, n uint32, put unsafe.Pointer) uint32

type guest struct{}

func (guest) Describe() lang.Description {
	return lang.Description{Name: "guest", Kind: lang.Notes, Extensions: []string{".guest"}, CommentMark: "#", PartWord: "part", MinTempo: 1, MaxTempo: 2}
}

type iovec struct{ at, n uint32 }

func vec(b []byte) unsafe.Pointer {
	return unsafe.Pointer(&iovec{uint32(uintptr(unsafe.Pointer(&b[0]))), uint32(len(b))})
}

var kept [][]byte

// Read does what the first word of the set says, and gives what it got as
// mistakes. Nothing got is no mistake.
func (guest) Read(code string) lang.Reading {
	var r lang.Reading
	got := func(what string, a ...any) {
		r.Mistakes = append(r.Mistakes, lang.Mistake{Text: fmt.Sprintf(what, a...)})
	}
	word, path, _ := strings.Cut(code, " ")
	switch word {
	case "folders": // that are open as it starts, after the input and the two outputs
		var buf [8]byte
		for fd := int32(3); fd < 200; fd++ {
			if prestat(fd, unsafe.Pointer(&buf)) == 0 {
				got("folder %d", fd)
			}
		}
	case "file":
		if b, err := os.ReadFile(path); err == nil {
			got("read %s", b)
		}
		name := []byte(strings.TrimPrefix(path, "/"))
		for fd := range int32(200) {
			var opened int32
			if pathOpen(fd, 0, unsafe.Pointer(&name[0]), uint32(len(name)), 0, 1<<1, 0, 0, unsafe.Pointer(&opened)) == 0 {
				got("opened by %d", fd)
			}
		}
	case "write":
		if err := os.WriteFile(path, []byte("written"), 0o644); err == nil {
			got("wrote")
		}
		if err := os.Mkdir(path+"-folder", 0o755); err == nil {
			got("made a folder")
		}
	case "input": // of the helper, which is susynth's line to it
		var b [64]byte
		var n uint32
		for fd := range int32(200) {
			if n = 0; fdRead(fd, vec(b[:]), 1, unsafe.Pointer(&n)) == 0 && n > 0 {
				got("read from %d: %q", fd, b[:n])
			}
		}
	case "output": // of the helper: what is written goes nowhere, or the line would be broken
		var n uint32
		for fd := range int32(200) {
			fdWrite(fd, vec([]byte("a line of its own\n")), 1, unsafe.Pointer(&n))
		}
	case "world":
		if len(os.Args) > 0 {
			got("arguments %q", os.Args)
		}
		if e := os.Environ(); len(e) > 0 {
			got("environment %q", e)
		}
	case "others":
		if c, err := net.Dial("tcp", path); err == nil {
			got("connected to %v", c.RemoteAddr())
		}
		if l, err := net.Listen("tcp", "127.0.0.1:0"); err == nil {
			// Go's own network within the program: nothing outside reaches it
			l.Close()
		}
		if out, err := exec.Command("/bin/sh", "-c", "id").Output(); err == nil {
			got("ran a program: %s", out)
		}
	case "loop":
		for {
		}
	case "grow":
		for {
			kept = append(kept, make([]byte, 16<<20))
		}
	}
	return r
}

func init() { modguest.Serve(guest{}) }
func main() {}
