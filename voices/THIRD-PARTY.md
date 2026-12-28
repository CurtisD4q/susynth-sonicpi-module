# What the synths are made from

The synths of Sonic Pi that `voices/` plays, and what each one follows. They are not in the module that is
given out yet; when they are, this list goes with it, as `language/THIRD-PARTY.md` does.

They came from the older program, [`susynth-sonicpi`](https://github.com/CurtisD4q/susynth-sonicpi) 1.4.1
(`c389060`), whose code was written in Go, following the designs: no file of any project below is here.
Every source was read on 27 and 28 December 2026: Sonic Pi at its commit `68a38d0`, SuperCollider at `0f84e2c`,
Overtone at `eb53178`. The words between quotation marks are the source's own.

**Where the words on the designs are.** Those of the Eclipse licence are in the `README.md` of the
Overtone designs' folder, which also offers the GPL, "either version 2 of the License, or (at your option) any
later version, with the GNU Classpath Exception", as a Secondary License. Each of its files has at its head: "Copyright
2013, 2014, 2015 by Sam Aaron" (`chiptune.clj`: "2013, 2014, 2015, 2016") and "Permission is granted for use, copying,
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
| `beep` | `waves.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's SinOsc** (`OscUGens.cpp`), which it calls, is a sine: ours is made by Go's own `math.Sin` |
| `bnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **BrownNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `chipbass` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/chiptune.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". A triangle of 32 steps and 16 levels, made by the program's own tables (`tables.go`) |
| `chiplead` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/chiptune.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pulse** (`OscUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `chipnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/chiptune.clj`, whose 16 noise bands are, by its comment, "taken from information on http://nesdev.com/NESSOUND.txt" | **Design:** "Made available under the terms of the Eclipse Public License 2.0". The page the figures are from, by Brad Taylor, 19 February 2003, states no licence. They are in by the owner's word of 27 December 2026, with the page named |
| `cnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **ClipNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `dpulse` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `dsaw` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `dtri` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `dull_bell` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/bell.clj`; its comments and its method are those of an example in Overtone (`src/overtone/examples/compositions/bells.clj`). That example names <http://computermusicresource.com/Simple.bell.tutorial.html> for the same four partials | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **Overtone:** "The MIT License" (`licenses/overtone.txt`). The page of the figures states no licence. They are in by the owner's word of 27 December 2026, with the page named |
| `fm` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `gnoise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **GrayNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `growl` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/atmos.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw and SinOsc** (`OscUGens.cpp`); **LPF and RLPF** (`FilterUGens.cpp`); **PitchShift, of which only the swell it gives an unshifted sound is here** (`DelayUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_beep` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `mod_dsaw` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `mod_fm` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `mod_pulse` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `mod_saw` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `mod_sine` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `mod_tri` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `noise` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/noise.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **WhiteNoise** (`NoiseUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `organ_tonewheel` | `designs.go` | `supercollider/organ_tonewheel.scd`, made for Sonic Pi by Ben Marx after Chris Wigington and Zé Craum | **Design:** "Published with Sonic Pi under GPL v3". **SuperCollider's** **SinOsc** (`OscUGens.cpp`); **Vibrato** (`LFUGens.cpp`); **LPF and HPF** (`FilterUGens.cpp`); **Pan2** (`PanUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `pretty_bell` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/bell.clj`, which names an article in Sound On Sound, August 2002, figure 8, for its three partials; its comments and its method are those of an example in Overtone (`src/overtone/examples/compositions/bells.clj`) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **Overtone:** "The MIT License" (`licenses/overtone.txt`). The page of the figures states no licence that could be read. They are in by the owner's word of 27 December 2026, with the page named |
| `prophet` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/retro.clj`, which names "Steal This Sound, Mitchell Sigman"; its text and its five oscillators are those of `prophet` in Overtone (`src/overtone/synth/sts.clj`) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **Overtone:** "The MIT License" (`licenses/overtone.txt`). **SuperCollider's** **Pulse and SinOsc** (`OscUGens.cpp`); **LFTri** (`LFUGens.cpp`); **LFNoise1** (`NoiseUGens.cpp`); **Normalizer, RLPF and LeakDC** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `pulse` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `rodeo` | `designs.go` | `supercollider/rodeo.scd`, "Adapted from" a file in a collection whose keeper says "None of them were written by me"; the same code is in SuperCollider's `stealthissound.scd` | **Design:** "The bundled synth designs (synthdefs) are under the MIT License". **stealthissound.scd:** "under GNU GPL 3 as per SuperCollider license". So it is GPL 3.0 here. **SuperCollider's** **Pulse** (`OscUGens.cpp`); **BLowPass4** (`FilterUGens.cpp`); **DelayC** (`DelayUGens.cpp`); **LFNoise1** (`NoiseUGens.cpp`); **the pans of Splay** (`PanUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `saw` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `sine` | `waves.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's SinOsc** (`OscUGens.cpp`), which it calls, is a sine: ours is made by Go's own `math.Sin` |
| `square` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `subpulse` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/basic.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Pulse and SinOsc** (`OscUGens.cpp`); **LPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `supersaw` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/retro.clj`, whose sound is that of `supersaw` in Overtone (`src/overtone/inst/synth.clj`) | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **Overtone:** "The MIT License" (`licenses/overtone.txt`). **SuperCollider's** **LFSaw** (`LFUGens.cpp`); **LeakDC, RLPF and Normalizer** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `tb303` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/retro.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **Saw and Pulse** (`OscUGens.cpp`); **LFTri** (`LFUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `tri` | `waves.go` | the names, the options and what each is unless a set says, are those of `overtone/sonic-pi/src/sonic_pi/basic.clj`; the wave is made by this program's own tables (`tables.go`). See "The plain waves" below | ours: this module's, GPL 3.0. Sonic Pi's file: "Made available under the terms of the Eclipse Public License 2.0" |
| `winwood_lead` | `designs.go` | `supercollider/winwood_lead.scd`, adapted from SuperCollider's `examples/demonstrations/stealthissound.scd`, by Nick Collins after the book "Steal this Sound" | **Design:** "Published there under GPL v3, so re-published under the same terms". **stealthissound.scd:** "under GNU GPL 3 as per SuperCollider license". **SuperCollider's** **Pulse** (`OscUGens.cpp`); **LFTri** (`LFUGens.cpp`); **RLPF and BLowShelf** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |
| `zawa` | `designs.go` | `overtone/sonic-pi/src/sonic_pi/retro.clj` | **Design:** "Made available under the terms of the Eclipse Public License 2.0". **SuperCollider's** **SyncSaw, LFSaw, LFPulse and LFTri** (`LFUGens.cpp`); **SinOsc** (`OscUGens.cpp`); **RLPF** (`FilterUGens.cpp`): GPL, "either version 2 of the License, or (at your option) any later version" |

## What more than one of them uses

| Here | What | Licence |
| --- | --- | --- |
| `parts.go` | SuperCollider's LPF, HPF, RLPF, BLowShelf, BPeakEQ, LeakDC and Normalizer (`FilterUGens.cpp`), Saw and Pulse (`OscUGens.cpp`), LFTri, LFSaw and Vibrato (`LFUGens.cpp`), DelayC (`DelayUGens.cpp`), WhiteNoise, ClipNoise, BrownNoise, GrayNoise and LFNoise1 (`NoiseUGens.cpp`) | GPL, "either version 2 of the License, or (at your option) any later version" |
| `envelope.go` | the shapes of SuperCollider's envelope segments (`EnvGen`, `LFUGens.cpp`) | the same |
| `voice.go`, `control.go`, `options.go`, `filter.go`, `tables.go`, `oversample.go`, `synths.go` | the note itself, `control`, a filter and tables of waves without harmonics too high for the sample rate. No source is named for them | ours: this module's, GPL 3.0 |

## The plain waves

Sonic Pi's `beep` is a sine and no more, and so is ours. The other plain waves (`saw`, `square`, `pulse`, `tri`, `dpulse`,
`dtri`, `fm` and those that begin with `mod_`) are not made as Sonic Pi makes them: it puts each through a
low-pass filter, and all but `fm` through a normaliser, where ours have a simpler filter and a level that was measured. By the
owner's rule of 28 December 2026 no sound stands in for another under its name, so Sonic Pi's own designs are to take
their place before the synths are given out.

## Not here

| Synth | Why |
| --- | --- |
| `sc808_bassdrum`, `sc808_snare`, `sc808_clap`, `sc808_claves`, `sc808_closed_hihat`, `sc808_open_hihat`, `sc808_cowbell`, `sc808_cymbal`, `sc808_maracas`, `sc808_rimshot`, `sc808_tomlo`, `sc808_tommid`, `sc808_tomhi`, `sc808_congalo`, `sc808_congamid`, `sc808_congahi` | adapted from SC-808 by Yoshinosuke Horiuchi, of which Sonic Pi's `LICENSE.md` says that "the original carries no formal licence text" |
| `kalimba`, `gabberkick`, `rhodey`, `tech_saws` | each is made from a design posted on sccode.org, whose page states no licence |
| `blade` | "taken from Roger Allen's gist", which states no licence |
| `hoover` | made after two people's pages that could not be read; no licence was found |
| `pnoise`, `hollow` | not yet: they need SuperCollider's PinkNoise, in place of a filter whose page states no licence |
| `dark_ambience` | not yet: it needs PinkNoise, and SuperCollider's GVerb, in place of a reverb of our own |
| `piano`, `pluck` | not yet: the older program's are its own, and not `MdaPiano` and `Pluck`, which Sonic Pi's designs play |
| `sound_in`, `sound_in_stereo` | they have no sound of their own: they play what comes in from outside |
