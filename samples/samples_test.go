package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func rowsOf(t *testing.T) []sample {
	t.Helper()
	rows, err := read(table)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// Each sample has its maker, a clear licence in its page's own words, that page,
// and its sum.
func TestEverySampleHasItsEntry(t *testing.T) {
	sum := regexp.MustCompile(`^[0-9a-f]{64}$`)
	day := regexp.MustCompile(`^2026-\d\d-\d\d$`)
	seen := map[string]string{}
	for _, s := range rowsOf(t) {
		given := strings.HasPrefix(s.words, "Donated by "+s.maker+" ") && strings.HasSuffix(s.words, "under a CC0 license") &&
			strings.HasPrefix(s.page, source+"/blob/"+sourceAt+"/"+folder+"/")
		freesound := s.words == "Creative Commons 0" && regexp.MustCompile(`^https://freesound\.org/people/[^/]+/sounds/\d+/$`).MatchString(s.page)
		if s.licence != "CC0-1.0" || !given && !freesound {
			t.Errorf("%s: no clear licence: %q, %q, %s", s.name, s.licence, s.words, s.page)
		}
		if !sum.MatchString(s.sum) || !day.MatchString(s.seen) || s.bytes <= 0 || s.seconds <= 0 {
			t.Errorf("%s: %+v", s.name, s)
		}
		for _, k := range []string{s.name, s.sum, s.page} {
			if o := seen[k]; o != "" && !given {
				t.Errorf("%s has the name, the sum or the page of %s", s.name, o)
			}
			seen[k] = s.name
		}
	}
}

// Each of Sonic Pi's samples, as the language knows them, is in one of the two
// tables and not in both.
func TestEverySampleIsInOrOut(t *testing.T) {
	var tables []string
	for _, s := range rowsOf(t) {
		tables = append(tables, s.name)
	}
	if !slices.IsSorted(tables) {
		t.Error("samples.tsv is not in the order of the names")
	}
	for _, l := range strings.Split(strings.TrimSpace(outTable), "\n")[1:] {
		name, _, _ := strings.Cut(l, "\t")
		tables = append(tables, name)
	}
	slices.Sort(tables)
	b, err := os.ReadFile("../language/names.txt")
	if err != nil {
		t.Fatal(err)
	}
	var known []string
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	for _, s := range strings.Split(lines[len(lines)-1], ",") {
		name, _, _ := strings.Cut(s, "=")
		known = append(known, name)
	}
	slices.Sort(known)
	if !slices.Equal(tables, known) {
		t.Errorf("the tables have %v\nand Sonic Pi has %v", tables, known)
	}
}

func TestThePageIsWrittenFromTheTables(t *testing.T) {
	want, err := pageOf(rowsOf(t), outTable)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../" + page)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != want {
		t.Errorf("%s is not what the tables give: go run ./samples -page", page)
	}
}

// The archive has the samples of the rows and no others, and a file that is
// missing, or is not the one of its row, is an error.
func TestTheArchiveIsHeldToTheTable(t *testing.T) {
	dir := t.TempDir()
	var rows []sample
	for _, name := range []string{"a", "b"} {
		b := []byte("the sound of " + name)
		rows = append(rows, sample{name: name, sum: fmt.Sprintf("%x", sha256.Sum256(b)), bytes: len(b)})
		if err := os.WriteFile(filepath.Join(dir, name+".flac"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "no_row.flac"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var one, two bytes.Buffer
	if err := pack(&one, dir, rows); err != nil {
		t.Fatal(err)
	}
	if err := pack(&two, dir, rows); err != nil || !bytes.Equal(one.Bytes(), two.Bytes()) {
		t.Errorf("made again it is not the same (%v)", err)
	}
	z, err := zip.NewReader(bytes.NewReader(one.Bytes()), int64(one.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range z.File {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"a.flac", "b.flac"}) {
		t.Errorf("it has %v", names)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.flac"), []byte("the sound of c"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := pack(&two, dir, rows); err == nil {
		t.Error("another file in the place of b is taken")
	}
	if err := os.Remove(filepath.Join(dir, "b.flac")); err != nil {
		t.Fatal(err)
	}
	if err := pack(&two, dir, rows); err == nil {
		t.Error("b is missing, and that is no error")
	}
}
