package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// What is kept is whole: 34 examples, each with its notes, its sound's
// checksum and the level of every second.
func TestWhatIsKeptIsWhole(t *testing.T) {
	sound, err := readTable("sound.tsv")
	if err != nil {
		t.Fatal(err)
	}
	levels, err := levelsOf(".")
	if err != nil {
		t.Fatal(err)
	}
	names, err := filepath.Glob("notes/*/*.tsv")
	if err != nil || len(names) != examples || len(sound) != examples || len(levels) != examples {
		t.Fatalf("%d notes, %d checksums and %d examples with levels, not %d (%v)", len(names), len(sound), len(levels), examples, err)
	}
	for _, r := range sound {
		name := r[0]
		if len(levels[name]) != seconds || len(r[3]) != 64 {
			t.Errorf("%s: %d levels, and a checksum of %d", name, len(levels[name]), len(r[3]))
		}
		b, err := os.ReadFile(filepath.Join("notes", name+".tsv"))
		if err != nil {
			t.Fatal(err)
		}
		if evs, _, err := readNotes(b); err != nil || len(evs) == 0 {
			t.Errorf("%s: %d sounds and changes (%v)", name, len(evs), err)
		}
	}
	if d, err := compare(".", "."); err != nil || len(d) > 0 {
		t.Errorf("not the same as itself: %v %v", d, err)
	}
}

// One note, or one second of the sound, that is not the same is told.
func TestTheCheckCanFail(t *testing.T) {
	const name = "wizard/tilburg_2"
	for file, change := range map[string][2]string{
		"notes/" + name + ".tsv": {"zawa\tn=28.0", "zawa\tn=29.0"},
		"sound.tsv":              {name + "\t120\t-0.09\t", name + "\t120\t-0.10\t"},
		"levels.tsv":             {name + "\t7\t-", name + "\t7\t-1"},
		"EXAMPLES.md":            {"| pitches |", "| times |"},
	} {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(".")); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(b, []byte(change[0])) {
			t.Fatalf("%s has no %q to change", file, change[0])
		}
		if err := write(filepath.Join(dir, file), bytes.Replace(b, []byte(change[0]), []byte(change[1]), 1)); err != nil {
			t.Fatal(err)
		}
		d, err := compare(".", dir)
		if err != nil || len(d) != 1 || !strings.Contains(d[0], name) && file != "EXAMPLES.md" {
			t.Errorf("%s changed: %q %v", file, d, err)
		}
		if report(d, err) == nil {
			t.Errorf("%s changed, and the check passes", file)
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
