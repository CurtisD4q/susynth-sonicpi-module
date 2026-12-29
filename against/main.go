// Command against holds this module to Sonic Pi itself: its own compiled designs, played
// by SuperCollider's scsynth. What comes of it is kept in the packages' testdata, and their
// tests hold the module to that without scsynth.
//
//	go run ./against synths     # how loud each synth is, in long and short notes: voices/testdata/sonicpi.tsv
//	go run ./against slides     # each option that a synth can have changed as it sounds: voices/testdata/sonicpi-slides.tsv
//	                            # and that an effect can: effects/testdata/sonicpi-slides.tsv
//	go run ./against options    # whether each option that Sonic Pi lets control change is heard to: voices/testdata/sonicpi-control.tsv
//	go run ./against effects    # seventeen of the effects: effects/testdata/sonicpi.tsv
//	go run ./against samples    # the sample player: voices/testdata/sonicpi-samples.tsv
//	go run ./against round      # what each effect has round it, and effects in each other
//	go run ./against examples   # the 34 examples that come with Sonic Pi, whole: older/EXAMPLES-HERE.md, which says how
//	go run ./against mixer      # what the mixers do to a part, but for the limiter
//
// With -write, before what is asked for, the file is written anew.
//
// SuperCollider 3.13.0 starts its slow waves (LFSaw, LFPulse, LFTri) one step on, which was mended
// since, and is in Sonic Pi's own engine too. For effects and samples, its LFUGens plug-in was built again
// from SuperCollider's source at 0f84e2c: with the older one, wobble is a control block out of place.
// And in its DelayUGens one line of Pitch_next_a is as it is there: in = IN(kPitchIn), and not ZIN(kPitchIn).
//
// scsynth is not in this repository (Debian and Ubuntu have it as supercollider-server), nor
// are the designs, which are fetched from Sonic Pi's own repository, at one commit.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	source   = "https://github.com/sonic-pi-net/sonic-pi"
	sourceAt = "68a38d07b8bd7e261e05649228f365635641b55c" // 24 December 2026
	folder   = "etc/synthdefs/compiled"
)

var commands = map[string]func(server, bool) error{
	"synths":   synths,
	"effects":  throughEffects,
	"samples":  samplePlayers,
	"mixer":    mixers,
	"slides":   slides,
	"options":  changes,
	"examples": examples,
	"round":    roundEffects,
}

func main() {
	s := server{}
	flag.StringVar(&s.scsynth, "scsynth", "scsynth", "the `program`")
	flag.StringVar(&s.plugins, "plugins", "", "the `folder` of its plug-ins, where it does not find them itself")
	flag.StringVar(&s.compiled, "compiled", "", "the `folder` with Sonic Pi's compiled designs, in place of fetching them")
	flag.StringVar(&s.wav, "wav", "", "a `folder` to keep the sounds in: Sonic Pi's and this module's")
	flag.StringVar(&s.samples, "samples", "", "with samples: a `folder` with Sonic Pi's samples, to play each of them too")
	flag.StringVar(&s.only, "only", "", "with slides or effects: only the settings that `begin` so")
	flag.StringVar(&s.sonicpi, "sonicpi", "", "with examples: a `folder` with Sonic Pi, its app and its etc")
	flag.StringVar(&s.reader, "reader", "", "with examples: a `file` that go run ./language/build made")
	flag.StringVar(&s.archive, "archive", "", "with examples: a samples.zip, a `file` that go run ./samples made")
	record := flag.Bool("write", false, "write the file in testdata anew")
	flag.Parse()
	if flag.NArg() > 1 {
		fmt.Fprintf(os.Stderr, "against: %s comes after %s: what is asked for goes last, and the flags before it\n", flag.Arg(1), flag.Arg(0))
		os.Exit(2)
	}
	if err := run(s, flag.Arg(0), *record); err != nil {
		fmt.Fprintln(os.Stderr, "against:", err)
		os.Exit(1)
	}
}

func run(s server, name string, record bool) error {
	command, ok := commands[name]
	if !ok {
		return fmt.Errorf("what to hold against Sonic Pi: synths, slides, options, effects, round, samples, mixer or examples")
	}
	dir, err := os.MkdirTemp("", "against-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	s.work = dir
	if s.compiled == "" {
		if s.compiled, err = fetch(filepath.Join(dir, "sonic-pi")); err != nil {
			return err
		}
	}
	return command(s, record)
}

// fetch has git get the compiled designs at the commit, whose name is a checksum of all that
// is in it.
func fetch(dir string) (string, error) {
	for _, args := range [][]string{
		{"init", "-q", dir},
		{"-C", dir, "remote", "add", "origin", source},
		{"-C", dir, "sparse-checkout", "set", folder},
		{"-C", dir, "fetch", "-q", "--depth", "1", "--filter=blob:none", "origin", sourceAt},
		{"-C", dir, "checkout", "-q", sourceAt},
	} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			return "", fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, b)
		}
	}
	return filepath.Join(dir, filepath.FromSlash(folder)), nil
}
