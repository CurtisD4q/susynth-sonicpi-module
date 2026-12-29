package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/langhelp"
	"github.com/CurtisD4q/susynth/kit/modwire"
)

// These ask the helper program itself, started as susynth starts it for its
// language, with the reader.wasm that READER names beside it. Without READER they
// are left out: CI has it (the job "language").

var folder string // with the helper and the reader, as a module has them

func TestMain(m *testing.M) {
	if os.Getenv("READER") == "" {
		fmt.Println("READER is not set: the language in the helper is not tested")
		os.Exit(0)
	}
	dir, err := os.MkdirTemp("", "sonicpi-helper")
	if err != nil {
		panic(err)
	}
	folder = dir
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	b, err := os.ReadFile(os.Getenv("READER"))
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "reader.wasm"), b, 0o644); err != nil {
		fail(err)
	}
	if b, err := exec.Command("go", "build", "-o", filepath.Join(dir, "helper"), ".").CombinedOutput(); err != nil {
		fail(fmt.Errorf("building the helper: %w\n%s", err, b))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// helper is the program, running.
type helper struct {
	*langhelp.Line
	cmd  *exec.Cmd
	said *bytes.Buffer // on its standard error; to be read when it has ended
}

func start(t *testing.T) helper { return startIn(t, folder) }

func startIn(t *testing.T, folder string) helper {
	t.Helper()
	h := helper{cmd: exec.Command(filepath.Join(folder, "helper"), langhelp.Arg), said: &bytes.Buffer{}}
	h.cmd.Env = append(os.Environ(), "CANARY=in the environment")
	h.cmd.Stderr = h.said
	in, err := h.cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := h.cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := h.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if h.Line, err = langhelp.Talk(in, out, func() { h.cmd.Process.Kill() }, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		h.Stop()
		h.cmd.Wait()
		if h.said.Len() > 0 {
			t.Errorf("it wrote on its standard error: %s", h.said)
		}
	})
	return h
}

// copied is a copy of the language in the helper, with so long to answer in.
type copied struct {
	modwire.Asked
	*langhelp.Copy
}

func (h helper) open(t *testing.T, most time.Duration) copied {
	t.Helper()
	c, err := h.Open(filepath.Join(folder, "cache"), 5*time.Minute) // compiled the first time
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return copied{modwire.Asked{Ask: modwire.Asker(func(q []byte) ([]byte, error) { return c.Ask(q, most) })}, c}
}

// plays is what a set gives in its first moments, from at on.
func plays(t *testing.T, c copied, at float64, code string) (events []lang.Event, err error) {
	t.Helper()
	m, err := c.Run(lang.Run{Code: code, At: at, Afresh: true})
	if err != nil || len(m) > 0 {
		return nil, errors.Join(err, fmt.Errorf("mistakes: %+v", m))
	}
	g, err := c.Until(at+0.5, 0)
	return g.Events, err
}

const good = "use_bpm 60\nlive_loop :a do\n  play 60\n  sleep 0.25\nend"

func playing(t *testing.T, c copied, at float64) {
	t.Helper()
	ev, err := plays(t, c, at, good)
	notes := 0
	for _, e := range ev {
		if e.Kind == lang.EventNote && e.Pitch == 60 {
			notes++
		}
	}
	if err != nil || notes != 2 {
		t.Errorf("a good set gives %+v (%v)", ev, err)
	}
}

// A set in the helper has nothing of the computer: not its files, not what the
// helper was started with, not the helper itself, and it starts nothing. (What the
// sandbox gives is held to, below Ruby, in language/shut.)
func TestASetInTheHelperIsShutIn(t *testing.T) {
	h := start(t)
	c := h.open(t, 10*time.Second)
	dir := t.TempDir()
	file := filepath.Join(dir, "canary")
	os.WriteFile(file, []byte("canary in a file"), 0o644)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	called := make(chan bool, 1)
	go func() {
		if c, err := ln.Accept(); err == nil {
			c.Close()
			called <- true
		}
	}()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	made := filepath.Join(dir, "made")
	for i, code := range []string{
		"File.read('" + file + "')", "File.write('" + made + "', 'x')", "File.delete('" + file + "')", "Dir.children('/').inspect", "Dir.children('" + dir + "').inspect", "load '" + file + "'",
		"ENV.to_h.inspect", "ARGV.inspect", "$stdin.read.inspect", "IO.for_fd(0).read.inspect",
		"system('touch " + made + "')", "`touch " + made + "`", "spawn('touch " + made + "')", "exec('touch " + made + "')", "fork { }", "IO.popen('id').read", "open('|id').read",
		"require 'socket'; TCPSocket.new('127.0.0.1', " + port + ")", "Process.kill(9, " + fmt.Sprint(h.cmd.Process.Pid) + ")", "Process.kill(9, Process.ppid)", "require 'fiddle'", "syscall(39)",
		"$stdout.write(\"a line\\n\")", "$stderr.write(\"a line\\n\")", "IO.for_fd(1).syswrite(\"a line\\n\")",
	} {
		ev, err := plays(t, c, float64(i), "begin\n  puts(("+code+").inspect)\nrescue Exception => e\n  puts e.class\nend")
		if err != nil { // Ruby itself ends on some of these, and another copy takes its place
			var s *langhelp.Stopped
			if !errors.As(err, &s) {
				t.Fatalf("%s: %v", code, err)
			}
			c = h.open(t, 10*time.Second)
			continue
		}
		if len(ev) != 2 || ev[1].Kind != lang.EventSaid {
			t.Errorf("%s: %+v", code, ev)
			continue
		}
		if strings.Contains(ev[1].Text, "canary") && !strings.Contains(ev[1].Text, "Errno") || strings.Contains(ev[1].Text, "CANARY") || strings.Contains(ev[1].Text, "uid=") {
			t.Errorf("%s: it got %s", code, ev[1].Text)
		}
	}
	if in, _ := os.ReadDir(dir); len(in) != 1 || in[0].Name() != "canary" {
		t.Errorf("the folder has %v", in)
	}
	select {
	case <-called:
		t.Error("it called out")
	default:
	}
	playing(t, c, 100)
	if h.Err() != nil {
		t.Errorf("the helper: %v", h.Err())
	}
}

// What Ruby cannot be stopped in is stopped at its time, and the other copy
// answers meanwhile; what takes all the memory costs its own loop.
func TestASetThatDoesNotEndInTheHelper(t *testing.T) {
	h := start(t)
	other := h.open(t, 10*time.Second)
	for _, code := range []string{"7 ** (10 ** 8)", "loop { begin; loop { 1 }; rescue Exception; retry; end }"} {
		c := h.open(t, time.Second)
		start, got := time.Now(), make(chan error, 1)
		go func() {
			_, err := plays(t, c, 0, "live_loop :a do\n  "+code+"\n  sleep 1\nend")
			got <- err
		}()
		for asked := false; ; asked = true {
			select {
			case err := <-got:
				var s *langhelp.Stopped
				if took := time.Since(start); !errors.As(err, &s) || s.Why != "no answer in 1s" || took > 5*time.Second || !asked {
					t.Errorf("%s: %v after %v", code, err, took)
				}
			default:
				if r := other.Read(good); len(r.Parts) != 1 {
					t.Errorf("the other copy: %+v", r)
				}
				continue
			}
			break
		}
	}
	c := h.open(t, 10*time.Second)
	ev, err := plays(t, c, 0, "live_loop :a do\n  x = 'a' * (900 * 1024 * 1024)\n  sleep 1\nend")
	if err != nil || len(ev) != 2 || ev[1].Kind != lang.EventMistake || !strings.Contains(ev[1].Text, "memory is full") {
		t.Errorf("900 MB: %+v (%v)", ev, err)
	}
	playing(t, c, 1)
	if h.Err() != nil {
		t.Errorf("the helper: %v", h.Err())
	}
}

// It ends when susynth does, whatever its language is doing, and it says what is
// wrong where the reader beside it is not its own.
func TestTheHelperEnds(t *testing.T) {
	cmd := exec.Command(filepath.Join(folder, "helper"), langhelp.Arg)
	in, _ := cmd.StdinPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(in, "open\t1\t60000\t%s\n", filepath.Join(folder, "cache"))
	fmt.Fprint(in, "ask\t1\t1\t60000\t{\"ask\":\"run\",\"code\":\"7 ** (10 ** 9)\",\"play\":{\"run\":{}}}\n")
	time.Sleep(2 * time.Second)
	fmt.Fprint(in, "ask\t1\t2\t60000\t{\"ask\":\"until\",\"play\":{\"to\":1}}\n")
	time.Sleep(time.Second) // it is at it now, for minutes
	in.(io.Closer).Close()
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(10 * time.Second):
		cmd.Process.Kill()
		t.Error("it goes on when susynth has ended")
	}

	elsewhere := t.TempDir()
	b, _ := os.ReadFile(filepath.Join(folder, "helper"))
	os.WriteFile(filepath.Join(elsewhere, "helper"), b, 0o755)
	was := folder
	folder = elsewhere
	defer func() { folder = was }()
	h := start(t)
	if _, err := h.Open("", time.Minute); err == nil || !strings.Contains(err.Error(), "reader.wasm: no such file") {
		t.Errorf("no reader: %v", err)
	}
	os.WriteFile(filepath.Join(elsewhere, "reader.wasm"), []byte("\x00asm\x01\x00\x00\x00"), 0o644)
	if _, err := h.Open("", time.Minute); err == nil || !strings.Contains(err.Error(), "not the file this program was built for") {
		t.Errorf("another reader: %v", err)
	}
}

// Before it opens its first copy, the helper gives up its own rights to files and
// programs (language/shut, wall_linux.go): Linux says so of every thread it has.
// Before that it has them, or it could not have read its file.
func TestTheHelperGivesUpItsRights(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("for Linux")
	}
	h := start(t)
	threads := func(want string) {
		t.Helper()
		files, _ := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/status", h.cmd.Process.Pid))
		if len(files) < 2 {
			t.Fatalf("it has %d threads", len(files))
		}
		for _, f := range files {
			if b, err := os.ReadFile(f); err == nil && !strings.Contains(string(b), "\nSeccomp:\t"+want+"\n") {
				t.Errorf("%s has no Seccomp %s", f, want)
			}
		}
	}
	threads("0")
	c := h.open(t, 10*time.Second)
	threads("2")
	playing(t, c, 0)
	threads("2")
}

// A person's tables of random numbers are read from beside the folder of modules, before the program gives up its rights, and
// play in every copy. The folder is not named to a set.
func TestAPersonsTablesPlayInTheHelper(t *testing.T) {
	data := t.TempDir()
	module := filepath.Join(data, "modules", "sonicpi")
	if err := os.MkdirAll(module, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"helper", "reader.wasm"} {
		b, err := os.ReadFile(filepath.Join(folder, f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(module, f), b, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	const byChance = "4.times { play rrand(0, 100) }"
	says := func(want string, same bool) {
		t.Helper()
		h := startIn(t, module)
		for range 2 {
			ev, err := plays(t, h.open(t, 10*time.Second), 0, byChance)
			if err != nil {
				t.Fatal(err)
			}
			var said string
			level := true
			for _, e := range ev {
				if e.Kind == lang.EventSaid {
					said += e.Text
				}
				level = level && (e.Kind != lang.EventNote || e.Pitch == 50)
			}
			if !strings.Contains(said, want) || strings.Contains(said, data) || level != same {
				t.Errorf("it says %q, not %q: %+v", said, want, ev)
			}
		}
	}
	tables := filepath.Join(data, "sonicpi-tables")
	os.Mkdir(tables, 0o755)
	says("has no tables of random numbers that can be read", false)
	// five tables, each of one number: 16384 of 32768
	b := []byte("RIFF\x74\x75\x0d\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x50\x75\x0d\x00")
	for range 441000 {
		b = append(b, 0, 0x40)
	}
	for _, kind := range []string{"", "-pink", "-light-pink", "-dark-pink", "-perlin"} {
		if err := os.WriteFile(filepath.Join(tables, "rand-stream"+kind+".wav"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	says("which are not Sonic Pi's", true)
}
