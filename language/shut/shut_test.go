package shut

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tetratelabs/wazero"

	"github.com/CurtisD4q/susynth/kit/langhelp"
	"github.com/CurtisD4q/susynth/kit/modwire"
)

var guestFile, guestSum string

func TestMain(m *testing.M) {
	if dir, addr, is := strings.Cut(os.Getenv("SHUT_WALL"), "\t"); is {
		behindTheWall(dir, addr)
		return
	}
	dir, err := os.MkdirTemp("", "shut")
	if err != nil {
		panic(err)
	}
	guestFile = filepath.Join(dir, "guest.wasm")
	cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", guestFile, "./testdata/guest")
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "building the guest: %v\n%s", err, b)
		os.Exit(1)
	}
	guestSum = sum(guestFile)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func sum(file string) string {
	b, _ := os.ReadFile(file)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func at(file string) func() (string, error) { return func() (string, error) { return file, nil } }

func opens(t *testing.T, open langhelp.Open, cache string) langhelp.Language {
	t.Helper()
	l, err := open(t.Context(), cache)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	return l
}

// got is what the guest got of what a set asks for.
func got(t *testing.T, l langhelp.Language, set string, most time.Duration) ([]string, error) {
	t.Helper()
	ctx, done := context.WithTimeout(t.Context(), most)
	defer done()
	a, err := modwire.Asker(func(q []byte) ([]byte, error) { return l.Ask(ctx, q) })(modwire.Question{Ask: modwire.AskRead, Code: set})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range a.Reading.Mistakes {
		out = append(out, m.Text)
	}
	return out, nil
}

// What runs a set is given nothing of the computer, whatever it asks for and
// however. Given a folder on purpose, the same guest finds it: so it is what is
// given that is looked at here, and this can fail.
func TestWhatIsGivenIsNothing(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, "a file")
	os.WriteFile(file, []byte("what is in it"), 0o644)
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
	sets := []string{"folders", "file " + file, "file " + filepath.Base(file), "write " + filepath.Join(folder, "new"), "write new", "input", "output", "world", "others " + ln.Addr().String()}
	shut := opens(t, Open(at(guestFile), guestSum, nil), "")
	for _, set := range sets {
		if g, err := got(t, shut, set, 10*time.Second); err != nil || len(g) > 0 {
			t.Errorf("%s: it got %q (%v)", set, g, err)
		}
	}
	if in, _ := os.ReadDir(folder); len(in) != 1 {
		t.Errorf("the folder has %v", in)
	}
	select {
	case <-called:
		t.Error("something called")
	default:
	}

	b, _ := os.ReadFile(guestFile)
	rt, mod, err := compile(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close(t.Context())
	open, err := opened(t.Context(), rt, mod, given().WithFSConfig(wazero.NewFSConfig().WithDirMount(folder, "/")).
		WithArgs("an argument").WithEnv("a", "b").WithStdin(strings.NewReader("a line")))
	if err != nil {
		t.Fatal(err)
	}
	defer open.Close()
	for set, want := range map[string]string{"folders": "folder 3", "file /a file": "read what is in it", "write /new": "wrote", "input": `read from 0: "a line"`, "world": `arguments ["an argument"]`} {
		if g, err := got(t, open, set, 10*time.Second); err != nil || len(g) == 0 || g[0] != want {
			t.Errorf("given it, %s: it got %q (%v), want %s", set, g, err, want)
		}
	}
}

// One that does not end is stopped at its time, one that takes all the memory
// there is stops at 512 MB, and neither costs another copy anything.
func TestWhatDoesNotEndIsStopped(t *testing.T) {
	open := Open(at(guestFile), guestSum, nil)
	other := opens(t, open, "")
	for _, x := range []struct {
		set  string
		most time.Duration
	}{{"loop", 300 * time.Millisecond}, {"grow", 30 * time.Second}} {
		l, start := opens(t, open, ""), time.Now()
		if g, err := got(t, l, x.set, x.most); err == nil {
			t.Errorf("%s: it answers %q", x.set, g)
		}
		if took := time.Since(start); x.set == "loop" && (took < x.most || took > x.most+2*time.Second) || took > 25*time.Second {
			t.Errorf("%s: stopped after %v", x.set, took)
		}
		if g, err := got(t, other, "world", 5*time.Second); err != nil || len(g) > 0 {
			t.Errorf("%s: another copy: %q (%v)", x.set, g, err)
		}
	}
}

// Only the file that the helper was built for is run, and it is looked for again
// when it was not there. What is compiled is kept, and done without where it
// cannot be.
func TestTheFileIsTheOneItWasBuiltFor(t *testing.T) {
	dir := t.TempDir()
	file, cache := filepath.Join(dir, "guest.wasm"), filepath.Join(dir, "cache")
	open := Open(at(file), guestSum, nil)
	if _, err := open(t.Context(), ""); err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Errorf("no file: %v", err)
	}
	b, _ := os.ReadFile(guestFile)
	os.WriteFile(file, append(b[:len(b):len(b)], 0, 1, 0), 0o644)
	if _, err := open(t.Context(), ""); err == nil || err.Error() != "guest.wasm is not the file this program was built for (its sha256 differs)" {
		t.Errorf("another file: %v", err)
	}
	os.WriteFile(file, b, 0o644)
	opens(t, open, cache)
	kept, _ := filepath.Glob(cache + "/*/*")
	if len(kept) == 0 {
		t.Error("nothing is kept of what was compiled")
	}
	for _, k := range kept { // and what is kept is spoiled
		os.WriteFile(k, []byte("not that"), 0o644)
	}
	l := opens(t, Open(at(file), guestSum, nil), cache)
	if _, err := got(t, l, "world", 5*time.Second); err != nil {
		t.Errorf("with its cache spoiled: %v", err)
	}
	opens(t, Open(at(file), guestSum, nil), "/dev/null/none")
	if _, err := os.Stat("/dev/null/none"); err == nil {
		t.Error("a folder in /dev/null")
	}
	ctx, done := context.WithCancel(t.Context())
	done()
	if _, err := Open(at(file), guestSum, nil)(ctx, ""); err != context.Canceled {
		t.Errorf("nobody waits any more: %v", err)
	}
}
