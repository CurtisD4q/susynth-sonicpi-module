# Sonic Pi module 0.1.2

> **You need this module if your sets use effects in comment lines**, such as
> `// keys through reverb`. It is not a language: to play anything at all, add the
> [Glicol module](https://github.com/CurtisD4q/susynth-glicol-module) first. Songs made from a plan
> (`susynth compose` and `part`), by you or by an AI agent, need this one as well.

## What is new since 0.1.1

**Seventeen of the 40 effects are now made as Sonic Pi's are, and so do not sound as they did.** Each was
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
| `bitcrusher` | written again, from the maths of the effect. It is not Sonic Pi's |

**Better than Sonic Pi's, on purpose:** `compressor` and `wobble` have settings that let through a burst
of noise in Sonic Pi. Here they do not. `gverb` and `autotuner` leave out a slip each. The
[README](https://github.com/CurtisD4q/susynth-sonicpi-module#where-an-effect-is-not-as-in-sonic-pi) says which,
and what else is not as in Sonic Pi.

To have the sound of before, keep 0.1.1. To change to this one, if you have an older one:

```
susynth modules add -replace sonicpi
```

## Add it

Download `sonicpi-0.1.2.tar.gz` from this release, then:

```
tar xzf sonicpi-0.1.2.tar.gz
susynth modules add sonicpi
```

Go is not needed. The folder and the download can then be deleted.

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

Sonic Pi the language is not in it.

## Which susynth it needs

susynth 2.0.0 or newer. Version 1.5.2 and older have the
effects inside them and know no modules.

## Before you add it

**It holds a program that is not shut in.** susynth starts it beside itself the first time a set
asks for an effect, and it runs with your rights on your computer. `susynth modules add` says so.
susynth refuses it if it is not the file `module.json` names by its SHA-256; that does not show
who made it.

**Linux only**, on amd64 and arm64. On macOS and Windows a set that uses an effect is not played.

## Licence

GPL-3.0. Sonic Pi as a whole is under AGPL-3.0 or later, and its parts are under licences of
their own; the module's `THIRD-PARTY.md` says what was taken from where. Sonic Pi makes its
sound with SuperCollider, which is GPL-3.0, and the filters here follow SuperCollider's closely.

## Not checked

- The download itself. An archive made the same way was tried before this release was out, and
  susynth took it.
- On arm64 the effects are not the same to the last bit as on amd64, measured under emulation. By
  how much was not measured, and it has not been run on an arm64 machine.
- The effects have been measured, and not listened to, since they left susynth.
