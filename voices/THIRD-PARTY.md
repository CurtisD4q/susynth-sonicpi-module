# What the synths are made from

The synths of Sonic Pi that `voices/` plays, and what each one follows. They are in the
helper program, and this list goes with every module it is in (`build.sh` puts it after `THIRD-PARTY.md`).

They came from the older program, [`susynth-sonicpi`](https://github.com/CurtisD4q/susynth-sonicpi) 1.4.1
(`c389060`), whose code was written in Go, following the designs: no file of any project below is here.
Every source was read on 27 and 28 December 2026: Sonic Pi at its commit `68a38d0`, SuperCollider at `0f84e2c`,
Overtone at `eb53178`. The words between quotation marks are the source's own.

**Where the words on the designs are.** Those of the Eclipse licence are in the `README.md` of the
Overtone designs' folder, which also offers the GPL, "either version 2 of the License, or (at your option) any
later version, with the GNU Classpath Exception", as a Secondary License. Each of its files has at its head: "Copyright
2013, 2014, 2015 by Sam Aaron" (`chiptune.clj`: "2013, 2014, 2015, 2016"; `core.clj`: "2013, 2014, 2015, 2017") and "Permission is granted for use, copying,
modification, and distribution of modified versions of this work as long as this notice is included." Those of the GPL
designs are at the head of each file. Those of the MIT licence are in Sonic Pi's `LICENSE.md`. `licenses/sonic-pi.txt`,
`licenses/epl-2.0.txt` and `licenses/overtone.txt` have them whole.

**SuperCollider's own words.** Each file named, in `server/plugins/`, has at its head "Copyright (c) 2002 James
McCartney. All rights reserved." and the licence quoted.

## Each synth

A design's file is under `etc/synthdefs/designs/` in Sonic Pi.

| Synth | Here | What it follows | Its licence, in its source's own words |
| --- | --- | --- | --- |
| `bass_foundation` | `designs.go` | `supercollider/bass_foundation.scd`, adapted from SuperCollider's `examples/demonstrations/stealthissound.scd`, by Nick Collins after the book "Steal this Sound" | **Design:** "Published there under GPL v3, so re-published under the same terms". **stealthissound.scd:** "under GNU GPL 3 as per SuperCollider license". **SuperCollider's** **Saw** (`OscUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `bass_highend` | `designs.go` | `supercollider/bass_highend.scd`, adapted from SuperCollider's `examples/demonstrations/stealthissound.scd`, by Nick Collins after the book "Steal this Sound" | **Design:** "Published there under GPL v3, so re-published under the same terms". **stealthissound.scd:** "under GNU GPL 3 as per SuperCollider license". **SuperCollider's** **Saw** (`OscUGens.cpp`); **RLPF, BLowShelf and BPeakEQ** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `beep` | `designs.go` | `supercollider/beep.scd`, "Translated from the original Overtone design in" `basic.clj` | **Design:** "The bundled synth designs (synthdefs) are under the MIT License"; the one it was translated from, "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's SinOsc** (`OscUGens.cpp`), which it calls, is a sine: ours is made by Go's own `math.Sin` |
| `bnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **BrownNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `chipbass` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/chiptune.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". A triangle of 32 steps and 16 levels, made by the program's own tables (`tables.go`) |
| `chiplead` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/chiptune.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pulse** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `chipnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/chiptune.clj`, whose 16 noise bands are, by its comment, "taken from information on http://nesdev.com/NESSOUND.txt" | **Design:** "Made available under the terms of the Eclipse Public License 2.0". The page the figures are from, by Brad Taylor, 19 February 2003, states no licence. They are in by the owner's word of 27 December 2026, with the page named |
| `cnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **ClipNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `dark_ambience` | `designs.go`, `../ugens/gverb.go` | `overtone/sonic-pi/src/sonic_pi/atmos.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **GVerb** (`ReverbUGens.cpp`, whose head says "Copyright (c) 2005 blackrain"; the algorithm is Juhana Sadeharju's, "Copyright (C) 1999", under the same licence: see `gverb` in [THIRD-PARTY.md](../THIRD-PARTY.md)); **Ringz and RLPF** (`FilterUGens.cpp`); **PinkNoise, BrownNoise, WhiteNoise, ClipNoise and GrayNoise** (`NoiseUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `dpulse` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pulse** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `dsaw` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `dtri` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **LFTri** (`LFUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `dull_bell` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/bell.clj`; its comments and its method are those of an example in Overtone (`src/overtone/examples/compositions/bells.clj`). That example names <http://computermusicresource.com/Simple.bell.tutorial.html> for the same four partials | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **Overtone:** "The MIT License" (`licenses/overtone.txt`). The page of the figures states no licence. They are in by the owner's word of 27 December 2026, with the page named |
| `fm` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **SinOsc** (`OscUGens.cpp`); **LPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `gnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **GrayNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `growl` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/atmos.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw and SinOsc** (`OscUGens.cpp`); **LPF and RLPF** (`FilterUGens.cpp`); **PitchShift** (`DelayUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `hollow` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/atmos.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **PinkNoise, BrownNoise, WhiteNoise, ClipNoise and GrayNoise** (`NoiseUGens.cpp`); **BPF, LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_beep` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **SinOsc** (`OscUGens.cpp`); **the LFSaw, LFPulse and LFTri that move the note** (`LFUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_dsaw` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_fm` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **SinOsc** (`OscUGens.cpp`); **the LFSaw, LFPulse and LFTri that move the note** (`LFUGens.cpp`); **LPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_pulse` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pulse** (`OscUGens.cpp`); **the LFSaw, LFPulse and LFTri that move the note** (`LFUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_saw` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw** (`OscUGens.cpp`); **the LFSaw, LFPulse and LFTri that move the note** (`LFUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_sine` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **SinOsc** (`OscUGens.cpp`); **the LFSaw, LFPulse and LFTri that move the note** (`LFUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_tri` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **LFTri and the LFSaw, LFPulse and LFTri that move the note** (`LFUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `noise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **WhiteNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `organ_tonewheel` | `designs.go` | `supercollider/organ_tonewheel.scd`, made for Sonic Pi by Ben Marx after Chris Wigington and Zé Craum | **Design:** "Published with Sonic Pi under GPL v3". **SuperCollider's** **SinOsc** (`OscUGens.cpp`); **Vibrato** (`LFUGens.cpp`); **LPF and HPF** (`FilterUGens.cpp`); **Pan2** (`PanUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `piano` | `piano.go`, `piano.pcm` | `supercollider/piano.scd`, which plays **MdaPiano**, of sc3-plugins (`github.com/supercollider/sc3-plugins` at `d79bd21`, `source/MdaUGens/`): "UGens ported from Paul Kellett's VST plugins", "MdaPiano ported to SC3 by Dan Stowell" | **Design:** "The bundled synth designs (synthdefs) are under the MIT License". **MdaPiano** (`MdaUGens.cpp`): "(c) Paul Kellett, Dan Stowell", "released under the MIT license or under the GPL "either version 2 of the License, or (at your option) any later version"". **The recordings:** see below |
| `pluck` | `pluck.go` | `overtone/sonic-pi/src/sonic_pi/traditional.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pluck** (`DelayUGens.cpp`); **PinkNoise** (`NoiseUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `pnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **PinkNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version". It does not sound just as it did in the older program, whose pink noise was made by a filter of Paul Kellet's; the page of that states no licence |
| `pretty_bell` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/bell.clj`, which names an article in Sound On Sound, August 2002, figure 8, for its three partials; its comments and its method are those of an example in Overtone (`src/overtone/examples/compositions/bells.clj`) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **Overtone:** "The MIT License" (`licenses/overtone.txt`). The page of the figures states no licence that could be read. They are in by the owner's word of 27 December 2026, with the page named |
| `prophet` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/retro.clj`, which names "Steal This Sound, Mitchell Sigman"; its text and its five oscillators are those of `prophet` in Overtone (`src/overtone/synth/sts.clj`) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **Overtone:** "The MIT License" (`licenses/overtone.txt`). **SuperCollider's** **Pulse and SinOsc** (`OscUGens.cpp`); **LFTri** (`LFUGens.cpp`); **LFNoise1** (`NoiseUGens.cpp`); **Normalizer, RLPF and LeakDC** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `pulse` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pulse** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `rodeo` | `designs.go` | `supercollider/rodeo.scd`, "Adapted from" a file in a collection whose keeper says "None of them were written by me"; the same code is in SuperCollider's `stealthissound.scd` | **Design:** "The bundled synth designs (synthdefs) are under the MIT License". **stealthissound.scd:** "under GNU GPL 3 as per SuperCollider license". So it is GPL 3.0 here. **SuperCollider's** **Pulse** (`OscUGens.cpp`); **BLowPass4** (`FilterUGens.cpp`); **DelayC** (`DelayUGens.cpp`); **LFNoise1** (`NoiseUGens.cpp`); **the pans of Splay** (`PanUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `saw` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `sine` | `designs.go` | `supercollider/beep.scd`, "Translated from the original Overtone design in" `basic.clj` | **Design:** "The bundled synth designs (synthdefs) are under the MIT License"; the one it was translated from, "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's SinOsc** (`OscUGens.cpp`), which it calls, is a sine: ours is made by Go's own `math.Sin` |
| `square` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pulse** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `subpulse` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pulse and SinOsc** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `supersaw` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/retro.clj`, whose sound is that of `supersaw` in Overtone (`src/overtone/inst/synth.clj`) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **Overtone:** "The MIT License" (`licenses/overtone.txt`). **SuperCollider's** **LFSaw** (`LFUGens.cpp`); **LeakDC, RLPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `tb303` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/retro.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw and Pulse** (`OscUGens.cpp`); **LFTri** (`LFUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `tri` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **LFTri** (`LFUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `winwood_lead` | `designs.go` | `supercollider/winwood_lead.scd`, adapted from SuperCollider's `examples/demonstrations/stealthissound.scd`, by Nick Collins after the book "Steal this Sound" | **Design:** "Published there under GPL v3, so re-published under the same terms". **stealthissound.scd:** "under GNU GPL 3 as per SuperCollider license". **SuperCollider's** **Pulse** (`OscUGens.cpp`); **LFTri** (`LFUGens.cpp`); **RLPF and BLowShelf** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `zawa` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/retro.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **SyncSaw, LFSaw, LFPulse and LFTri** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |

**The piano's recordings.** `piano.pcm` has the 586,349 numbers of `mdaPianoData.h`, in the same folder and at the same commit, each as 16 bits
with the low byte first, and nothing else (SHA-256 `2a3d61a54f25b90508d61f997eab9ecd3e24268f8913241c8ea0a5fe679d3944`). That file has
no head of its own; it is a part of the plug-in whose licence is quoted above. The same numbers are in `Piano/Source/mdaPianoData.h` of
`github.com/hollance/mda-plugins-juce` at `5527024`, whose `LICENSE.txt` says "Copyright (c) 2008 Paul Kellett" over the words of the MIT licence. Neither says who
recorded the piano.

## The sample player

`player.go` plays a sample as Sonic Pi's own two players do: the plain one, for a sample with no more than `amp:`, `pan:`, `lpf:`, `hpf:`,
`rate:` and the envelope's options, and one with `start:`, `finish:`, filters with envelopes of their own, a normaliser and a
compressor. `ReadSample` reads the FLAC files that Sonic Pi has them as. [`SAMPLES.md`](../SAMPLES.md) says whose the samples are.

| Here | What it follows | Its licence, in its source's own words |
| --- | --- | --- |
| `player.go` | **Design:** `overtone/sonic-pi/src/sonic_pi/samplers.clj` and, for options that slide, `core.clj`, read at `68a38d0`, with the compiled players where they say otherwise. Which of the two is used: `app/server/ruby/lib/sonicpi/lang/sound.rb`. **SuperCollider's** units, read at `0f84e2c`: **PlayBuf, BufRd and PitchShift** (`DelayUGens.cpp`); **EnvGen and Line** (`LFUGens.cpp`); **LPF, HPF, Normalizer and Compander** (`FilterUGens.cpp`); **Pan2 and Balance2** (`PanUGens.cpp`) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's:** GPL, "either version 2 of the License, or (at your option) any later version" |
| `../samples/flac/flac.go` | the FLAC reader of `github.com/CurtisD4q/min-media` at `2be61e5a001d`, copied, with a note at its head and no other change | "Apache License, Version 2.0" (its `LICENSE`, which names no holder; the text is in `LICENSE-TEXTS.txt`) |

**Measured** against Sonic Pi's compiled players (SuperCollider 3.13.0, its `LFUGens` plug-in built from `0f84e2c` with what Sonic Pi's own engine mends in it): 92 ways to play a sound made for
it, one side and two, differ by 57 dB or more under the sound; the 195 samples, played plainly, by 146 dB or more. `go run ./against samples` measures it
again, and `testdata/sonicpi-samples.tsv` holds the tests to it.

**Not as in Sonic Pi:** `pitch_dis:` and `time_dis:` have the same odds, but not the same throws. With `compress: 1` and `slope_below:` under 1,
Sonic Pi's compressor lets a burst through as a sound begins after near silence. Ours never gives more than twice the threshold, or twice what it was, however slow `clamp_time:` is, as with the `compressor` effect
([README.md](../README.md#where-an-effect-is-not-as-in-sonic-pi)). A control block is 64 frames, as SuperCollider's is unless it is told otherwise.

## What more than one of them uses

| Here | What | Licence |
| --- | --- | --- |
| `parts.go` | SuperCollider's LPF, HPF, BPF, RLPF, BLowShelf, BPeakEQ, LeakDC and Normalizer (`FilterUGens.cpp`), Saw and Pulse (`OscUGens.cpp`), LFTri, LFSaw and Vibrato (`LFUGens.cpp`), DelayC and PitchShift (`DelayUGens.cpp`; the second in `../ugens/pitchshift.go`), WhiteNoise, ClipNoise, BrownNoise, GrayNoise, PinkNoise and LFNoise1 (`NoiseUGens.cpp`) | GPL, "either version 2 of the License, or (at your option) any later version" |
| `envelope.go` | the shapes of SuperCollider's envelope segments (`EnvGen`, `LFUGens.cpp`) | the same |
| `mixer.go` | Sonic Pi's mixers: see "How loud they are" | the same, and MIT for the design |
| `blit.go` | SuperCollider's **Saw and Pulse** (`OscUGens.cpp`), and the two tables they read (`common/Samp.cpp`), read at `0f84e2c` | GPL, "either version 2 of the License, or (at your option) any later version" |
| `voice.go`, `control.go`, `sweep.go`, `tables.go`, `synths.go` | the note itself, `control`, and tables of waves without harmonics too high for the sample rate. No source is named for them | ours: this module's, GPL 3.0 |
| `live.go`, `../ugens/slide.go` | how an option goes to another value: **`varlag`** in `overtone/sonic-pi/src/sonic_pi/core.clj` and, for which options have it and what is made of them before it, the compiled designs (`etc/synthdefs/compiled`), read at `68a38d0`; SuperCollider's **EnvGen** (`LFUGens.cpp`), read at `0f84e2c` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's:** GPL, "either version 2 of the License, or (at your option) any later version" |
| `../ugens/slide.go`, a slide of shape 2, 6 or 7 | Sonic Pi's own engine, SuperSonic 0.107.1, as `68a38d0` has it: `dsp/scsynth/synth/plugins/LFUGens.cpp` at `99e5cdc`, which mends these shapes for negative numbers and for 0 | the file's own notice: GPL, "either version 2 of the License, or (at your option) any later version" |

## How an option slides

`control` changes any option that a synth's design in Sonic Pi reads as it sounds: over its `_slide` where the design has one for it, by its `_slide_shape` (0 at once, 1
straight, 2 by equal parts, 3 a sine, 4 welch, 5 by `_slide_curve`, 6 squared, 7 cubed, 8 held until the end), and at once where it has none. `noise:` of `hollow` and
`dark_ambience`, and what an envelope is made of, stay as the note began.

**Measured:** 178 changes, each option of each synth among them, by `go run ./against slides`. From the change on what differs is 26 dB or more under the sound, for most 60 or more, and no tenth of
a second is more than 0.2 dB louder or softer (1.5 for `wave:` of `tb303`); `testdata/sonicpi-slides.tsv` holds the tests to it. Synths with chance in them are compared by the mean of 30 notes, and are within 3 dB.
Each of the 249 options that Sonic Pi lets `control` change on these synths is heard to change where it is on Sonic Pi's compiled design (`go run ./against options`;
`testdata/sonicpi-control.tsv` holds the tests to it). `testdata/sonicpi-options.txt` is the list of them, written by `options.rb` from Sonic Pi's
`app/server/ruby/lib/sonicpi/synths/synthinfo.rb` at `68a38d0`, which is under the MIT License.

Some designs do it their own way, and ours follow them:

- `bass_foundation`, `bass_highend`, `organ_tonewheel`, `rodeo` and `winwood_lead` slide their note, and their cutoff, in Hz and not in semitones.
- `mod_range:` of `mod_dsaw` goes straight, whatever shape is said. `amp:` of `chipnoise` changes at once unless a shape is said.
- `sub_amp:` of `subpulse` changes at once. A shape or a curve for `dpulse_width:` of `dpulse` has it change at once too: the design takes the width for them.
- `chiplead` and `chipbass` have `note_resolution:`, whose steps a note goes in. `chiplead`'s are 0.1 unless a set says: note 60.58 sounds as 60.5.

Ours differs on purpose here: `fm`, `mod_fm` and `rodeo` do not burst. A cutoff that jumps from 30 to 100 has Sonic Pi's `fm` come out 44 times as loud as full; ours is held to 4. And another
`wave:` for `tb303` begins with a cycle of its own, where Sonic Pi has all three run beside one another.

## How loud they are

Each synth is as loud as Sonic Pi's own: its design's level (`amp-fudge`) and no other. The older program brought them all to
the loudness of `beep`. Until 28 December 2026 this module did too, and `hollow` was 16 dB louder beside `beep` than in Sonic Pi.

**Measured:** Sonic Pi's compiled designs (`etc/synthdefs/compiled` at `68a38d0`), played by SuperCollider 3.13.0's scsynth with nothing said but the
note, at C3, C4 and C5; the loudest 400 ms by BS.1770. `testdata/sonicpi.tsv` has what came of it, and a test holds every synth
to it, to a dB. `go run ./against synths` measures it again.
Four levels were not the design's, and are now: `fm` has its 0.8, `mod_dsaw` its 1.3 (it had 1.1), and
`rodeo` has its compressor off unless a set turns it on, as the compiled design has it and Sonic Pi sends no other (it was 8 dB too loud). `prophet` had a trim of ours,
and has none now.
SuperCollider's `Saw` and `Pulse` leak: a level that is held sinks, by 0.999 a sample. The normaliser that comes after most of them sees that, so
it is here now too (`leaky` in `parts.go`).

**How near the sounds themselves are.** Each synth is measured plain (a second), with `release:` 0.1 and 0.05, with a filter that is all but shut (`cutoff: 30`) and with a narrow
pulse. Laid over Sonic Pi's, frame for frame, most differ by 40 dB or more under the sound, plain notes by 45 to 135. `chipbass`, which is read from our own tables, differs by 26 to 32 up to C5. Plain notes of those whose note moves (`mod_`) differ by 43 or more: their waves go by
SuperCollider's own 32-bit steps, and so turn in the same control block. `prophet`, `growl` and `organ_tonewheel` have chance in them: two of Sonic Pi's own `prophet` notes are as far from each
other (13 to 30 dB) as ours is from them, and an organ with `rs_freq: 0`, which leaves the chance out, differs by 138; those with noise or chance in them cannot be laid over. `Saw` and `Pulse` are SuperCollider's own sums (`blit.go`), so how a
wave begins is Sonic Pi's too: that is most of a short note.

**Where ours differs on purpose:**

- `bass_highend` does not burst. Its design squares the sound with a power that keeps the sign, so that the half of a wave below 0 is divided by what can be 0. With
  `cutoff: 30` Sonic Pi's came to 465 and 2,585 times full level here, and to 40,226 in another measurement. Ours is held to 4 before its two shelves, which a plain note does not reach.
- `pluck` with `decay:` or `sustain:` is about 3 dB louder than Sonic Pi's. Its design has -1 for `decay_level:` where a set names none, and no word that it stands for
  `sustain_level:`, as in the others: so its envelope goes through 0 and out on the other side. Ours goes to `sustain_level:`, which is what Sonic Pi's own page says.
- `chipbass` stays in tune. From about note 80 Sonic Pi's folds to a wrong pitch, and from 96 it is all but silent, by a measurement of 28 December 2026.
  Ours plays the note, so up there the two are not alike.
- A wave above half the sample rate is silent. SuperCollider divides by 0 there.

An envelope is
Sonic Pi's own, a level for each control block of 64 frames: with no `attack:` a note is silent for its first block and rises over the second. There is no
shortest attack, and no filter that takes out a lean to one side: the second is the mixer's to do.

**Sonic Pi's mixers** (`mixer.go`). Read in `app/server/ruby/lib/sonicpi/lang/sound.rb` (`job_mixer`) and
`etc/synthdefs/designs/supercollider/mixer.scd`, at the same commit. The first is under Sonic Pi's own licence, and only its figure, 0.3, is used; the second is one of the bundled
designs, under the MIT License, and calls SuperCollider's **HPF, LPF and LeakDC** (`FilterUGens.cpp`).

- All that a run plays, synths and samples alike, goes through that run's own mixer at 0.3 (10.5 dB down), after its effects. It
  leaves room: the sum has to pass 3.3 before the limiter acts.
- The main mixer has a high-pass filter at MIDI note 22 (29 Hz), a low-pass one at 135.5 (20.5 kHz), `LeakDC`, and two more filters at 10 Hz and 20.5 kHz.
  Together they take 8.3 dB at 27.5 Hz (A0), 5.9 at 32.7 (C1), 2.5 at 50, 0.6 at 100, and 0.1 at 220.
- All of that is linear, so `Mixer` does it to each part by itself, and the sum is the same. **Each part goes through one, after its effects**, as its last stage in the helper (`Part` in `voices/play`, which susynth's `kit/voicehelp` asks for). Measured against
  the two compiled mixers: 130 dB under the sound, where the limiter has nothing to do.
- Last is a limiter, which is not here: susynth's own does it. It has the same ceiling (0.99), look-ahead and release of 50 ms; Sonic Pi's
  release goes to 400 ms where the sum stays too loud for long.

Nothing is cut or turned down in `voices/`: a sound goes over 1 as it is.

## Not as in the older program

The plain synths (`saw`, `square`, `pulse`, `tri`, `dpulse`, `dtri`, `fm`, and those that begin with `mod_`, but for
`mod_dsaw`) were of the older program's own making: they had no filter where a set names no `cutoff:`, and a level that was
measured in place of a normaliser. Here they are made as in Sonic Pi's `basic.clj`. Their saws and pulses are SuperCollider's own (`blit.go`); `dtri` and `tri` come from the
module's own tables (`tables.go`), which leave out what is too high for the sample rate. `pnoise` has another pink noise.
`beep`
has no filter, as in Sonic Pi: there, a `cutoff:` given to it did something. So these do not sound as they did there. And no synth has the older program's level or its shortest attack of 3 ms.

## Not here

| Synth | Why |
| --- | --- |
| `sc808_bassdrum`, `sc808_snare`, `sc808_clap`, `sc808_claves`, `sc808_closed_hihat`, `sc808_open_hihat`, `sc808_cowbell`, `sc808_cymbal`, `sc808_maracas`, `sc808_rimshot`, `sc808_tomlo`, `sc808_tommid`, `sc808_tomhi`, `sc808_congalo`, `sc808_congamid`, `sc808_congahi` | adapted from SC-808 by Yoshinosuke Horiuchi, of which Sonic Pi's `LICENSE.md` says that "the original carries no formal licence text" |
| `kalimba`, `gabberkick`, `rhodey`, `tech_saws` | each is made from a design posted on sccode.org, whose page states no licence |
| `blade` | "taken from Roger Allen's gist", which states no licence |
| `hoover` | made after two people's pages that could not be read; no licence was found |
| `sound_in`, `sound_in_stereo` | they have no sound of their own: they play what comes in from outside |
