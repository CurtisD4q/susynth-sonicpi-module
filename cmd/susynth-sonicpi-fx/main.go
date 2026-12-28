// Command susynth-sonicpi-fx is the helper of susynth's Sonic Pi module: the
// program susynth runs beside itself to make the sound of the effects this
// module brings. Started with the word "language" it is Sonic Pi's language
// instead: it runs the reader.wasm that lies beside it, shut in
// (language/shut). Started with the word "voices" it sounds the language's notes,
// with the synths of voices/ and the samples of the samples.zip that lies beside
// it. susynth starts each; there is nothing to run by hand.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
	"github.com/CurtisD4q/susynth-sonicpi-module/language/shut"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
	"github.com/CurtisD4q/susynth/kit/fxhelp"
	"github.com/CurtisD4q/susynth/kit/langhelp"
	"github.com/CurtisD4q/susynth/kit/voicehelp"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == langhelp.Arg {
		if err := langhelp.Serve(shut.Beside(), os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "susynth-sonicpi-fx:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == voicehelp.Arg {
		if err := sound(); err != nil {
			fmt.Fprintln(os.Stderr, "susynth-sonicpi-fx:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 {
		fmt.Println("susynth-sonicpi-fx: the helper of susynth's Sonic Pi module. It is started by susynth; there is nothing to run by hand.")
		return
	}
	// what the effects let go is given back to the system before the whole
	// program holds much more than the effects may
	debug.SetMemoryLimit(effects.MostMemory + effects.MostMemory/4)
	if err := fxhelp.Serve(effects.Source, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "susynth-sonicpi-fx:", err)
		os.Exit(1)
	}
}

// sound sounds the notes of the language, until susynth is done.
func sound() error {
	debug.SetMemoryLimit(effects.MostMemory + effects.MostMemory/2) // the effects of its sets, and the samples
	self, err := os.Executable()
	if err != nil {
		return err
	}
	samples, err := play.OpenSamples(filepath.Join(filepath.Dir(self), play.ArchiveName))
	if err != nil {
		return err
	}
	defer samples.Close()
	return voicehelp.Serve(play.New(samples), os.Stdin, os.Stdout)
}
