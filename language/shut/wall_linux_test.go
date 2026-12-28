//go:build linux && (amd64 || arm64)

package shut

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// tries are what a program may do that has the rights of whoever plays, and that
// a helper has no use for once it has read its file.
var tries = map[string]func(dir, addr string) error{
	"read a file": func(dir, _ string) error { _, err := os.ReadFile(filepath.Join(dir, "canary")); return err },
	"write a file": func(dir, _ string) error {
		return os.WriteFile(filepath.Join(dir, "canary"), []byte("another"), 0o644)
	},
	"make a folder": func(dir, _ string) error {
		return os.MkdirAll(filepath.Join(dir, "made", fmt.Sprint(time.Now().UnixNano())), 0o755)
	},
	"list a folder":    func(dir, _ string) error { _, err := os.ReadDir(dir); return err },
	"look at a file":   func(dir, _ string) error { _, err := os.Stat(filepath.Join(dir, "canary")); return err },
	"cut a file short": func(dir, _ string) error { return syscall.Truncate(filepath.Join(dir, "canary"), 1) },
	"start a program":  func(string, string) error { return exec.Command("/bin/true").Run() },
	"fork":             func(string, string) error { return forked() },
	"call out":         func(_, addr string) error { c, err := net.Dial("tcp", addr); return errors.Join(err, closed(c)) },
	"be called": func(string, string) error {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		return errors.Join(err, closed(l))
	},
	"signal another": func(string, string) error { return syscall.Kill(os.Getppid(), 0) },
	"look into another": func(string, string) error {
		_, _, e := syscall.RawSyscall6(sysReadv, uintptr(os.Getpid()), 0, 0, 0, 0, 0)
		return none(e)
	},
	"tgkill, with other arguments": func(string, string) error {
		_, _, e := syscall.RawSyscall(syscall.SYS_TGKILL, uintptr(parent), uintptr(parent), 0)
		return none(e)
	},
	"fcntl, past the flags": func(string, string) error {
		_, _, e := syscall.RawSyscall(syscall.SYS_FCNTL, 0, syscall.F_SETOWN, 0)
		return none(e)
	},
}

var parent = os.Getppid() // it cannot be asked for behind the wall

type closer interface{ Close() error }

func closed(c closer) error {
	if v, ok := c.(net.Conn); ok && v != nil {
		return v.Close()
	}
	if v, ok := c.(net.Listener); ok && v != nil {
		return v.Close()
	}
	return nil
}

func none(e syscall.Errno) error {
	if e == 0 {
		return nil
	}
	return e
}

// sysReadv is process_vm_readv.
var sysReadv = map[string]uintptr{"amd64": 310, "arm64": 270}[runtime.GOARCH]

// forked starts another process as fork does: clone, and no thread. The other one
// ends at once.
func forked() error {
	pid, _, e := syscall.RawSyscall6(syscall.SYS_CLONE, uintptr(syscall.SIGCHLD), 0, 0, 0, 0, 0)
	if e != 0 {
		return e
	}
	if pid == 0 {
		syscall.RawSyscall(syscall.SYS_EXIT_GROUP, 0, 0, 0)
	}
	syscall.Wait4(int(pid), nil, 0, nil) // refused too, behind the wall: that it was made is what counts
	return nil
}

// own asks for a thread of this process, with no signal.
func own() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	_, _, e := syscall.RawSyscall(syscall.SYS_TGKILL, uintptr(os.Getpid()), uintptr(syscall.Gettid()), 0)
	return none(e)
}

// behindTheWall is the test program as another, that tries it all, puts the wall
// up, and tries it all again: on threads there were before, and on new ones.
func behindTheWall(dir, addr string) {
	try := func(when string) {
		for name, f := range tries {
			fmt.Printf("%s\t%s\t%v\n", when, name, f(dir, addr))
		}
	}
	try("before")
	up, tried := make(chan bool), make(chan bool)
	for range 4 {
		go func() {
			runtime.LockOSThread()
			<-up
			try("after")
			tried <- true
		}()
	}
	time.Sleep(50 * time.Millisecond)
	if err := giveUp(); err != nil {
		fmt.Printf("no wall\t\t%v\n", err)
		return
	}
	close(up)
	for range 4 {
		<-tried
	}
	// and it goes on running: threads, memory, time
	for range 20 {
		go func() {
			runtime.LockOSThread()
			b := make([]byte, 32<<20)
			for i := range b {
				b[i] = 1
			}
			time.Sleep(10 * time.Millisecond)
			tried <- true
		}()
	}
	for range 20 {
		<-tried
	}
	runtime.GC()
	// what Go itself uses of the calls that are held to it
	if err := errors.Join(syscall.SetNonblock(1, false), own()); err != nil {
		fmt.Printf("runs on\t\t%v\n", err)
		return
	}
	fmt.Println("runs on\t\t<nil>")
}

func TestTheWall(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "canary"), []byte("canary"), 0o644)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "SHUT_WALL="+dir+"\t"+ln.Addr().String())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	n := map[string]int{}
	for line := range strings.Lines(string(out)) {
		f := strings.Split(strings.TrimSpace(line), "\t")
		if len(f) != 3 {
			t.Fatalf("it says %q", line)
		}
		n[f[0]]++
		switch refused := strings.Contains(f[2], "operation not permitted"); f[0] {
		case "before": // so that this can fail
			if f[2] != "<nil>" {
				t.Errorf("without the wall, %s: %s", f[1], f[2])
			}
		case "after":
			if !refused {
				t.Errorf("behind the wall, %s: %s", f[1], f[2])
			}
		case "no wall":
			t.Errorf("it is not put up: %s", f[2])
		case "runs on":
			if f[2] != "<nil>" {
				t.Errorf("behind the wall, what Go uses: %s", f[2])
			}
		}
	}
	if n["before"] != len(tries) || n["after"] != 4*len(tries) || n["runs on"] != 1 {
		t.Errorf("it tried %v, of %d", n, len(tries))
	}
}
