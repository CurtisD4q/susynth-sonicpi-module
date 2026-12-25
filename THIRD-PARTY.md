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
| Sonic Pi, its Overtone designs | the designs and options of 36 effects, and the `vowel` effect's table of formants | Eclipse Public License 2.0 or, as its Secondary License, GPL 2.0 or later with the Classpath Exception |
| Sonic Pi, its other designs | those of `flanger` and `ping_pong` | MIT |
| SuperCollider | the filters, shelves, delay lines and normaliser the effects share, which `effects/dsp.go` and `effects/fxdsp.go` say are SuperCollider's | GPL-3.0, as its `README.md` says. The notice in its `server/plugins/FilterUGens.cpp` says version 2 or later, copyright 2002 James McCartney |

The other two of the 40 are designs of our own: `filter`, which Sonic Pi has not, and
`autotuner`, by the comment in `effects/fxautotune.go`. (Sonic Pi's own autotuner is one of
eight designs it puts under GPL-3.0.)

This is what Sonic Pi's `LICENSE.md` says, and the `README.md` in
`etc/synthdefs/designs/overtone/sonic-pi/`, as read on 25 December 2026 at commit `68a38d0`. An
effect is listed by where its design is in Sonic Pi at that commit. The program as a whole is
under AGPL-3.0 or later, and its parts are under licences of their own. The file most of the
Overtone designs are in, `fx.clj`, has a notice of its own at its head, a short permission of
2013 to 2015. `licenses/sonic-pi.txt` quotes all of it, and `licenses/epl-2.0.txt` is the text of
the Eclipse licence from that folder.

The figures in the vowel effect's table are also in the Csound manual, which is under the GNU
Free Documentation License, but for six of the 125 widths; susynth's `LICENSES.md` says what is
known of that.

## Not confirmed

- The code here was not compared with SuperCollider's or Sonic Pi's. What is said to follow
  them is what the comments here say. SuperCollider's licence was read at its commit
  `0f84e2c`, 25 December 2026.
- Freeverb, whose comb and all-pass `effects/dsp.go` names: no licence was looked up.
- Which of Sonic Pi's versions each effect was ported from is not recorded, nor whether its
  licence page said the same then.
