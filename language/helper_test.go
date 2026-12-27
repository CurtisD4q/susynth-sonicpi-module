package language_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/lang/langtest"
	"github.com/CurtisD4q/susynth/kit/langhelp"
	"github.com/CurtisD4q/susynth/kit/modwire"
)

// helped starts the module's helper as susynth does, for its language, with the
// reader beside it, and gives what opens a copy there.
func helped(t *testing.T) func() (lang.Reader, error) {
	t.Helper()
	dir := t.TempDir()
	if b, err := exec.Command("go", "build", "-o", filepath.Join(dir, "helper"), "../cmd/susynth-sonicpi-fx").CombinedOutput(); err != nil {
		t.Fatalf("building the helper: %v\n%s", err, b)
	}
	b, err := os.ReadFile(readerFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "reader.wasm"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(filepath.Join(dir, "helper"), langhelp.Arg)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	l, err := langhelp.Talk(in, out, func() { cmd.Process.Kill() }, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Stop(); cmd.Wait() })
	return func() (lang.Reader, error) {
		c, err := l.Open("", 5*time.Minute)
		if err != nil {
			return nil, err
		}
		return inHelper{modwire.Asked{Ask: modwire.Asker(func(q []byte) ([]byte, error) { return c.Ask(q, 10*time.Second) })}, c}, nil
	}
}

type inHelper struct {
	modwire.Asked
	c *langhelp.Copy
}

func (h inHelper) Close() error { h.c.Close(); return nil }

// The same is so of the language in the module's helper, which is how susynth is
// to run it: the same notes, however they are asked for.
func TestTheNotesAreTheSameInTheHelper(t *testing.T) {
	langtest.CheckNotes(t, helped(t), songs...)
}
