# Sonic Pi module 0.2.0

**Sonic Pi the language, with its synths and samples, and its effects.** With this module susynth plays sets
written in Sonic Pi's own words, in files that end in `.rb`. Up to 0.1.1 it held the effects alone.

> **You need this module too if your sets are in another language and use effects in comment lines**, such as
> `// keys through reverb`, or if you make songs from a plan (`susynth compose` and `part`), yourself or with
> an AI agent. Those need the [Glicol module](https://github.com/CurtisD4q/susynth-glicol-module) as well.

**It is for Linux, and needs susynth 2.1.0.** Update susynth first, and then [add the module](#add-it). For susynth 2.0.3 there is
module 0.1.1, with the effects alone.

## What is new since 0.1.1

**The language.** `live_loop`, `play`, `sample`, `sync` and the rest of Sonic Pi's words, run by Ruby in a sandbox. A set
that leaves something to chance plays the same each time. With Sonic Pi on the computer it plays Sonic Pi's notes, by the tables of that Sonic Pi; without, other notes. It says which.
[How to have them](https://github.com/CurtisD4q/susynth-sonicpi-module/blob/main/language/README.md#random-numbers) where they are not found.
`with_fx`, one in another too, `control` and options that slide sound as in Sonic Pi, but that each loop has an effect of its own:
two loops in one `:distortion` do not grate against each other. A sample of your own is played as one of Sonic Pi's is.
`midi`, `osc` and their kin send as in Sonic Pi, but only where you let them: MIDI to the output you choose in susynth's Settings, whatever
port the set names, and OSC, which is off until you turn it on there, to programs on your computer, or to one more address that you allow. `midi_sysex` is not sent.
What is not here yet is said at the line that asks for it, such as `live_audio`. The [language's page](https://github.com/CurtisD4q/susynth-sonicpi-module/blob/main/language/README.md) has the whole list.

**A set's effects hold 256 MB of memory together, at the most.** The busiest of Sonic Pi's examples comes nowhere near that. An effect for which there is no
room is left out, and that is said with its line: the longest `echo` (`max_phase: 60`) takes 64 MB, and most take well under 1.

**42 synths and 195 samples of Sonic Pi's**, under its names. Each synth was measured beside Sonic Pi's own. Those with no clear
licence are left out: 22 synths, such as `:blade`, `:hoover` and the `:sc808_` drums, and 11 samples. One that is missing is silent, nothing plays in its place, and it is said.

**26 of the 40 effects are now made as Sonic Pi's are, and so do not sound as they did.** Each was
laid over Sonic Pi's own, played by SuperCollider. `bitcrusher` is new as well. A set of yours that uses one of these
can sound different:

| Effect | What you hear |
| --- | --- |
| `ring_mod` | the sound itself is in it too, beside the modulated one |
| `whammy` | another interval: `transpose 12` gives an octave and a fifth, and `0` an octave, as in Sonic Pi |
| `vowel` | `voice` 1 to 4 are other vowels than they were; 0 is the same |
| `eq` | the slopes of the two shelves go the other way round; at 1, as they are unless a set says, nothing changes |
| `compressor` | slower for the same `clamp_time` and `relax_time`, and it is in time for a loud beginning |
| `distortion`, `krush`, `tanh` | a rougher top, where the sound has much of it |
| `pitch_shift` | Sonic Pi's own sum. The cleaner one is still here, for a set that says `quality 1` |
| `gverb` | another reverb: SuperCollider's own |
| `autotuner` | Sonic Pi's own sum; it takes a quarter of the time |
| `slicer`, `panslicer`, `tremolo`, `wobble`, `flanger`, `ixi_techno` | they open, close and turn at the moments Sonic Pi's do |
| `reverb` | the same room, but its echoes come round one sample later, so it rings otherwise: in a tenth of a second up to 5 dB louder or softer, with `mix 1` |
| `octaver` | after a silence it can be the other half of the wave that sounds an octave down, as in Sonic Pi |
| `normaliser` and the filters with an `n` before their name | a sound that begins after a silence is up to 0.7 dB louder or softer for its first tenth of a second |
| `bitcrusher` | written again, from the maths of the effect. It is not Sonic Pi's |

**Better than Sonic Pi's, on purpose:** `compressor` and `wobble` have settings that let through a burst
of noise in Sonic Pi. Here they do not. Nor do the synths `fm`, `mod_fm` and `rodeo`, when a set's `cutoff:` jumps up. `gverb` and `autotuner` leave out a slip each. The
[README](https://github.com/CurtisD4q/susynth-sonicpi-module#where-an-effect-is-not-as-in-sonic-pi) says which,
and what else is not as in Sonic Pi.

To have the sound of before, keep 0.1.1.

## Add it

1. Update susynth to 2.1.0 or newer. `susynth version` says which you have.
2. Download `sonicpi-0.2.0.tar.gz` from this release, and where you put it:

```
tar xzf sonicpi-0.2.0.tar.gz
susynth modules add sonicpi
```

If you have an older one of this module, the last line is `susynth modules add -replace sonicpi`.

The download is 63 MB, most of it Ruby and the samples, and takes 90 MB once it is added. susynth then compiles the
language for your computer, once, which took 11 to 17 seconds where it was tried, and keeps that in another 79 MB. Go is not needed. The folder and
the download can be deleted afterwards.

## What it is

40 effects, ported from Sonic Pi's: reverb, echo, ping_pong, distortion, compressor, flanger,
pitch_shift, the filters and the rest. A comment line puts a chain through one, with its options
as words and numbers, or makes a bus that chains share:

```
// keys through reverb room 0.8 mix 0.5
// bus space reverb room 0.9
```

`susynth modules check sonicpi` lists all 40, and susynth's Sounds page has an example of each.
They were inside susynth up to 1.5.2. Eighteen of them sounded otherwise there: see above.

The language, the synths and the samples are new, and above.

## Which susynth it needs

2.1.0 or newer. susynth 2.0.3 does not take this module, and what you had stays as it was. It says:

```
susynth: … is not added: module.json is not read: json: unknown field "voices"
```

Update susynth, and add it again. To stay with 2.0.3, use
[module 0.1.1](https://github.com/CurtisD4q/susynth-sonicpi-module/releases/tag/v0.1.1), which has the effects as they were and not the language.

## Before you add it

**It holds a program that is not shut in.** susynth starts it beside itself the first time a set
asks for an effect, a language or a sound of it, and it runs with your rights on your computer. `susynth modules add` says so.
susynth refuses it if it is not the file `module.json` names by its SHA-256; that does not show
who made it.

**Linux only**, on amd64 and arm64: the language, its synths and samples, and the effects. On macOS and Windows a set in a `.rb` file or one
that uses an effect is not played.

**A set is shut in.** What runs a `.rb` set has no files, no programs and no internet.

## Licence

GPL-3.0. Sonic Pi as a whole is under AGPL-3.0 or later, and its parts are under licences of
their own; the module's `THIRD-PARTY.md` says what was taken from where. Sonic Pi makes its
sound with SuperCollider, which is GPL-3.0, and the filters here follow SuperCollider's closely.

## Not checked

- The download itself. An archive made the same way was tried before this release was out, and
  susynth took it.
- On arm64 the effects are not the same to the last bit as on amd64, measured under emulation. By
  how much was not measured, and it has not been run on an arm64 machine.
- The effects, the synths and the samples have been measured beside Sonic Pi's, and not listened to.
