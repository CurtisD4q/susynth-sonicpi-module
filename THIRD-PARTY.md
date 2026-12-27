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
| SuperCollider's `FreeVerb2` | the sums and the delay lengths of the `reverb` effect | GPL, version 2 or any later one, by the notice in its own file: see `reverb` below |
| sc3-plugins' `Decimator`, and the LADSPA plug-in it is a port of, Steve Harris's `decimator` (1202) | in part, how `bitcrusher` lowers the sample rate and the bits | GPL, with no version named: see `bitcrusher` below |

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
`etc/synthdefs/designs/`, and what `LICENSE.md` says of that file. For `flanger` it is the file its
design was in when it was ported.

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
| `flanger` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj`, as it was until 3 December 2026 (see below) | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `gverb` | `fxgverb.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `hpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `ixi_techno` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `krush` | `fxdsp2.go` | `supercollider/krush.scd`, which Sonic Pi wrote again from `overtone/sonic-pi/src/sonic_pi/fx.clj` (see below) | MIT for the first; for the one it was written from, EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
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

**When they came in.** All but `filter`, which was written later, came in on 28 November 2026, in
the older repository [`susynth-sonicpi`](https://github.com/CurtisD4q/susynth-sonicpi), which was
read for this on 25 December 2026: `reverb`, `echo` and `ping_pong` in its commit `314e3ab`,
`autotuner` in `e42eb30`, and the rest, the `vowel` effect's table with them, in `641b9d8`. That
commit says they are as "Sonic Pi's compiled synthdefs make them". It does not say which version
of Sonic Pi. On that day Sonic Pi's page (`c5223008`) put the Overtone designs under the Eclipse
Public License 2.0; it did not name a Secondary License yet.

- **`flanger`:** the two designs do the same sums, so the code does not tell them apart. The date
  does: Sonic Pi's `flanger.scd` was first written on 3 December 2026 (`f0865ab7`), five days
  after ours.
- **`krush`:** ours takes away the constant part of the sound (`leakDC`), and has done so since it
  came in. `krush.scd` does that; the Overtone design does not. So ours follows `krush.scd`, and a
  Sonic Pi later than 4.6.0, which did not have that file (5.0.0 has it). The first line of
  `krush.scd` says it is the Overtone design written again.
- **`reverb`** follows SuperCollider's `FreeVerb2`, which its design calls: its comment names it, and its 24
  delay lengths and the way `room` and `damp` are used are the same. `FreeVerb2` is in
  `server/plugins/ReverbUGens.cpp` (read at `0f84e2c`, 27 December 2026). That file's notice says "Copyright (c)
  2005 blackrain", and that it is under the GNU General Public License, "either version 2 of the
  License, or (at your option) any later version". This module is under version 3.
- **`bitcrusher`** also follows, in part, the `Decimator` of sc3-plugins, which its design calls:
  its comment says so. **It is in this module under GPL-3.0, by the owner's decision of 27 December 2026,** on what
  its two sources say (both read on that day):
  - **sc3-plugins** (`github.com/supercollider/sc3-plugins` at `d79bd21`). The file `Decimator` is in,
    `source/DistortionUGens/DistortionUGens.cpp`, has no notice of its own and names no version. The
    `license.txt` it comes with is the text of the GPL's version 2. Its help page calls it a "Port of a
    similarly-named ladspa plugin", with the "Plugin ID 1202".
  - **Steve Harris's plug-in**, which that is (`decimator_1202.xml` in `github.com/swh/ladspa` at `0f54d24`). The file
    names Steve Harris as its maker, says `<meta name="copyright" value="GPL"/>`, and names no version. The `COPYING` it comes with is the text of version 2 too.
  - **What that text says of a program that names no version,** in its section 9: "If the Program does not specify a
    version number of this License, you may choose any version ever published by the Free Software Foundation."
  - Sonic Pi's page reads sc3-plugins so too: "GPL-2.0-or-later, used under GPL-3.0" (at `f4f8103`).

## In the repository, not in the module

`older/` has checksums measured from the older program's playing of Sonic Pi's 34 examples (of the notes,
the sound and its levels), and a table of what each example asks for. The examples and the lists of
their notes are not here. Of the examples Sonic Pi's `LICENSE.md` says, at commit `33a17f5`, that they
are released under CC BY-SA 4.0, and are copyright Sam Aaron unless a comment `# coded by` names another
author. `older/EXAMPLES.md` has the name each gives; five give none.

## Not confirmed

- But for `flanger`, `krush`, `reverb`, `bitcrusher` and the `vowel` table, the code here was not compared with
  SuperCollider's or Sonic Pi's. What is said to follow them is what the comments here say.
  SuperCollider's licence was read at its commit `0f84e2c`, 25 December 2026.
- **Which version of Sonic Pi the effects were ported from is not recorded**, only that it was
  later than 4.6.0 for `krush`, and not later than 28 November 2026.
- Nobody was asked about `Decimator`: what is said of it above is what its files and the GPL's own text say.
