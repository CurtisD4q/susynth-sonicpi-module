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
| Sonic Pi | the designs and options of 38 effects, and the `vowel` effect's table of formants | by each design's file: see "Each effect" below |
| SuperCollider | the filters, shelves, delay lines and normaliser the effects share, which `effects/dsp.go` and `effects/fxdsp.go` say are SuperCollider's | GPL-3.0, as its `README.md` says. The notice in its `server/plugins/FilterUGens.cpp` says version 2 or later, copyright 2002 James McCartney |

**What Sonic Pi's `LICENSE.md` says of its synth designs**, read whole on 25 December 2026 at
commit `68a38d0`:

- its synth designs are under MIT,
- but for eight files under GPL 3.0. The only one that is an effect is `autotuner.sc`;
- and the Overtone designs are under the Eclipse Public License 2.0 (EPL) or, as its Secondary
  License, GPL 2.0 or later with the Classpath Exception. The `README.md` in their folder says the
  same, and the file nearly all the effects are in, `fx.clj`, has a short permission of its own
  at its head.

`licenses/sonic-pi.txt` quotes these, and `licenses/epl-2.0.txt` is the text of the Eclipse licence
from that folder. Sonic Pi as a whole is under AGPL-3.0 or later, and its parts are under
licences of their own.

**The page has not always said so.** On 21 July 2026 (`776ee4c1`) it put all the synth designs
under MIT but for four files, and did not mention the Overtone ones; the line on them came on
4 August 2026 (`bbac35d4`). The `README.md` in their folder named the Eclipse licence before that,
in January 2024 at the latest (`78e91fe6`), beside an unfilled "Copyright © 2019 FIXME".

The figures in the vowel effect's table are also in the Csound manual, which is under the GNU
Free Documentation License, but for six of the 125 widths; susynth's `LICENSES.md` says what is
known of that.

## Each effect

The design an effect was ported from, by the file it is in at Sonic Pi's commit `68a38d0`, under
`etc/synthdefs/designs/`, and what `LICENSE.md` says of that file. "Not traced" is where that
could not be settled.

| Effect | Here, in `effects/` | Sonic Pi's design | Licence its page gives |
| --- | --- | --- | --- |
| `autotuner` | `fxautotune.go` | a design of our own, by the comment in its file. Sonic Pi has one too, `supercollider/autotuner.sc` | ours: this module's. (Sonic Pi's: GPL 3.0) |
| `band_eq` | `fxdsp5.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `bitcrusher` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `bpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `compressor` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `distortion` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `echo` | `fxdsp.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `eq` | `fxdsp5.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `filter` | `fxfilter.go` | none: Sonic Pi has no effect of this name | ours: this module's |
| `flanger` | `fxdsp4.go` | **not traced.** `supercollider/flanger.scd` today; until 3 December 2026 `overtone/sonic-pi/src/sonic_pi/fx.clj` | MIT for the first; EPL 2.0, or GPL 2.0 or later with the exception, for the second |
| `gverb` | `fxgverb.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `hpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `ixi_techno` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `krush` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj`. Written again in `supercollider/krush.scd`, which is MIT, with one fix; which of the two ours follows was **not traced** | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `level` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `lpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `mono` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `nbpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `nhpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `nlpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `normaliser` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `nrbpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `nrhpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `nrlpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `octaver` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `pan` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `panslicer` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `ping_pong` | `fxdsp.go` | `supercollider/ping_pong.scd` | MIT |
| `pitch_shift` | `fxdsp6.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `rbpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `reverb` | `fxdsp.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `rhpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `ring_mod` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `rlpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `slicer` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `tanh` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `tremolo` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `vowel` | `fxvowel.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `whammy` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `wobble` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |

`bitcrusher` also follows, in part, the `Decimator` of sc3-plugins, which its design calls: its
comment says so. Sonic Pi's page lists sc3-plugins under GPL 2.0 or later.

## Not confirmed

- The code here was not compared with SuperCollider's or Sonic Pi's. What is said to follow
  them is what the comments here say. SuperCollider's licence was read at its commit
  `0f84e2c`, 25 December 2026.
- Freeverb, whose comb and all-pass `effects/dsp.go` names: no licence was looked up.
- **When each effect was ported, and from which version of Sonic Pi, is not recorded.** The code
  came to susynth's repository on 10 December 2026 from an older one, which was not looked
  at. So what the page said at that time is not known either.
- sc3-plugins' own licence was not read, only what Sonic Pi's page says of it.
