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
<<<<<<< HEAD
| Sonic Pi | the designs and options of 37 effects, the name and options of `bitcrusher`, and the `vowel` effect's table of formants | by each design's file: see "Each effect" below |
| SuperCollider | the filters, shelves, delay lines and normaliser the effects share, which `effects/dsp.go` and `effects/fxdsp.go` say are SuperCollider's | GPL-3.0, as its `README.md` says. The notice in its `server/plugins/FilterUGens.cpp` says version 2 or later, copyright 2002 James McCartney |
=======
| Sonic Pi | the designs and options of 38 effects, and the `vowel` effect's table of formants | by each design's file: see "Each effect" below |
| SuperCollider | the sums of the filters, shelves, delay lines, normaliser and slow waves the effects share, which `effects/` says are SuperCollider's | GPL-3.0 as a whole. The files that these are in say version 2 or any later one: see "SuperCollider's own words" below |
>>>>>>> origin/main
| SuperCollider's `FreeVerb2` | the sums and the delay lengths of the `reverb` effect | GPL, version 2 or any later one, by the notice in its own file: see `reverb` below |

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

The vowel effect's table stays under the Eclipse Public License 2.0, by the owner's decision of 27
December 2026.

## Each effect

The design an effect was ported from, by the file it is in at Sonic Pi's commit `68a38d0`, under
`etc/synthdefs/designs/`, and what `LICENSE.md` says of that file. For `flanger` it is the file its
design was in when it was ported. The words between quotation marks are the source's own; each source was read for
this on 27 December 2026.

**Where the words on the designs are:** those of the Eclipse licence are in the `README.md` of the Overtone designs'
folder. It goes on: "This Source Code may also be made available under the following Secondary Licenses", and names the
GPL, "either version 2 of the License, or (at your option) any later version, with the GNU Classpath Exception".
`fx.clj` says at its own head: "Permission is granted for use, copying, modification, and distribution of modified
versions of this work as long as this notice is included." Those of the MIT licence are in Sonic Pi's
`LICENSE.md`. `licenses/sonic-pi.txt` has all of these whole, with the copyright lines.

**SuperCollider's own words** (at its commit `0f84e2c`): the seven files named in the table, in `server/plugins/`, each have a notice at
their head. Six say "Copyright (c) 2002 James McCartney", and `ReverbUGens.cpp` says "Copyright (c) 2005 blackrain". All say
that it "is free software; you can redistribute it and/or modify it under the terms of the GNU General Public
License as published by the Free Software Foundation; either version 2 of the License, or (at your option) any later
version". Its `README.md` says that the whole is under version 3. This module is under version 3.

| Effect | Here, in `effects/` | Sonic Pi's design | Its licence, in its source's own words |
| --- | --- | --- | --- |
<<<<<<< HEAD
| `autotuner` | `fxautotune.go` | a design of our own, by the comment in its file. Sonic Pi has one too, `supercollider/autotuner.sc` | ours: this module's. (Sonic Pi's: GPL 3.0) |
| `band_eq` | `fxdsp5.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `bitcrusher` | `fxcrush.go` | none: ours, written from the plain maths of the effect, following nobody. Its name and its options are Sonic Pi's | ours: this module's, GPL 3.0 |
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
=======
| `autotuner` | `fxautotune.go` | the options, and what each is unless a set says, are those of `supercollider/autotuner.sc`; the sums are our own, by the comment in our file | ours: this module's, GPL 3.0. Sonic Pi's file: "Published there under GPL v3, so re-published under the same terms". So it is GPL 3.0 either way |
| `band_eq` | `fxdsp5.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's MidEQ** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `bitcrusher` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | EPL 2.0, or GPL 2.0 or later with the Classpath Exception |
| `bpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's BPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `compressor` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Compander** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `distortion` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". It calls no filter or delay of SuperCollider's |
| `echo` | `fxdsp.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's CombN** (`DelayUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `eq` | `fxdsp5.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's BLowShelf, BPeakEQ and BHiShelf** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `filter` | `fxfilter.go` | none: Sonic Pi has no effect of this name | ours: this module's, GPL 3.0. A second-order filter by the usual formula; no source is named for it |
| `flanger` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj`, as it was until 3 December 2026 (see below) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's AllpassC** (`DelayUGens.cpp`); **Limiter** (`FilterUGens.cpp`); **LFSaw, LFPulse, LFTri and LFCub** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `gverb` | `fxgverb.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". SuperCollider's **GVerb** (`ReverbUGens.cpp`), which the design calls, was measured and not followed: see below |
| `hpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's HPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `ixi_techno` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RLPF** (`FilterUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `krush` | `fxdsp2.go` | `supercollider/krush.scd`, which Sonic Pi wrote again from `overtone/sonic-pi/src/sonic_pi/fx.clj` (see below) | **Design:** "The bundled synth designs (synthdefs) are under the MIT License"; the one it was written from, "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RLPF and LeakDC** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `level` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". It calls no filter or delay of SuperCollider's |
| `lpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's LPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mono` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Pan2** (`PanUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `nbpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's BPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `nhpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's HPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `nlpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `normaliser` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `nrbpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Resonz and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `nrhpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RHPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `nrlpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RLPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `octaver` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's LPF and LeakDC** (`FilterUGens.cpp`); **ToggleFF** (`TriggerUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `pan` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Balance2** (`PanUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `panslicer` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Balance2** (`PanUGens.cpp`); **LagUD and Lag** (`FilterUGens.cpp`); **LFSaw, LFPulse, LFTri and Impulse** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `ping_pong` | `fxdsp.go` | `supercollider/ping_pong.scd` | **Design:** "The bundled synth designs (synthdefs) are under the MIT License". **SuperCollider's PingPong** (`SCClassLibrary/Common/Audio/DelayWr.sc`) and **Balance2** (`PanUGens.cpp`): "free software available under Version 3 the GNU General Public License" for the first, whose file has no notice, by SuperCollider's `README.md`; "either version 2 of the License, or (at your option) any later version" for the second |
| `pitch_shift` | `fxdsp6.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's PitchShift** (`DelayUGens.cpp`), whose idea of overlapped grains ours changes: GPL, "either version 2 of the License, or (at your option) any later version". With `quality: 1` it is a sum of our own: see below |
| `rbpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Resonz** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `reverb` | `fxdsp.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's FreeVerb2** (`ReverbUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `rhpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RHPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `ring_mod` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Limiter** (`FilterUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `rlpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `slicer` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's LagUD and Lag** (`FilterUGens.cpp`); **LFSaw, LFPulse, LFTri and Impulse** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `tanh` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". It calls no filter or delay of SuperCollider's |
| `tremolo` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's LFSaw, LFPulse, LFTri and LFCub** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `vowel` | `fxvowel.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's BBandPass** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `whammy` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's DelayC** (`DelayUGens.cpp`); **LeakDC** (`FilterUGens.cpp`); **LFSaw** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `wobble` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RLPF, RHPF, LagUD and Lag** (`FilterUGens.cpp`); **LFSaw, LFPulse, LFTri and Impulse** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
>>>>>>> origin/main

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
- **`gverb`** is a reverb of our own, by its file: it "is not GVerb's own algorithm". Its decay, damping and early
  echoes were set by measuring the sound that SuperCollider's `GVerb` makes. Read beside `GVerb` for this: the one has 8 delay
  lines and the other 4, of other lengths, and ours has none of its tables.
- **`pitch_shift`** plays two grains where SuperCollider's plays four, and evens their level, which SuperCollider's does not. With
  `quality: 1` it is another sum, `pvshift.go`: a phase vocoder, by the method of Laroche and Dolson as the
  commit it came in with says (`3d9e3af` of the older repository). That names a method, and no code.
- **What no source is named for** is this module's own, GPL 3.0: `limits.go`, and `oversample.go` and `adaa.go`, which keep
  `distortion`, `krush` and `tanh` from sounding harsh. The commits they came in with name no code of anyone's.
- **`reverb`** follows SuperCollider's `FreeVerb2`, which its design calls: its comment names it, and its 24
  delay lengths and the way `room` and `damp` are used are the same. `FreeVerb2` is in
  `server/plugins/ReverbUGens.cpp` (read at `0f84e2c`, 27 December 2026). That file's notice says "Copyright (c)
  2005 blackrain", and that it is under the GNU General Public License, "either version 2 of the
  License, or (at your option) any later version". This module is under version 3.
- **`bitcrusher`** was written again on 27 December 2026, from the maths alone: each sample is held for
  the sound's rate divided by `sample_rate` frames, and rounded to one of the 2^`bits` steps between -1 and 1;
  its `cutoff` is a Butterworth low-pass, from its formula. `effects/fxcrush.go` has the sums. sc3-plugins'
  `Decimator`, Steve Harris's `decimator` and the code that was here before were not opened while it was
  written. The one before followed `Decimator` in part, and is in versions 0.1.0 and 0.1.1.

## In the repository, not in the module

`older/` has checksums measured from the older program's playing of Sonic Pi's 34 examples (of the notes,
the sound and its levels), and a table of what each example asks for. The examples and the lists of
their notes are not here. Of the examples Sonic Pi's `LICENSE.md` says, at commit `33a17f5`, that they
are released under CC BY-SA 4.0, and are copyright Sam Aaron unless a comment `# coded by` names another
author. `older/EXAMPLES.md` has the name each gives; five give none.

## What this rests on

<<<<<<< HEAD
- But for `flanger`, `krush`, `reverb`, `bitcrusher` and the `vowel` table, the code here was not compared with
  SuperCollider's or Sonic Pi's. What is said to follow them is what the comments here say.
  SuperCollider's licence was read at its commit `0f84e2c`, 25 December 2026.
- **Which version of Sonic Pi the effects were ported from is not recorded**, only that it was
  later than 4.6.0 for `krush`, and not later than 28 November 2026.
=======
Nothing is left open but `bitcrusher`, which is being written again to follow nobody. What was open until 27 December 2026, and how it was settled:

- **Is the code here what its comments say it follows?** The filters, shelves, delays, normaliser, compressor, slow
  waves and reverb in `effects/` were read beside SuperCollider's: each follows the unit its comment names. The options of
  the 38 effects from Sonic Pi were held to the designs': the names are the same, and so is what each is unless a set
  says. (Left out here are the options that say how fast another moves, and the table of random numbers that three designs read:
  that table is not in this module, which makes its own.)
- **Which version of Sonic Pi were they ported from?** It is not recorded, and makes no difference: `fx.clj`, where 36 of the
  designs are, was the same file, byte for byte, in every version from 3.3.0 (January 2021) to 28 November 2026,
  when they were ported. `ping_pong.scd` has not changed since March 2020, nor `krush.scd` since July 2026.
- **Did anyone say more than the files say?** Nobody was asked. What is said here is what the files and the licences' own
  texts say.
>>>>>>> origin/main
