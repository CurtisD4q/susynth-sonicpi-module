// Command older writes down what the older program, susynth-sonicpi 1.4.1,
// plays for the 34 examples that come with Sonic Pi, and checks that it still
// does. What this module's language plays is compared with it.
//
//	go run ./older make     # from clean clones, into older/
//	go run ./older check    # makes it all again and compares it with older/
//
// README.md says what is in the files. Nothing of this is in the module.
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

	seconds  = 120 // of each example. All that any of them has to show is in it: orchard_improv, bach and sonic_dreams need more than 60
	examples = 34
)

func main() {
	into := flag.String("into", "older", "the folder of the notes, the checksums and the levels")
	work := flag.String("work", "", "an empty folder to work in, which is kept with the sound in it (default: one of its own, taken away after)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "go run ./older [-into DIR] [-work DIR] make|check")
		flag.PrintDefaults()
	}
	flag.Parse()
	var err error
	switch flag.Arg(0) {
	case "make":
		err = in(*work, func(work string) error { return makeAll(work, *into) })
	case "check":
		err = in(*work, func(work string) error {
			again := filepath.Join(work, "again")
			if err := makeAll(work, again); err != nil {
				return err
			}
			return report(compare(*into, again))
		})
	default:
		flag.Usage()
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
	if err := os.MkdirAll(work, 0o755); err != nil {
		return err
	}
	if has, err := os.ReadDir(work); err != nil || len(has) > 0 {
		return errors.Join(err, fmt.Errorf("%s is not empty: nothing here is made from what was there before", work))
	}
	return do(work)
}

// makeAll clones, builds and plays in work, and writes what comes of it in into.
func makeAll(work, into string) error {
	src, sets := filepath.Join(work, "susynth-sonicpi"), filepath.Join(work, "sonic-pi")
	fmt.Println("cloning", program, programAt[:7])
	if err := clone(program, programAt, src, ""); err != nil {
		return err
	}
	fmt.Println("cloning", songs, songsAt[:7])
	if err := clone(songs, songsAt, sets, "etc/examples"); err != nil {
		return err
	}
	sets = filepath.Join(sets, "etc", "examples")
	names, err := setsIn(sets)
	if err != nil {
		return err
	}
	if len(names) != examples {
		return fmt.Errorf("%d examples, not %d", len(names), examples)
	}
	version, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		return err
	}
	fmt.Printf("building with %s on %s/%s\n", bytes.TrimSpace(version), runtime.GOOS, runtime.GOARCH)
	p := player{bin: filepath.Join(work, "bin", "susynth-sonicpi"), home: filepath.Join(work, "home")}
	if err := p.build(src); err != nil {
		return err
	}

	fmt.Printf("playing %d examples, %d seconds of each\n", len(names), seconds)
	notes, sound := filepath.Join(work, "notes"), filepath.Join(work, "sound")
	measured := make([]measure, len(names))
	if err := each(names, func(i int, name string) error {
		set := filepath.Join(sets, name+".rb")
		if err := p.notes(set, filepath.Join(notes, name+".tsv")); err != nil {
			return err
		}
		wav := filepath.Join(sound, name+".wav")
		if err := p.render(set, wav); err != nil {
			return err
		}
		m, err := measureWAV(wav)
		measured[i] = m
		return err
	}); err != nil {
		return err
	}
	if err := sameAsItsOwn(src, notes, names); err != nil {
		return err
	}

	fmt.Println("the notes again, with other random numbers")
	if err := otherTables(filepath.Join(src, "internal", "rubyvm", "randstream")); err != nil {
		return err
	}
	q := player{bin: filepath.Join(work, "bin-other", "susynth-sonicpi"), home: filepath.Join(work, "home-other")}
	if err := q.build(src); err != nil {
		return err
	}
	other := filepath.Join(work, "notes-other")
	if err := each(names, func(_ int, name string) error {
		return q.notes(filepath.Join(sets, name+".rb"), filepath.Join(other, name+".tsv"))
	}); err != nil {
		return err
	}

	table, err := tableOf(names, sets, notes, other)
	if err != nil {
		return err
	}
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(notes, name+".tsv"))
		if err != nil {
			return err
		}
		if err := write(filepath.Join(into, "notes", name+".tsv"), b); err != nil {
			return err
		}
	}
	if err := write(filepath.Join(into, "sound.tsv"), soundTable(names, measured)); err != nil {
		return err
	}
	if err := write(filepath.Join(into, "levels.tsv"), levelTable(names, measured)); err != nil {
		return err
	}
	return write(filepath.Join(into, "EXAMPLES.md"), table)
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
type player struct{ bin, home string }

func (p player) build(src string) error {
	if err := os.MkdirAll(p.home, 0o755); err != nil {
		return err
	}
	if err := run(append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=-mod=vendor", "GOWORK=off"),
		"go", "build", "-C", src, "-trimpath", "-o", p.bin, "./cmd/susynth-sonicpi"); err != nil {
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
	return os.WriteFile(out, withoutFirst(b), 0o644)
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
