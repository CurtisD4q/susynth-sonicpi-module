package main

import (
	"fmt"
	"strings"
)

// cut is how much shorter a sample is than its page says before that is told, in
// seconds: less is how the two are rounded.
const cut = 0.0035

// pageOf is SAMPLES.md.
func pageOf(rows []sample, out string) (string, error) {
	var b strings.Builder
	gifts, shorter := 0, 0
	for _, s := range rows {
		if strings.HasPrefix(s.words, "Donated") {
			gifts++
		}
		if s.pageSeconds-s.seconds > cut {
			shorter++
		}
	}
	left := strings.Split(strings.TrimSpace(out), "\n")[1:]
	fmt.Fprintf(&b, `# The samples

Sonic Pi comes with %d samples. %d of them are for this module, under Sonic Pi's names, and %d are not. They go with Sonic Pi the
language: the module of effects alone has none, and nor has the repository, which has only this table of them. They are the
files of Sonic Pi's own repository, at its commit [`+"`%s`"+`](%s/tree/%s/%s), to the byte:
`+"`go run ./samples`"+` fetches them, holds each to the SHA-256 in `+"`samples/samples.tsv`"+`, and packs them.

**Their licence is CC0 1.0** (<https://creativecommons.org/publicdomain/zero/1.0/>): whoever made one has given up
their rights to it, as far as the law lets them. Sonic Pi's `+"`LICENSE.md`"+` says so of all its samples: "All the bundled
samples are individually licensed under a CC0 1.0 Universal Public Domain Dedication."

- %d are from Freesound. The words quoted are the licence line on each sound's own page, read on the day given.
- %d were given to Sonic Pi, and have no page of their own. The words quoted are those of Sonic Pi's
  record, its `+"`etc/samples/README.md`"+`.
- %d are shorter than their page says: Sonic Pi has cut them, and the table says from what.
- What a page says that a sound was made with is under "Note".

Only what the pages say was read, and not whether whoever put CC0 on a sound had the right to. Nobody was
asked.

This page is written by `+"`go run ./samples -page`"+` from the tables in `+"`samples/`"+`. Do not change it by hand.

## In the module

| Sample | Maker | Licence, in its page's words | Seen | Seconds | Note |
| --- | --- | --- | --- | --- | --- |
`, len(rows)+len(left), len(rows), len(left), sourceAt[:7], source, sourceAt, folder, len(rows)-gifts, gifts, shorter)
	for _, s := range rows {
		length := fmt.Sprintf("%.3f", s.seconds)
		if s.pageSeconds-s.seconds > cut {
			length += fmt.Sprintf(" of %.3f", s.pageSeconds)
		}
		fmt.Fprintf(&b, "| `%s` | %s | [\"%s\"](%s) | %s | %s | %s |\n", s.name, cell(s.maker), cell(s.words), s.page, s.seen, length, cell(s.note))
	}
	b.WriteString(`
## Not in the module

No other sound plays in the place of one of these. A set that names one is silent there, and is told that the
sound does not exist.

| Sample | Why |
| --- | --- |
`)
	for _, l := range left {
		name, why, ok := strings.Cut(l, "\t")
		if !ok || why == "" {
			return "", fmt.Errorf("out.tsv: %q does not say why", l)
		}
		fmt.Fprintf(&b, "| `%s` | %s |\n", name, cell(why))
	}
	return b.String(), nil
}

// cell is a text that can stand in a table.
func cell(s string) string {
	return strings.NewReplacer("|", `\|`, "<", "&lt;", "_", `\_`, "*", `\*`).Replace(s)
}
