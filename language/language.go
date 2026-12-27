// Package language is Sonic Pi's language as susynth asks one: what Ruby is
// given to load. build makes a module's reader of it.
package language

import (
	_ "embed"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"

	"github.com/CurtisD4q/susynth-sonicpi-module/language/chance"
)

//go:embed stdlib.rb
var stdlib string

//go:embed runtime.rb
var runtime string

//go:embed answer.rb
var answer string

//go:embed names.txt
var names string

// Program is what Ruby evaluates before its memory is kept, one part after
// another. tables is a folder with other tables of random numbers than the
// module's own (white.s16 and the rest), or "".
func Program(tables string) ([]string, error) {
	// a program's own files are -e/ in what Ruby says of a mistake, so that a
	// set's lines are told from them
	file := func(name, code string) string {
		return fmt.Sprintf("eval(%s.unpack1('m').force_encoding('UTF-8'), TOPLEVEL_BINDING, '-e/%s', 1)",
			quoted(code), name)
	}
	out := []string{file("stdlib.rb", stdlib), file("runtime.rb", runtime), file("answer.rb", answer),
		"__take_names(" + quoted(names) + ".unpack1('m').force_encoding('UTF-8'))"}
	for _, n := range chance.Names {
		b := chance.Table(n)
		if tables != "" {
			var err error
			if b, err = os.ReadFile(filepath.Join(tables, n+".s16")); err != nil {
				return nil, err
			}
			if len(b) != 2*chance.Len {
				return nil, fmt.Errorf("%s.s16 has %d bytes, and a table has %d", n, len(b), 2*chance.Len)
			}
		}
		out = append(out, fmt.Sprintf("$__rstreams[:%s] = %s.unpack1('m').freeze", n, quoted(string(b))))
	}
	return append(out, "$__born = __born; GC.start"), nil
}

// quoted is bytes as Ruby reads them out of a text of plain letters.
func quoted(s string) string { return "'" + base64.StdEncoding.EncodeToString([]byte(s)) + "'" }
