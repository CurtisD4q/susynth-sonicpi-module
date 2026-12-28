// Command samples makes the archive of the samples that Sonic Pi comes with.
//
//	go run ./samples            # writes dist/samples.zip
//	go run ./samples -page      # writes SAMPLES.md, from the table
//
// The sounds are not in this repository. samples.tsv has a row for each that is in
// the archive: whose it is, its licence in the words of its own page, and its
// SHA-256. They are fetched from Sonic Pi's own repository, at one commit, and
// each is held to its row, and read as the player reads it. A sound that has no row is not in the archive, and
// out.tsv says why.
package main

import (
	"archive/zip"
	"crypto/sha256"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

const (
	source   = "https://github.com/sonic-pi-net/sonic-pi"
	sourceAt = "68a38d07b8bd7e261e05649228f365635641b55c" // 24 December 2026
	folder   = "etc/samples"
	page     = "SAMPLES.md"
)

//go:embed samples.tsv
var table string

//go:embed out.tsv
var outTable string

// A sample is a row of samples.tsv.
type sample struct {
	name, maker, licence, words, page, seen, sum string
	bytes                                        int
	seconds                                      float64
	pageSeconds                                  float64 // 0: the page does not say
	note                                         string
}

func main() {
	out := flag.String("o", "dist/samples.zip", "the `file` to write")
	from := flag.String("from", "", "a `folder` with Sonic Pi's samples, in place of fetching them")
	writePage := flag.Bool("page", false, "write "+page+", and no archive")
	flag.Parse()
	if err := run(*out, *from, *writePage); err != nil {
		fmt.Fprintln(os.Stderr, "samples:", err)
		os.Exit(1)
	}
}

func run(out, from string, writePage bool) error {
	rows, err := read(table)
	if err != nil {
		return err
	}
	if writePage {
		text, err := pageOf(rows, outTable)
		if err != nil {
			return err
		}
		return os.WriteFile(page, []byte(text), 0o644)
	}
	if from == "" {
		dir, err := os.MkdirTemp("", "sonic-pi-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		if err := fetch(dir); err != nil {
			return err
		}
		from = filepath.Join(dir, filepath.FromSlash(folder))
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	h := sha256.New()
	err = errors.Join(pack(io.MultiWriter(f, h), from, rows), f.Close(), readable(from, rows))
	if err != nil {
		return errors.Join(err, os.Remove(out))
	}
	fmt.Printf("%s: %d samples, sha256 %x\n", out, len(rows), h.Sum(nil))
	return nil
}

// fetch has git get the folder of samples at the commit, whose name is a checksum
// of all that is in it.
func fetch(dir string) error {
	for _, args := range [][]string{
		{"init", "-q", dir},
		{"-C", dir, "remote", "add", "origin", source},
		{"-C", dir, "sparse-checkout", "set", folder},
		{"-C", dir, "fetch", "-q", "--depth", "1", "--filter=blob:none", "origin", sourceAt},
		{"-C", dir, "checkout", "-q", sourceAt},
	} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, b)
		}
	}
	return nil
}

// pack writes the archive: the file of each row, from the folder dir, held to
// its row. They are not made smaller, as FLAC is that already. The same rows
// give the same archive, to the byte.
func pack(w io.Writer, dir string, rows []sample) error {
	z := zip.NewWriter(w)
	for _, s := range rows {
		b, err := os.ReadFile(filepath.Join(dir, s.name+".flac"))
		if err != nil {
			return err
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(b)); sum != s.sum || len(b) != s.bytes {
			return fmt.Errorf("%s: %d bytes with the sum %s, and its row has %d and %s", s.name, len(b), sum, s.bytes, s.sum)
		}
		f, err := z.CreateHeader(&zip.FileHeader{Name: s.name + ".flac", Method: zip.Store})
		if err != nil {
			return err
		}
		if _, err := f.Write(b); err != nil {
			return err
		}
	}
	return z.Close()
}

// readable has the player's own reader (voices.ReadSample) read each file, and holds its length
// to the row.
func readable(dir string, rows []sample) error {
	for _, s := range rows {
		b, err := os.ReadFile(filepath.Join(dir, s.name+".flac"))
		if err != nil {
			return err
		}
		x, err := voices.ReadSample(b)
		if err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
		if math.Abs(x.Seconds()-s.seconds) > 0.001 {
			return fmt.Errorf("%s is read as %.3f seconds, and its row has %.3f", s.name, x.Seconds(), s.seconds)
		}
	}
	return nil
}

// read takes the table, in which every cell but the last two has to be filled.
func read(text string) ([]sample, error) {
	var out []sample
	for i, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		c := strings.Split(line, "\t")
		if len(c) != 11 {
			return nil, fmt.Errorf("row %d has %d cells, and not 11", i+1, len(c))
		}
		if i == 0 {
			continue
		}
		for j, x := range c[:9] {
			if strings.TrimSpace(x) == "" {
				return nil, fmt.Errorf("%s: cell %d is empty", c[0], j+1)
			}
		}
		s := sample{name: c[0], maker: c[1], licence: c[2], words: c[3], page: c[4], seen: c[5], sum: c[6], note: c[10]}
		var errs [3]error
		s.bytes, errs[0] = strconv.Atoi(c[7])
		s.seconds, errs[1] = strconv.ParseFloat(c[8], 64)
		if c[9] != "" {
			s.pageSeconds, errs[2] = strconv.ParseFloat(c[9], 64)
		}
		if err := errors.Join(errs[:]...); err != nil {
			return nil, fmt.Errorf("%s: %w", s.name, err)
		}
		out = append(out, s)
	}
	return out, nil
}
