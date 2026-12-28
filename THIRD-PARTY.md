# What the Sonic Pi module is made from

A list of what is there, not legal advice. The licence files themselves are in
`LICENSE-TEXTS.txt`, and the module's own licence, GPL-3.0, is in `LICENSE`.

**In the helper program** (`susynth-sonicpi-fx`), and nothing else is compiled into it:

| What | Licence | Where it comes from |
| --- | --- | --- |
| the effects and the few lines round them (`effects/`, `cmd/`), the synths and the sample player (`voices/`: a list of their own, *What the synths are made from*), and what runs the language shut in (`language/shut/`) | GPL-3.0 | this repository, copyright Curtis D4Q |
| the units of SuperCollider's that `effects/` and `voices/` share (`ugens/`) | GPL-3.0 | this repository, after SuperCollider's `GVerb` and `PitchShift`: see `gverb` and `pitch_shift` below |
| susynth's `kit/` (`beside`, `fpu`, `fx`, `fxhelp`, `lang`, `langhelp`, `music`, `score`, `voicehelp`) | Apache-2.0 | `github.com/CurtisD4q/susynth`, at the version `go.mod` names |
| in `language/shut/grow_unix.go`: memory that grows in place | Apache-2.0 | susynth's `internal/modhost/grow_unix.go` and `grow.go`, copied; the file says from which commit |
| in `samples/flac/`: what reads a FLAC file | Apache-2.0 | `github.com/CurtisD4q/min-media` at `2be61e5a001d`, copied; the file says so |
| wazero, the sandbox: `github.com/tetratelabs/wazero` | Apache-2.0, with a `NOTICE` | `github.com/tetratelabs/wazero`, at the version `go.mod` names |
| `golang.org/x/sys`, which wazero asks what the processor can do with | BSD-3-Clause, with a `PATENTS` file | go.dev, at the version `go.mod` names |
| Go's standard library and runtime | BSD-3-Clause, with a `PATENTS` file | go.dev |

**Sonic Pi's synths and samples** have lists of their own. The samples go with the language: the module of effects alone has none.

| What | Its list | In short |
| --- | --- | --- |
| the synths and the sample player (`voices/`) | [voices/THIRD-PARTY.md](https://github.com/CurtisD4q/susynth-sonicpi-module/blob/main/voices/THIRD-PARTY.md) | GPL-3.0. Each synth, the design it follows and that design's licence; the piano's recordings, MIT or GPL |
| the samples (`samples/`) | [SAMPLES.md](https://github.com/CurtisD4q/susynth-sonicpi-module/blob/main/SAMPLES.md) | CC0 1.0. Each sample, who made it and the page that says so. The sounds are not in this repository |

**What the effects follow.** They were ported to Go; no file of either project below is in
this repository.

| Project | What was taken | Licence |
| --- | --- | --- |
| Sonic Pi | the designs and options of 37 effects, not followed in every part ([README.md](README.md#where-an-effect-is-not-as-in-sonic-pi) says where), the name and options of `bitcrusher`, and the `vowel` effect's table of formants | by each design's file: see "Each effect" below |
| SuperCollider | the sums of the filters, shelves, delay lines, normaliser and slow waves the effects share, which `effects/` says are SuperCollider's | GPL-3.0 as a whole. The files that these are in say version 2 or any later one: see "SuperCollider's own words" below |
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

**SuperCollider's own words** (at its commit `0f84e2c`): the eight files named in the table, in `server/plugins/`, each have a notice at
their head. Seven say "Copyright (c) 2002 James McCartney", and `ReverbUGens.cpp` says "Copyright (c) 2005 blackrain". All say
that it "is free software; you can redistribute it and/or modify it under the terms of the GNU General Public
License as published by the Free Software Foundation; either version 2 of the License, or (at your option) any later
version". Its `README.md` says that the whole is under version 3. This module is under version 3.

| Effect | Here, in `effects/` | Sonic Pi's design | Its licence, in its source's own words |
| --- | --- | --- | --- |
| `autotuner` | `fxautotune.go`, `pitchfollow.go` | `supercollider/autotuner.sc`, "based on the pseudo-UGen by Marcin Pączkowski", PitchShiftPA, and by its own words on the work of Keith Lent, Juan Pampin and Joseph Anderson | **Design:** "Published there under GPL v3, so re-published under the same terms". **SuperCollider's Pitch and BufWr** (`DelayUGens.cpp`); **GrainBuf** (`GrainUGens.cpp`); **LFSaw, Impulse and Phasor** (`LFUGens.cpp`, `TriggerUGens.cpp`); **LFNoise0** (`NoiseUGens.cpp`); **Lag** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `band_eq` | `fxdsp5.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's MidEQ** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `bitcrusher` | `fxcrush.go` | none: ours, written from the plain maths of the effect, following nobody. Its name and its options are Sonic Pi's | ours: this module's, GPL 3.0 |
| `bpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's BPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `compressor` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Compander** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `distortion` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". It calls no filter or delay of SuperCollider's |
| `echo` | `fxdsp.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's CombN** (`DelayUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `eq` | `fxdsp5.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's BLowShelf, BPeakEQ and BHiShelf** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `filter` | `fxfilter.go` | none: Sonic Pi has no effect of this name | ours: this module's, GPL 3.0. A second-order filter by the usual formula; no source is named for it |
| `flanger` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj`, as it was until 3 December 2026 (see below) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's AllpassC** (`DelayUGens.cpp`); **Limiter** (`FilterUGens.cpp`); **LFSaw, LFPulse, LFTri and LFCub** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `gverb` | `fxgverb.go`, `../ugens/gverb.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's GVerb** (`ReverbUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version": see below |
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
| `pitch_shift` | `fxdsp6.go`, `../ugens/pitchshift.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's PitchShift** (`DelayUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version". With `quality: 1` it is a sum of our own: see below |
| `rbpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's Resonz** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `reverb` | `fxdsp.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's FreeVerb2** (`ReverbUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `rhpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RHPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `ring_mod` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's ring1** (`BinaryOpUGens.cpp`); **Limiter** (`FilterUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `rlpf` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `slicer` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's LagUD and Lag** (`FilterUGens.cpp`); **LFSaw, LFPulse, LFTri and Impulse** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `tanh` | `fxdsp2.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". It calls no filter or delay of SuperCollider's |
| `tremolo` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's LFSaw, LFPulse, LFTri and LFCub** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `vowel` | `fxvowel.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's BBandPass** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `whammy` | `fxdsp4.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's DelayC** (`DelayUGens.cpp`); **LeakDC** (`FilterUGens.cpp`); **LFSaw** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `wobble` | `fxdsp3.go` | `overtone/sonic-pi/src/sonic_pi/fx.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's RLPF, RHPF, LagUD and Lag** (`FilterUGens.cpp`); **LFSaw, LFPulse, LFTri and Impulse** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |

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
- **`gverb`** is SuperCollider's `GVerb`, as its version 3.13 has it, on each side of the sound. It was a reverb of our own until 28 December 2026.
  **Whose it is:** SuperCollider's `ReverbUGens.cpp` says at its head "Copyright (c) 2005 blackrain", under GPL, version 2 or any later one, and names no one else. The
  same sums, with the same names and the same numbers (0.125541, 0.816490, 210, 159, 562 and the rest), are in `github.com/swh/ladspa` at `0f54d24`,
  in the folder `gverb/`: there `gverb.c` and `gverbdsp.c` say "Copyright (C) 1999 Juhana Sadeharju" and "either version 2 of the License, or (at your option) any later version",
  and `gverb_1216.xml` says "GVerb algorithm designed and implemented by Juhana Sadeharju. LADSPA implementation and GVerb speeds ups by Steve Harris."
  So it is under the same licence whichever way it came. Both were read on 28 December 2026.
- **`autotuner`** was a sum of our own until 28 December 2026, under Sonic Pi's name and options. It is its design now, unit by unit.
- **`pitch_shift`** is SuperCollider's `PitchShift`, on each side. Until 28 December 2026 it was a sum of our own of two grains. With
  `quality: 1` it is another sum, `pvshift.go`: a phase vocoder, by the method of Laroche and Dolson as the
  commit it came in with says (`3d9e3af` of the older repository). That names a method, and no code.
- **What no source is named for** is this module's own, GPL 3.0: `limits.go`. The commit it came in with names no code of anyone's.
- **`ring_mod`, `whammy`, `compressor`, `wobble`, `vowel`, `eq`, `distortion`, `krush` and `tanh`** were brought to their designs on 28 December 2026, from the
  files that the table names, read at `68a38d0`, and the units they call, read at `0f84e2c`: `ring1` (`BinaryOpUGens.cpp`), `Compander`, `RLPF` and
  `RHPF` with a cutoff that moves, and `BLowShelf` and `BHiShelf` (`FilterUGens.cpp`). In two places ours differs on purpose:
  see [README.md](README.md#where-an-effect-is-not-as-in-sonic-pi).
- **`slicer`, `panslicer`, `tremolo`, `flanger` and `ixi_techno`** were near their designs, and were brought to them on 28 December 2026: the slow waves are worked out in
  32-bit floats as `LFUGens.cpp` does, a level or a cutoff goes to its new value over a control block (`BinaryOpUGens.cpp`, `PanUGens.cpp`,
  `FilterUGens.cpp`), all read at `0f84e2c`.
- **`reverb`** follows SuperCollider's `FreeVerb2`, which its design calls: its comment names it, and its 24
  delay lengths and the way `room` and `damp` are used are the same. (Until 28 December 2026 what goes round a delay line came back one sample
  sooner in ours, and so the reverb rang otherwise.) `FreeVerb2` is in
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

Nothing is left open. What was open until 27 December 2026, and how it was settled:

- **Is the code here what its comments say it follows?** The filters, shelves, delays, normaliser, compressor, slow
  waves and reverb in `effects/` were read beside SuperCollider's: each follows the unit its comment names. The options of
  the 38 effects from Sonic Pi were held to the designs': the names are the same, and so is what each is unless a set
  says. (Left out here are the options that say how fast another moves, and the table of random numbers that three designs read:
  that table is not in this module, which makes its own.)
- **Which version of Sonic Pi were they ported from?** It is not recorded, and makes no difference: `fx.clj`, where 36 of the
  designs are, was the same file, byte for byte, in every version from 3.3.0 (January 2021) to 28 November 2026,
  when they were ported. (`bitcrusher` was one of them then.) `ping_pong.scd` has not changed since March 2020, nor `krush.scd` since July 2026.
- **Did anyone say more than the files say?** Nobody was asked. What is said here is what the files and the licences' own
  texts say.
