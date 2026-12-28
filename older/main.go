// Command older has the older program, susynth-sonicpi 1.4.1, play the 34
// examples that come with Sonic Pi, and holds what comes of it against the
// checksums kept here. What this module's language plays is compared with it.
//
//	go run ./older check              # makes it all again and compares the checksums
//	go run ./older notes -work DIR    # writes the lists of notes to DIR, to read
//	go run ./older make               # writes the checksums anew
//	go run ./older voices             # holds this module's synths against it (voices.go)
//	go run ./older language           # holds the language here to the older program's notes
//
// README.md says what is in the files. The lists of notes and the sound are
// made and not kept, and nothing of this folder is in the module.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// All that the notes and the sound come from. A commit's name is a checksum of
// all that is in it, so git checks these as it fetches them.
const (
	program   = "https://github.com/CurtisD4q/susynth-sonicpi"
	programAt = "c389060ec285b89a9713d8a733989251cde981b3" // v1.4.1
	songs     = "https://github.com/sonic-pi-net/sonic-pi"
	songsAt   = "33a17f5173ba5421ab69041161823ad20a5014c2" // its examples, etc/examples; the commit 1.4.1's own tests use

	kept     = "older" // the folder of the checksums, from the top of the repository
	seconds  = 120     // of each example. All that any of them has to show is in it: three need more than 60
	examples = 34
)

const usage = `go run ./older check [-work DIR]    make it all again, and compare the checksums
go run ./older notes -work DIR      write the lists of notes to DIR/notes
go run ./older make [-work DIR]     write the checksums anew, into older/
go run ./older voices [-work DIR]   hold this module's synths against the older program's
go run ./older language [-work DIR] [-write]
                                    hold the language here to the older program's notes
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	flags := flag.NewFlagSet("older", flag.ExitOnError)
	flags.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
		flags.PrintDefaults()
	}
	work := flags.String("work", "", "a new or empty folder outside the repository to work in; it is kept, with the notes and the sound in it (default: one that is taken away after)")
	record := flags.Bool("record", false, "with voices: write voices/testdata/sound.txt, from the older program: only with the owner's word")
	rewrite := flags.Bool("write", false, "for language: write its checksums anew")
	flags.Parse(os.Args[2:])
	var err error
	switch cmd := os.Args[1]; {
	case flags.NArg() > 0:
		flags.Usage()
		os.Exit(2)
	case cmd == "make":
		err = in(*work, func(work string) error { return makeAll(work, kept) })
	case cmd == "check":
		err = in(*work, func(work string) error {
			again := filepath.Join(work, "again")
			if err := makeAll(work, again); err != nil {
				return err
			}
			return report(compare(kept, again))
		})
	case cmd == "voices":
		err = in(*work, func(work string) error { return voicesCheck(work, *record) })
	case cmd == "language":
		err = in(*work, func(work string) error { return againstLanguage(work, *rewrite) })
	case cmd == "notes" && *work != "":
		err = in(*work, notesOnly)
	default:
		flags.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "older:", err)
		os.Exit(1)
	}
}

// in runs do in the folder work, made if it is not there, or in one of its own.
func in(work string, do func(string) error) error {
	if work == "" {
		dir, err := os.MkdirTemp("", "older-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		return do(dir)
	}
	work, err := filepath.Abs(work)
	if err != nil {
		return err
	}
	if err := outside(work); err != nil {
		return err
	}
	if err := os.MkdirAll(work, 0o755); err != nil {
		return err
	}
	if has, err := os.ReadDir(work); err != nil || len(has) > 0 {
		return errors.Join(err, fmt.Errorf("%s is not empty: nothing here is made from what was there before", work))
	}
	return do(work)
}

// outside says no to a folder in this repository: the lists of notes do not go
// in it.
func outside(dir string) error {
	top, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return fmt.Errorf("this is run from the repository it is in: %w", err)
	}
	repo, err := filepath.EvalSymlinks(strings.TrimSpace(string(top)))
	if err != nil {
		return err
	}
	// what there is of dir by its real name, as it may not be there yet
	rest := ""
	for {
		real, err := filepath.EvalSymlinks(dir)
		if err == nil {
			dir = filepath.Join(real, rest)
			break
		}
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(dir) == dir {
			return err
		}
		dir, rest = filepath.Dir(dir), filepath.Join(filepath.Base(dir), rest)
	}
	if rel, err := filepath.Rel(repo, dir); err == nil && filepath.IsLocal(rel) {
		return fmt.Errorf("%s is in this repository, and the lists of notes do not go in it: name a folder outside", dir)
	}
	return nil
}

// A stage is what is in a work folder once both repositories are cloned and
// the older program is built.
type stage struct {
	src, sets string
	names     []string // the examples, as "wizard/tilburg_2"
	program   player
}

func prepare(work string) (stage, error) {
	s := stage{src: filepath.Join(work, "susynth-sonicpi")}
	repo := filepath.Join(work, "sonic-pi")
	fmt.Println("cloning", program, programAt[:7])
	if err := clone(program, programAt, s.src, ""); err != nil {
		return s, err
	}
	fmt.Println("cloning", songs, songsAt[:7])
	if err := clone(songs, songsAt, repo, "etc/examples"); err != nil {
		return s, err
	}
	s.sets = filepath.Join(repo, "etc", "examples")
	var err error
	if s.names, err = setsIn(s.sets); err != nil {
		return s, err
	}
	if len(s.names) != examples {
		return s, fmt.Errorf("%d examples, not %d", len(s.names), examples)
	}
	version, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		return s, err
	}
	fmt.Printf("building with %s on %s/%s\n", bytes.TrimSpace(version), runtime.GOOS, runtime.GOARCH)
	s.program = player{bin: filepath.Join(work, "bin", "susynth-sonicpi"), home: filepath.Join(work, "home")}
	return s, s.program.build(s.src)
}

// notesOnly writes the lists of notes to work/notes, and says of each whether
// it is the one whose checksum is kept.
func notesOnly(work string) error {
	s, err := prepare(work)
	if err != nil {
		return err
	}
	dir := filepath.Join(work, "notes")
	fmt.Printf("the notes of %d examples, %d seconds of each\n", len(s.names), seconds)
	if err := s.program.allNotes(s, dir); err != nil {
		return err
	}
	sums, err := sumsOf(s.names, dir)
	if err != nil {
		return err
	}
	was, err := readSums(filepath.Join(kept, "notes.tsv"))
	if err != nil {
		return err
	}
	same := 0
	for i, name := range s.names {
		if sums[i] == was[name] {
			same++
		} else {
			fmt.Printf("DIFFERS %s: not the notes whose checksum is kept\n", name)
		}
	}
	fmt.Printf("written to %s: %d of %d are those whose checksums are kept\n", dir, same, len(s.names))
	return nil
}

// makeAll clones, builds and plays in work, and writes the checksums of what
// comes of it, and the table of the examples, in into.
func makeAll(work, into string) error {
	s, err := prepare(work)
	if err != nil {
		return err
	}
	fmt.Printf("playing %d examples, %d seconds of each\n", len(s.names), seconds)
	notes, levels, sound := filepath.Join(work, "notes"), filepath.Join(work, "levels"), filepath.Join(work, "sound")
	if err := s.program.allNotes(s, notes); err != nil {
		return err
	}
	sounds := make([]string, len(s.names))
	if err := each(s.names, func(i int, name string) error {
		wav := filepath.Join(sound, name+".wav")
		if err := s.program.render(filepath.Join(s.sets, name+".rb"), wav); err != nil {
			return err
		}
		sum, list, err := measureWAV(wav)
		if err != nil {
			return err
		}
		sounds[i] = sum
		return write(filepath.Join(levels, name+".tsv"), list)
	}); err != nil {
		return err
	}
	if err := sameAsItsOwn(s.src, notes, s.names); err != nil {
		return err
	}

	fmt.Println("the notes again, with other random numbers")
	if err := otherTables(filepath.Join(s.src, "internal", "rubyvm", "randstream")); err != nil {
		return err
	}
	q := player{bin: filepath.Join(work, "bin-other", "susynth-sonicpi"), home: filepath.Join(work, "home-other")}
	if err := q.build(s.src); err != nil {
		return err
	}
	other := filepath.Join(work, "notes-other")
	if err := q.allNotes(s, other); err != nil {
		return err
	}

	table, err := tableOf(s.names, s.sets, notes, other)
	if err != nil {
		return err
	}
	if err := write(filepath.Join(into, "EXAMPLES.md"), table); err != nil {
		return err
	}
	return keep(into, s.names, notes, levels, sounds)
}

// keep writes the three lists of checksums.
func keep(into string, names []string, notes, levels string, sounds []string) error {
	n, err := sumsOf(names, notes)
	if err != nil {
		return err
	}
	l, err := sumsOf(names, levels)
	if err != nil {
		return err
	}
	return errors.Join(
		write(filepath.Join(into, "notes.tsv"), sumTable("the list of its notes", names, n)),
		write(filepath.Join(into, "levels.tsv"), sumTable("the list of its levels", names, l)),
		write(filepath.Join(into, "sound.tsv"), sumTable("its sound, a WAV file", names, sounds)))
}

// clone fetches one commit into dir, and of its files only those under part.
func clone(url, commit, dir, part string) error {
	steps := [][]string{{"init", "-q", dir}, {"-C", dir, "remote", "add", "origin", url}}
	if part != "" {
		steps = append(steps, []string{"-C", dir, "sparse-checkout", "set", part})
	}
	steps = append(steps,
		[]string{"-C", dir, "fetch", "-q", "--depth", "1", "--filter=blob:none", "origin", commit},
		[]string{"-C", dir, "checkout", "-q", commit})
	for _, args := range steps {
		if err := run(nil, "git", args...); err != nil {
			return err
		}
	}
	return nil
}

// A player is the older program, built, with a home folder of its own: no
// settings, no samples and no compiled Ruby but what it makes there.
type player struct{ bin, home, tags string }

func (p player) build(src string) error {
	if err := os.MkdirAll(p.home, 0o755); err != nil {
		return err
	}
	if err := run(append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=-mod=vendor", "GOWORK=off"),
		"go", "build", "-C", src, "-trimpath", "-tags", p.tags, "-o", p.bin, "./cmd/susynth-sonicpi"); err != nil {
		return err
	}
	return p.run("warm") // Ruby compiled once, before several want it
}

func (p player) run(args ...string) error {
	env := []string{"HOME=" + p.home, "PATH=" + os.Getenv("PATH"), "LANG=C.UTF-8", "TZ=UTC"}
	for _, k := range []string{"GOMAXPROCS", "GODEBUG", "TMPDIR"} { // to try whether they matter
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return run(env, p.bin, args...)
}

// allNotes writes the notes of every example in dir.
func (p player) allNotes(s stage, dir string) error {
	return each(s.names, func(_ int, name string) error {
		return p.notes(filepath.Join(s.sets, name+".rb"), filepath.Join(dir, name+".tsv"))
	})
}

// notes writes what Ruby says as it runs set: "susynth-sonicpi events" without
// its first column, which is when Go asked and not when anything sounds.
func (p player) notes(set, out string) error {
	raw := out + ".raw"
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := p.run("events", "-seconds", fmt.Sprint(seconds), "-o", raw, set); err != nil {
		return err
	}
	b, err := os.ReadFile(raw)
	if err != nil {
		return err
	}
	return errors.Join(os.Remove(raw), os.WriteFile(out, withoutFirst(b), 0o644))
}

func withoutFirst(b []byte) []byte {
	var out bytes.Buffer
	for line := range bytes.Lines(b) {
		_, rest, _ := bytes.Cut(line, []byte("\t"))
		out.Write(rest)
	}
	return out.Bytes()
}

// render writes the set's sound. The program ends with 1 when a loop of the set
// stopped with an error, and has then rendered all the same: the error is in
// the notes.
func (p player) render(set, out string) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	err := p.run("render", "-seconds", fmt.Sprint(seconds), "-o", out, set)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		if _, serr := os.Stat(out); serr == nil {
			return nil
		}
	}
	return err
}

// sameAsItsOwn holds the notes against those the older program's own repository
// keeps of the first 16 seconds, recorded on another computer at another time.
func sameAsItsOwn(src, notes string, names []string) error {
	for _, name := range names {
		own, err := os.ReadFile(filepath.Join(src, "testdata", "golden", "sonicpi", name+".events"))
		if err != nil {
			return err
		}
		own, _, _ = bytes.Cut(own, []byte("exit\t"))
		here, err := os.ReadFile(filepath.Join(notes, name+".tsv"))
		if err != nil {
			return err
		}
		if !bytes.HasPrefix(here, withoutFirst(own)) {
			return fmt.Errorf("%s: its first 16 seconds are not those in the older program's testdata/golden", name)
		}
	}
	fmt.Printf("the first 16 seconds of all %d are those the older program's own repository has\n", len(names))
	return nil
}

// otherTables turns each table of random numbers round, back to front: as many
// numbers, spread as they were, in another order.
func otherTables(dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.s16"))
	if err != nil || len(files) != 5 {
		return errors.Join(err, fmt.Errorf("%d tables of random numbers, not 5", len(files)))
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		n := len(b) / 2
		out := make([]byte, 2*n)
		for i := range n {
			binary.LittleEndian.PutUint16(out[2*i:], binary.LittleEndian.Uint16(b[2*(n-1-i):]))
		}
		if err := os.WriteFile(f, out, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// setsIn are the sets in dir, as "wizard/tilburg_2", in order.
func setsIn(dir string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".rb" {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		names = append(names, strings.TrimSuffix(filepath.ToSlash(rel), ".rb"))
		return err
	})
	slices.Sort(names)
	return names, err
}

// each does do for every name, a few at once.
func each(names []string, do func(i int, name string) error) error {
	errs := make([]error, len(names))
	turn := make(chan struct{}, max(1, runtime.NumCPU()))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			turn <- struct{}{}
			defer func() { <-turn }()
			if err := do(i, name); err != nil {
				errs[i] = fmt.Errorf("%s: %w", name, err)
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

func run(env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w\n%s", filepath.Base(name), strings.Join(args, " "), err, bytes.TrimSpace(out))
	}
	return nil
}

func write(file string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, b, 0o644)
}
