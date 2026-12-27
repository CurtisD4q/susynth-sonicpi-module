package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// compare holds what was made again against what is kept, and says of each
// example what is not the same: nothing, when all is.
func compare(kept, again string) (differ []string, err error) {
	a, err := readTable(filepath.Join(kept, "sound.tsv"))
	if err != nil {
		return nil, err
	}
	b, err := readTable(filepath.Join(again, "sound.tsv"))
	if err != nil {
		return nil, err
	}
	la, err := levelsOf(kept)
	if err != nil {
		return nil, err
	}
	lb, err := levelsOf(again)
	if err != nil {
		return nil, err
	}
	if len(a) != examples || len(b) != examples {
		return nil, fmt.Errorf("sound.tsv has %d and %d examples, not %d", len(a), len(b), examples)
	}
	for i, row := range a {
		name := row[0]
		if b[i][0] != name {
			return nil, fmt.Errorf("sound.tsv: %s is where %s was", b[i][0], name)
		}
		na, err := os.ReadFile(filepath.Join(kept, "notes", name+".tsv"))
		if err != nil {
			return nil, err
		}
		nb, err := os.ReadFile(filepath.Join(again, "notes", name+".tsv"))
		if err != nil {
			return nil, err
		}
		if n, was, is := firstOther(na, nb); n > 0 {
			differ = append(differ, fmt.Sprintf("%s: the notes, from line %d:\n    was %s\n    is  %s", name, n, was, is))
		}
		if strings.Join(row, "\t") != strings.Join(b[i], "\t") {
			differ = append(differ, name+": the sound, "+howFar(la[name], lb[name]))
		} else if howFar(la[name], lb[name]) != "" {
			differ = append(differ, name+": the levels, and not the checksum: one of the two files was changed by hand")
		}
	}
	ea, erra := os.ReadFile(filepath.Join(kept, "EXAMPLES.md"))
	eb, errb := os.ReadFile(filepath.Join(again, "EXAMPLES.md"))
	if !bytes.Equal(ea, eb) {
		differ = append(differ, "EXAMPLES.md")
	}
	return differ, errors.Join(erra, errb)
}

func report(differ []string, err error) error {
	if err != nil {
		return err
	}
	for _, d := range differ {
		fmt.Println("DIFFERS", d)
	}
	if len(differ) > 0 {
		return fmt.Errorf("%d things are not as they are kept", len(differ))
	}
	fmt.Printf("all %d examples: the same notes and the same sound, to the byte\n", examples)
	return nil
}

// firstOther is the first line that differs, counted from 1, and what it is in
// each: 0 when none does.
func firstOther(a, b []byte) (n int, was, is string) {
	if bytes.Equal(a, b) {
		return 0, "", ""
	}
	la, lb := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
	for n = 0; n < len(la) && n < len(lb) && la[n] == lb[n]; n++ {
	}
	line := func(l []string) string {
		if n < len(l) {
			return strings.ReplaceAll(l[n], "\t", " ")
		}
		return "(nothing more)"
	}
	return n + 1, line(la), line(lb)
}

// howFar says in how many seconds two sounds differ, and by how much at most.
func howFar(a, b []string) string {
	if len(a) != len(b) {
		return fmt.Sprintf("%d seconds of it, not %d", len(b), len(a))
	}
	n, from, most := 0, 0, 0.0
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		if n == 0 {
			from = i
		}
		n++
		var al, ar, bl, br float64
		var crc string
		if _, err := fmt.Sscan(a[i], &al, &ar, &crc); err != nil {
			return "with a line that cannot be read: " + a[i]
		}
		if _, err := fmt.Sscan(b[i], &bl, &br, &crc); err != nil {
			return "with a line that cannot be read: " + b[i]
		}
		most = max(most, math.Abs(al-bl), math.Abs(ar-br))
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("in %d of %d seconds, from second %d on; the level of a second by %.2f dB at most", n, len(a), from, most)
}

// levelsOf is levels.tsv: each example's seconds.
func levelsOf(dir string) (map[string][]string, error) {
	rows, err := readTable(filepath.Join(dir, "levels.tsv"))
	of := map[string][]string{}
	for _, r := range rows {
		of[r[0]] = append(of[r[0]], strings.Join(r[2:], " "))
	}
	return of, err
}

// readTable is a table's rows without its first, which names the columns.
func readTable(file string) ([][]string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var rows [][]string
	wide := 0
	for i, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		r := strings.Split(l, "\t")
		if i == 0 {
			wide = len(r)
			continue
		}
		if len(r) != wide {
			return nil, fmt.Errorf("%s, line %d: %d columns, not %d", file, i+1, len(r), wide)
		}
		rows = append(rows, r)
	}
	return rows, nil
}
