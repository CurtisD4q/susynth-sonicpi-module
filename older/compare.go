package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// compare holds the checksums of what was made again against those that are
// kept, and says of each example what is not the same: nothing, when all is.
func compare(kept, again string) (differ []string, err error) {
	var was, is [3]map[string]string
	for i, f := range []string{"notes.tsv", "sound.tsv", "levels.tsv"} {
		var errA, errB error
		was[i], errA = readSums(filepath.Join(kept, f))
		is[i], errB = readSums(filepath.Join(again, f))
		if err := errors.Join(errA, errB); err != nil {
			return nil, err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(was[0])) {
		other := func(i int) bool { return was[i][name] != is[i][name] }
		if other(0) {
			differ = append(differ, name+": the notes")
		}
		switch sound, levels := other(1), other(2); {
		case sound && levels:
			differ = append(differ, name+": the sound, and the level of a second or more of it")
		case sound:
			differ = append(differ, name+": the sound, but every second is as loud as it was, to a hundredth of a dB")
		case levels:
			differ = append(differ, name+": the levels, and not the sound they are measured from")
		}
	}
	a, errA := os.ReadFile(filepath.Join(kept, "EXAMPLES.md"))
	b, errB := os.ReadFile(filepath.Join(again, "EXAMPLES.md"))
	if !bytes.Equal(a, b) {
		differ = append(differ, "EXAMPLES.md: what an example asks for")
	}
	return differ, errors.Join(errA, errB)
}

func report(differ []string, err error) error {
	if err != nil {
		return err
	}
	for _, d := range differ {
		fmt.Println("DIFFERS", d)
	}
	if len(differ) > 0 {
		return fmt.Errorf(`%d things are not as they were
Only checksums are kept. To see the notes, and to hear the sound:
    go run ./older notes -work DIR    writes the lists of notes to DIR/notes (a minute)
    go run ./older check -work DIR    the same, with the levels and the sound (1.1 GB) in DIR too
DIR is a new or empty folder outside the repository`, len(differ))
	}
	fmt.Printf("all %d examples: the same notes and the same sound, to the byte\n", examples)
	return nil
}
