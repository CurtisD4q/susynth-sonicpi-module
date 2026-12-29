package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// What is kept is whole: each of the 34 examples has its three checksums. And
// it is no more than that: no list of notes, no levels and no sound.
func TestWhatIsKept(t *testing.T) {
	for _, f := range []string{"notes.tsv", "sound.tsv", "levels.tsv"} {
		if _, err := readSums(f); err != nil {
			t.Error(err)
		}
	}
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !slices.Contains([]string{"notes.tsv", "sound.tsv", "levels.tsv", "language.tsv", "EXAMPLES.md", "EXAMPLES-HERE.md", "TESTS.md", "README.md", "into"}, f.Name()) && filepath.Ext(f.Name()) != ".go" {
			t.Errorf("%s: the lists that the script makes do not go in the repository", f.Name())
		}
	}
	if d, err := compare(".", "."); err != nil || len(d) > 0 {
		t.Errorf("not the same as itself: %v %v", d, err)
	}
}

// madeUp writes 34 examples' notes and levels, which are nobody's, in dir, and
// gives their names.
func madeUp(t *testing.T, dir string) []string {
	t.Helper()
	names := make([]string, examples)
	for i := range names {
		names[i] = fmt.Sprintf("made/up_%02d", i)
		notes := fmt.Sprintf("ev\t0.000000\tl\t1\tp\tbeep\tn=%d.0,amp=1.0,id=1\t1\nev\t1.000000\tl\t1\tp\tbeep\tn=%d.0,amp=1.0,id=2\t1\n", 40+i, 41+i)
		if err := write(filepath.Join(dir, "notes", names[i]+".tsv"), []byte(notes)); err != nil {
			t.Fatal(err)
		}
		if err := write(filepath.Join(dir, "levels", names[i]+".tsv"), fmt.Appendf(nil, "second\tleft dB\tright dB\n0\t-%d.00\t-20.00\n", i)); err != nil {
			t.Fatal(err)
		}
	}
	return names
}

// One note, one second's level, one byte of the sound or one entry of the table
// that is not as it was is told, with the example it is in.
func TestTheCheckCanFail(t *testing.T) {
	lists := t.TempDir()
	names := madeUp(t, lists)
	sounds := make([]string, len(names))
	for i := range sounds {
		sounds[i] = sumOf([]byte{byte(i)})
	}
	checksums := func(table string) string {
		dir := t.TempDir()
		if err := keep(dir, names, filepath.Join(lists, "notes"), filepath.Join(lists, "levels"), sounds); err != nil {
			t.Fatal(err)
		}
		if err := write(filepath.Join(dir, "EXAMPLES.md"), []byte(table)); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	change := func(file, from, to string) func() {
		return func() {
			file := filepath.Join(lists, file)
			b, err := os.ReadFile(file)
			if err != nil || strings.Count(string(b), from) != 1 {
				t.Fatalf("%s has not one %q (%v)", file, from, err)
			}
			if err := write(file, []byte(strings.Replace(string(b), from, to, 1))); err != nil {
				t.Fatal(err)
			}
		}
	}
	was := checksums("a table")
	if d, err := compare(was, checksums("a table")); err != nil || len(d) > 0 || report(d, err) != nil {
		t.Fatalf("the same twice, and it differs: %q %v", d, err)
	}
	for _, c := range []struct {
		what, table, want string
		do                func()
	}{
		{"one note", "a table", "made/up_07: the notes", change("notes/made/up_07.tsv", "n=48.0", "n=49.0")},
		{"one byte of a sound", "a table", "made/up_03: the sound, but", func() { sounds[3] = sumOf([]byte("another")) }},
		{"a sound and its level", "a table", "made/up_05: the sound, and", func() {
			sounds[5] = sumOf([]byte("another"))
			change("levels/made/up_05.tsv", "-5.00", "-5.01")()
		}},
		{"the table", "another", "EXAMPLES.md", func() {}},
	} {
		c.do()
		is := checksums(c.table)
		d, err := compare(was, is)
		if err != nil || len(d) != 1 || !strings.HasPrefix(d[0], c.want) {
			t.Errorf("%s changed: told %q, not %q (%v)", c.what, d, c.want, err)
		}
		if err := report(d, err); err == nil || !strings.Contains(err.Error(), "go run ./older notes -work DIR") {
			t.Errorf("%s changed: the check ends with %v", c.what, err)
		}
		was = checksums("a table") // the next change on its own
	}
}

func TestTheListsStayOutsideTheRepository(t *testing.T) {
	top, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{top, filepath.Join(top, "older", "notes"), filepath.Join(top, "not", "there")} {
		if outside(dir) == nil {
			t.Errorf("%s is taken, and it is in the repository", dir)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(top, link); err != nil {
		t.Fatal(err)
	}
	if outside(filepath.Join(link, "notes")) == nil {
		t.Error("a link into the repository is taken")
	}
	for _, dir := range []string{t.TempDir(), filepath.Join(t.TempDir(), "not", "there"), top + "-beside"} {
		if err := outside(dir); err != nil {
			t.Error(err)
		}
	}
}

func TestWhatOtherRandomNumbersDo(t *testing.T) {
	play := func(at, name, n, amp, id string) ev {
		return ev{at: at, loop: "l", kind: "p", name: name, opts: map[string]string{"n": n, "amp": amp, "id": id}}
	}
	was := []ev{{at: "0", loop: "l", kind: "f", name: "echo", opts: map[string]string{"id": "1"}}, play("0", "beep", "60", "1", "2")}
	for want, is := range map[string][]ev{
		"nothing": {was[0], play("0", "beep", "60", "1", "7")},
		"shades":  {was[0], play("0", "beep", "60", "0.5", "2")},
		"pitches": {was[0], play("0", "beep", "62", "1", "2")},
		"times":   {was[0], play("0.5", "beep", "60", "1", "2")},
	} {
		if got := change(was, is); got != want {
			t.Errorf("%s: %s", want, got)
		}
	}
}
