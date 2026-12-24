// Command susynth-sonicpi-fx is the effects helper of susynth's Sonic Pi
// module: the program susynth runs beside itself to make the sound of the
// effects this module brings. susynth starts it; there is nothing to run
// by hand.
package main

import (
	"fmt"
	"os"

	"github.com/CurtisD4q/susynth-sonicpi-module/effects"
	"github.com/CurtisD4q/susynth/kit/fxhelp"
)

func main() {
	if len(os.Args) > 1 {
		fmt.Println("susynth-sonicpi-fx: the effects helper of susynth's Sonic Pi module. It is started by susynth; there is nothing to run by hand.")
		return
	}
	if err := fxhelp.Serve(effects.Source, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "susynth-sonicpi-fx:", err)
		os.Exit(1)
	}
}
