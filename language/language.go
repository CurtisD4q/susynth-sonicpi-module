// Package language is Sonic Pi's language as susynth asks one: what Ruby is
// given to load. build makes a module's reader of it.
package language

import (
	_ "embed"
	"encoding/base64"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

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

// LeftOut are the converters between encodings of text that Ruby comes with and
// this module leaves out, by the file of Ruby's enc/trans they are made from,
// each with one converter that is made from it.
//
// Some are made from tables that state no licence, or say only where terms might
// be read: THIRD-PARTY.md names them. The rest are left out with them, for they are
// of the same kind and no set needs one: a set is UTF-8, and has no files to read.
var LeftOut = map[string]string{
	"big5":                "Big5>UTF-8",
	"cesu_8":              "CESU-8>UTF-8",
	"chinese":             "GB2312>UTF-8",
	"ebcdic":              "IBM037>ISO-8859-1",
	"emoji":               "UTF8-DoCoMo>UTF-8",
	"emoji_iso2022_kddi":  "ISO-2022-JP-KDDI>stateless-ISO-2022-JP-KDDI",
	"emoji_sjis_docomo":   "SJIS-DOCOMO>UTF8-DOCOMO",
	"emoji_sjis_kddi":     "SJIS-KDDI>UTF8-KDDI",
	"emoji_sjis_softbank": "SJIS-SoftBank>UTF8-SoftBank",
	"gb18030":             "GB18030>UTF-8",
	"gbk":                 "GBK>UTF-8",
	"iso2022":             "ISO-2022-JP>stateless-ISO-2022-JP",
	"japanese":            "EUC-JP>Shift_JIS",
	"japanese_euc":        "EUC-JP>UTF-8",
	"japanese_sjis":       "Shift_JIS>UTF-8",
	"korean":              "EUC-KR>UTF-8",
	"utf8_mac":            "UTF8-MAC>UTF-8",
}

// Kept are the others, each by one of its converters: ASCII and the encodings of
// one byte a letter, UTF-16 and UTF-32, the ends of lines, and what XML writes
// otherwise.
var Kept = []string{"US-ASCII>UTF-8", "UTF-16BE>UTF-8", ">universal_newline", ">xml_text_escape"}

// Gems are the libraries that npm's Ruby has beside Ruby's own, in its folder
// /bundle, and that this module leaves out: tests' and a browser's, which no set
// asks for. A set's own require 'logger' is answered by stdlib.rb, as before.
var Gems = []string{"js-2.10.1", "logger-1.7.0", "power_assert-2.0.3", "test-unit-3.6.2"}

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
	// what is loaded is not loaded again: Ruby finds no such converter, and says so
	gone := slices.Sorted(maps.Keys(LeftOut))
	return append(out, "$LOADED_FEATURES.concat(%w["+strings.Join(gone, " ")+"].map { |n| \"enc/trans/#{n}.so\" })", "$__born = __born; GC.start"), nil
}

// quoted is bytes as Ruby reads them out of a text of plain letters.
func quoted(s string) string { return "'" + base64.StdEncoding.EncodeToString([]byte(s)) + "'" }
