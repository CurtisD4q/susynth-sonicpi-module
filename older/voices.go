package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// "older voices" holds this module's synths (voices/) against the older
// program they came from, in two ways:
//
//   - the older program's own code plays the notes of voices/voicetest, and
//     voices/testdata/sound.txt has the sums of what comes of it;
//   - the older program is built again to play its notes on this module's synths,
//     and must give the 34 examples the sound that is kept in sound.tsv.
//
// How loud each synth is has changed for all of them (its level here is Sonic Pi's own,
// and there it was the older program's). So that the rest can still be held to the bit,
// the level is taken out of the older program's code for the first, and given back
// to this module's for the second (levelOut and levelIn).
//
// What this module does not have (effects and the synths that are left out) is the
// older program's own in both, and so are the samples: the player here is another.

const (
	here  = "github.com/CurtisD4q/susynth-sonicpi-module/voices"
	there = "github.com/susynth/susynth-sonicpi/internal/voices"
	flac  = "github.com/CurtisD4q/susynth-sonicpi-module/samples/flac"
	ugens = "github.com/CurtisD4q/susynth-sonicpi-module/ugens"
	sums  = "voices/testdata/sound.txt"
)

// apart are the examples that are not to sound as they did, and why, besides how loud their
// synths are.
var apart = map[string]string{
	"algomancer/blockgame":      "it gives beep a cutoff:, which Sonic Pi's does not have",
	"algomancer/cloud_beat":     "it plays pnoise",
	"algomancer/sonic_dreams":   "it plays fm, mod_pulse and mod_saw",
	"illusionist/fm_noise":      "it plays fm",
	"incubation/crushed":        "it plays mod_fm",
	"incubation/mod_303_phade":  "it plays tb303",
	"incubation/orchard_improv": "it plays tri",
	"incubation/syncer":         "it plays mod_saw",
	"magician/acid":             "it plays fm",
	"magician/compus_beats":     "it plays mod_pulse",
	"magician/echo_drama":       "it plays tb303",
	"magician/tron_bike":        "it plays dsaw",
	"sorcerer/bach":             "it gives beep a cutoff:, which Sonic Pi's does not have",
	"sorcerer/driving_pulse":    "it plays mod_pulse",
	"sorcerer/lorezzed":         "it plays fm and square",
	"sorcerer/monday_blues":     "it plays mod_saw",
	"sorcerer/rerezzed":         "it plays dsaw",
	"sorcerer/square_skit":      "it plays square",
	"wizard/blimp_zones":        "it plays fm",
	"wizard/blip_rhythm":        "it plays tri",
	"wizard/shufflit":           "it plays tb303",
	"wizard/tilburg_2":          "it plays dsaw",
	"wizard/time_machine":       "it plays pulse",
}

func voicesCheck(work string, record bool) error {
	s, err := prepare(work)
	if err != nil {
		return err
	}
	at := filepath.Join(s.src, "internal", "voices")
	if err := errors.Join(bring("voices", at), bring("samples/flac", filepath.Join(at, "flac")), bring("ugens", filepath.Join(at, "ugens"))); err != nil {
		return err
	}
	synth := filepath.Join(s.src, "internal", "synth")
	if err := bring("older/into", synth); err != nil {
		return err
	}

	fmt.Println("the notes of voices/voicetest, on the older program's own code")
	back, err := levelOut(filepath.Join(synth, "voices.go"))
	if err != nil {
		return err
	}
	own := filepath.Join(work, "sound.txt")
	if err := run(append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=-mod=vendor", "GOWORK=off", "VOICES="+own),
		"go", "test", "-C", s.src, "-count=1", "-tags", "older", "-run", "^TestRecord$", "./internal/synth"); err != nil {
		return err
	}
	b, err := os.ReadFile(own)
	if err != nil {
		return err
	}
	if record {
		if err := write(sums, b); err != nil {
			return err
		}
	}
	want, err := os.ReadFile(sums)
	if err != nil {
		return err
	}
	if !bytes.Equal(b, want) {
		return fmt.Errorf("%s is not what the older program gives", sums)
	}
	fmt.Printf("%s has the sums of what it plays for %d synths\n", sums, bytes.Count(b, []byte("\n"))-len(voicetest.Changed))
	for _, name := range slices.Sorted(maps.Keys(voicetest.Changed)) {
		fmt.Printf("changed since: %s (%s)\n", name, voicetest.Changed[name])
	}

	fmt.Println("building it to play its notes on this module's synths")
	if err := errors.Join(back(), levelIn(filepath.Join(s.src, "internal", "voices", "voice.go"), filepath.Join(synth, "moved.go"))); err != nil {
		return err
	}
	if err := handOver(filepath.Join(synth, "voices.go"), filepath.Join(synth, "control.go")); err != nil {
		return err
	}
	p := player{bin: filepath.Join(work, "bin-voices", "susynth-sonicpi"), home: filepath.Join(work, "home-voices"), tags: "older"}
	if err := p.build(s.src); err != nil {
		return err
	}
	was, err := readSums(filepath.Join(kept, "sound.tsv"))
	if err != nil {
		return err
	}
	fmt.Printf("playing %d examples, %d seconds of each\n", len(s.names), seconds)
	same := make([]bool, len(s.names))
	if err := each(s.names, func(i int, name string) error {
		wav := filepath.Join(work, "sound", name+".wav")
		if err := p.render(filepath.Join(s.sets, name+".rb"), wav); err != nil {
			return err
		}
		sum, _, err := measureWAV(wav)
		same[i] = sum == was[name]
		return errors.Join(err, os.Remove(wav))
	}); err != nil {
		return err
	}
	var wrong []string
	for i, name := range s.names {
		why, other := apart[name]
		switch {
		case !same[i] && !other:
			wrong = append(wrong, name)
			fmt.Println("DIFFERS", name)
		case !same[i]:
			fmt.Printf("not as it was, as it should be: %s (%s)\n", name, why)
		case other:
			wrong = append(wrong, name)
			fmt.Printf("AS IT WAS %s, and should not be (%s)\n", name, why)
		}
	}
	if len(wrong) > 0 {
		return fmt.Errorf("%d examples are not as they should be", len(wrong))
	}
	fmt.Printf("%d of %d have the sound that is kept, to the byte\n", len(s.names)-len(apart), len(s.names))
	return nil
}

// levelOut takes the level that the older program gives a synth out of its code. back puts
// the file as it was.
func levelOut(file string) (back func() error, err error) {
	was, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	const level, trim = " * env * ToneGain * v.lvl\n", " * env * ToneGain * v.trim * v.lvl\n"
	if bytes.Count(was, []byte(level)) != 3 || bytes.Count(was, []byte(trim)) != 1 {
		return nil, fmt.Errorf("%s does not have its level where it had", file)
	}
	now := bytes.ReplaceAll(was, []byte(level), []byte(" * env\n"))
	now = bytes.ReplaceAll(now, []byte(trim), []byte(" * env * v.trim\n"))
	return func() error { return os.WriteFile(file, was, 0o644) }, os.WriteFile(file, now, 0o644)
}

// levelIn gives the synths of this module, in the older program, the level they had there.
func levelIn(voice, moved string) error {
	for _, e := range []struct {
		file, was, now string
		times          int
	}{
		{voice, " * env\n", " * env * 0.9 * v.Older\n", 3},
		{voice, "type Voice struct {\n", "type Voice struct {\n\tOlder float32\n", 1},
		{moved, "\treturn m\n}\n\nfunc movedControl", "\tm.Older = v.lvl\n\treturn m\n}\n\nfunc movedControl", 1},
	} {
		b, err := os.ReadFile(e.file)
		if err != nil {
			return err
		}
		if n := bytes.Count(b, []byte(e.was)); n != e.times {
			return fmt.Errorf("%s has %q %d times, and not %d", e.file, e.was, n, e.times)
		}
		if err := os.WriteFile(e.file, bytes.ReplaceAll(b, []byte(e.was), []byte(e.now)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// bring copies the Go files under from into to, with the name that this
// module's synths have there.
func bring(from, to string) error {
	return filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		if !strings.HasPrefix(path, "older") && strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		for was, now := range map[string]string{here: there, flac: there + "/flac", ugens: there + "/ugens"} {
			b = bytes.ReplaceAll(b, []byte(was), []byte(now))
		}
		return write(filepath.Join(to, rel), b)
	})
}

// handOver has the older program's voice hand a note that this module's synths
// play over to them, and all that is asked of it after.
func handOver(files ...string) error {
	for _, e := range []struct{ after, add string }{
		{"type Voice struct {\n", "\tmoved *voices.Voice\n"},
		{"\tv.freq = 440 * math.Pow(2, (note-69)/12) * v.speed\n", "\tif v.moved = moved(v, note, p, seed); v.moved != nil {\n\t\treturn v, nil\n\t}\n"},
		{"func (v *Voice) SetDelay(frames int) { ", "if v.moved != nil { v.moved.SetDelay(frames); return }; "},
		{"func (v *Voice) Kill() {\n", "\tif v.moved != nil {\n\t\tv.moved.Kill()\n\t\treturn\n\t}\n"},
		{"func (v *Voice) Next() (float32, float32) {\n", "\tif v.moved != nil {\n\t\tl, r := v.moved.Next()\n\t\tv.done = v.moved.Done()\n\t\treturn l, r\n\t}\n"},
		{"func (v *Voice) Control(c Control, wait int) {\n", "\tif v.moved != nil {\n\t\tv.moved.Control(movedControl(c), wait)\n\t\treturn\n\t}\n"},
		{"func (v *Voice) SetSlides(note, amp, pan, cutoff, rate float64) {\n", "\tif v.moved != nil {\n\t\tv.moved.SetSlides(note, amp, pan, cutoff)\n\t\treturn\n\t}\n"},
		{"package synth\n\nimport (\n", "\t\"github.com/susynth/susynth-sonicpi/internal/voices\"\n"},
	} {
		found := 0
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			before, after, ok := bytes.Cut(b, []byte(e.after))
			if !ok {
				continue
			}
			found++
			if err := os.WriteFile(f, slices.Concat(before, []byte(e.after), []byte(e.add), after), 0o644); err != nil {
				return err
			}
		}
		if found != 1 {
			return fmt.Errorf("the older program has %q in %d of the files it was looked for in, not one", e.after, found)
		}
	}
	return nil
}
