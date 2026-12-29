package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A test of this module's that TESTS.md names for one of the older program's is there, and so is the line of
// each that is asked again.
func TestTheTestsThatAreNamedAreThere(t *testing.T) {
	there := map[string]bool{}
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		for _, m := range testName.FindAllSubmatch(b, -1) {
			there[string(m[1])] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(testsPage)
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile("`(Test\\w+)`")
	for _, o := range oldTests {
		if !strings.Contains(string(page), "| `"+o.where+"` |") {
			t.Errorf("%s has no line on the page", o.where)
		}
		if (o.ask != nil) != (o.word == again) {
			t.Errorf("%s is %s, and is asked or not", o.where, o.word)
		}
		_, own, _ := strings.Cut(o.where, ":")
		for _, m := range named.FindAllStringSubmatch(o.what, -1) {
			ofTheirs := false // one of the older program's, on the same page
			for _, x := range oldTests {
				ofTheirs = ofTheirs || strings.HasSuffix(x.where, ":"+m[1])
			}
			if !there[m[1]] && !ofTheirs || m[1] == own {
				t.Errorf("%s names %s, and there is none", o.where, m[1])
			}
		}
	}
}
