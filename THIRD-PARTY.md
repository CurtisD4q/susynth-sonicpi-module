# What the Sonic Pi module is made from

A list of what is there, not legal advice. The licence files themselves are in
`LICENSE-TEXTS.txt`, and the module's own licence, GPL-3.0, is in `LICENSE`.

**In the helper program** (`susynth-sonicpi-fx`), and nothing else is compiled into it:

| What | Licence | Where it comes from |
| --- | --- | --- |
| the effects and the few lines round them (`effects/`, `cmd/`) | GPL-3.0 | this repository, copyright Curtis D4Q |
| susynth's `kit/` (`beside`, `fpu`, `fx`, `fxhelp`) | Apache-2.0 | `github.com/CurtisD4q/susynth`, at the version `go.mod` names |
| Go's standard library and runtime | BSD-3-Clause, with a `PATENTS` file | go.dev |

**What the effects follow.** They were ported to Go; no file of either project below is in
this repository.

| Project | What was taken | Licence |
| --- | --- | --- |
| Sonic Pi | the effects' designs and their options, and the vowel effect's table of formants | MIT for its synth designs, but for eight files. One of the eight is its autotuner; the comment in `effects/fxautotune.go` says that effect is a design of our own |
| SuperCollider | the filters, shelves, delay lines and normaliser the effects share, which `effects/dsp.go` and `effects/fxdsp.go` say are SuperCollider's | GPL-3.0, as its `README.md` says. The notice in its `server/plugins/FilterUGens.cpp` says version 2 or later, copyright 2002 James McCartney |

Sonic Pi's `LICENSE.md`, as read on 25 December 2026 at commit `68a38d0`, puts the program as
a whole under AGPL-3.0 or later, and lists parts under other licences: its synth designs
under MIT, and most of the desktop app's code too. `licenses/sonic-pi.txt` quotes what it says of
the synth designs.

The figures in the vowel effect's table are also in the Csound manual, which is under the GNU
Free Documentation License; susynth's `LICENSES.md` says what is known of that.

## Not confirmed

- The code here was not compared with SuperCollider's or Sonic Pi's. What is said to follow
  them is what the comments here say. SuperCollider's licence was read at its commit
  `0f84e2c`, 25 December 2026.
- Freeverb, whose comb and all-pass `effects/dsp.go` names: no licence was looked up.
- Which of Sonic Pi's versions each effect was ported from is not recorded.
