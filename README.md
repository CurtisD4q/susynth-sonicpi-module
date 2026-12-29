# susynth-sonicpi-module

What [susynth](https://github.com/CurtisD4q/susynth) has that comes from Sonic Pi, as a
module you add to susynth and take away again.

**Where this is.** Version 0.2.0 holds Sonic Pi **the language**, for sets in files that end in `.rb`
([language/README.md](language/README.md)), with 42 of its **synths** and 195 of its **samples**, and the **effects**: reverb,
echo, distortion, the filters and the rest, 40 of them. Most effects follow Sonic Pi's designs, and some do not in every part:
see [Where an effect is not as in Sonic Pi](#where-an-effect-is-not-as-in-sonic-pi). It needs susynth 2.1.0 or newer. Version 0.1.1 holds
the effects alone, some of which sound otherwise there, and is the one for susynth 2.0.3.

susynth holds none of these effects itself: a set that asks for one is played only with
this module added, and susynth's own tests run with it.

## How it works

The effects run in a small program of their own, `susynth-sonicpi-fx`, which susynth starts
beside itself the first time a set asks for an effect, the way it runs its plug-in host (the
program of susynth's own that runs CLAP and VST3 plug-ins beside it). susynth makes sound a
block at a time, a few thousand samples; it hands the program each block and waits for the
answer, so the effects sound exactly as they did compiled in, and are never late.

That program is a program like any other: it is **not** shut in, and runs with your rights. (Sonic Pi the language
runs in it too, in a process of its own, and its synths and samples in a third. Where the language runs the sets are shut in: [language/README.md](language/README.md).)
susynth says so when you add the module, and will not run a helper whose file is not the one
`module.json` names by its SHA-256.

Linux only for now (amd64 and arm64).

## Add it

Ready-built, from [this repository's releases](https://github.com/CurtisD4q/susynth-sonicpi-module/releases). Update susynth to
2.1.0 first (`susynth version` says which you have):

```sh
curl -fLO https://github.com/CurtisD4q/susynth-sonicpi-module/releases/download/v0.2.0/sonicpi-0.2.0.tar.gz
tar xzf sonicpi-0.2.0.tar.gz
susynth modules add sonicpi        # add -replace sonicpi, if you have an older one
susynth modules check sonicpi      # lists its 40 effects
susynth modules remove sonicpi     # takes it away
```

Or build it yourself, with Go 1.26, Node.js 22 and the internet (the build fetches susynth's kit, which is the
Go packages in susynth's `kit/` folder that a module is written with, and Ruby and the samples):

```sh
git clone https://github.com/CurtisD4q/susynth-sonicpi-module
cd susynth-sonicpi-module
./build.sh
susynth modules add dist/sonicpi
```

What you build calls itself `0.2.0-dev`, and not by a release's number, as it may sound other than the release.
`./build.sh effects` builds the effects alone, into `dist/effects/sonicpi`. It needs no Node.js, and susynth 2.0.3 takes it.

## What is in it

| Path | What it is |
| --- | --- |
| `effects/` | the effects, and `effects.Source`, which gives them as susynth asks for effects |
| `cmd/susynth-sonicpi-fx/` | the helper program: a few lines round susynth's `kit/fxhelp` and, for the language and its sounds, `kit/langhelp` and `kit/voicehelp` |
| `samples/`, `SAMPLES.md` | the 195 samples of Sonic Pi's that have a clear licence, which are given out with the language: a table of them, and what fetches and packs them (`go run ./samples`). The sounds themselves are not in this repository |
| `build.sh` | builds the module as susynth takes it, into `dist/sonicpi`, or its effects alone |
| `WHAT-CROSSES.md` | what passes between susynth and the helper: every line, and every byte of the memory they share |
| `THIRD-PARTY.md`, `LICENSE-TEXTS.txt` | what the module is made from, and those licences; `license-texts.sh` writes the second |
| `language/` | Sonic Pi the language: [language/README.md](language/README.md) |
| `ugens/` | two units of SuperCollider's that the effects and the synths share |
| `voices/` | the sound of 42 of Sonic Pi's synths, and its sample player, which are given out with the language: [voices/THIRD-PARTY.md](voices/THIRD-PARTY.md) says what each follows, and which are left out. `voices/play` plays them as susynth asks for the notes of a set |
| `against/` | what holds the module to Sonic Pi itself: its own compiled designs, played by SuperCollider (`go run ./against`). Not in the module |
| `addons/` | what others have made, which is not in the module or its download: [addons/README.md](addons/README.md). Empty for now |
| `RELEASE-NOTES.md` | the text of the next release; its first line names the version, and `release-notes.sh` checks it |
| `effects/testdata/sound.txt` | a hash of every effect's sound |
| `older/` | checksums of what the older program plays for Sonic Pi's 34 examples, and how the language here compares with it. Not in the module |

## The sound must not change

`effects/testdata/sound.txt` holds a hash of what each effect gives for a fixed input, every
sample to the bit, with the processor set as susynth's render threads set it (numbers too
small to matter are zero). It was taken from this code after it had been held, block for
block and bit for bit, to the effects compiled into susynth at the time. A change that alters it
changes how sets that exist sound, and it is not recorded again without its owner's word.

**The hashes are amd64's, and do not hold on arm64.** The module builds and runs on arm64,
but there `go test` fails for all 40 effects, and the sound is not the same to the bit. The
reason is in Go's compiler, not in the effects: on arm64 it joins a multiply and an add into
one instruction that rounds once, and on amd64 it does not. The test's own input is made
with such sums, so it differs first; given amd64's input, 24 of the 40 effects matched and 16,
mostly filters, differed (before seventeen of them changed on 28 December 2026). By how much was not measured for the effects. Built with
`-gcflags=all=-d=fmahash=n`, which turns the joining off, all 40 match; that is a debugging
switch of Go's compiler, and `build.sh` does not use it. All of this was measured under
emulation (qemu), not on an arm64 machine.

```sh
go test ./...
```

`effects/testdata/sonicpi.tsv` has how loud each of the 39 effects of Sonic Pi's is there, each tenth of a second, with one to ten
settings of each (148 in all), and the tests hold ours to it, to 0.3 dB, but for what the next part names. `go run ./against effects`
measures it again and says how far the sounds themselves are apart.

**An option that is changed as the effect sounds** (`Change`, for `control` in a `with_fx`) goes there as in Sonic Pi: over its `_slide`,
by its `_slide_shape` and `_slide_curve`, a value for each control block of 64 frames. Which options slide is in `effects/slide.go`, and
others are at once what they are changed to. `effects/testdata/sonicpi-slides.tsv` has how loud Sonic Pi's are on the way, 109 changes in
36 of the effects, and `go run ./against slides` measures it again: what differs is 28 dB or more under the sound, and in a
tenth of a second at most 0.8 dB. `bitcrusher` is not in it, as its sums are our own. A filter whose
cutoff jumps lets out less than SuperCollider's.

`effects/honest_test.go` measures effects against what they are to do: that whammy
transposes and ring_mod modulates as Sonic Pi's do, and that our own pitch_shift (`quality: 1`) keeps its
level and its pitch. They were susynth's own tests from before the effects left it, and
measure with susynth's `kit/audiotest`.

## Where an effect is not as in Sonic Pi

On 28 December 2026 each effect was read beside its design in Sonic Pi (commit `68a38d0`), and all but
`filter` were also measured: the same six seconds went through ours and through Sonic Pi's own compiled effect, played by
SuperCollider 3.13.0. For 38 of the 40 what differs is 42 dB or more under the sound, but where a burst is held down (below). The others:

| Effect | What is not as in Sonic Pi |
| --- | --- |
| `bitcrusher` | its sums are our own, under Sonic Pi's name and options ([THIRD-PARTY.md](THIRD-PARTY.md)) |
| `filter` | Sonic Pi has no such effect: it is susynth's |

**Improvements of ours**, where we depart from Sonic Pi on purpose:

| Effect | What is better here |
| --- | --- |
| `compressor` | no burst. With `slope_below` under 1, Sonic Pi's design turns what is all but silent up by a million times and more, and is still at that as the next sound begins, the longer the slower `clamp_time` is. Here nothing comes out at more than twice the threshold, or twice what it was, and no gain is over 100. With `slope_below` at 1, which it is unless a set says, and above, it is the same as Sonic Pi's |
| `wobble` | no burst. With `filter: 1` and a cutoff that jumps (`wave` 0 and 1), Sonic Pi's design lets one through at each jump, 38 to 54 times as loud as full in what was measured. Here the filter is worked out in another order. And a cutoff that goes up and down many times a second does not make the sound grow without end: it is held to what a filter that stands still gives at its loudest. That goes for `ixi_techno` too |
| all | what comes out is always a number. An effect that runs away all the same (over a thousand million times full) begins anew |
| `gverb` | it is as in SuperCollider 3.13. In SuperCollider's later source (`0f84e2c`), and in Sonic Pi's own engine at the commit that `68a38d0` names, a slip makes the first of its four delay lines one sample long in most sizes of room. We do not follow that |
| `autotuner` | it hears the right pitch. `Pitch`, which follows it, reads each block of 64 one sample too early in SuperCollider 3.13 and in Sonic Pi's own engine at that commit: in what was measured it took a note of 110 Hz for one of 107. SuperCollider has mended that in its later source (`0f84e2c`), and here it is as there. And a `grains_period` over 4 lays no more than 32 grains over one another, or 4 periods of them: Sonic Pi goes on to 511, which are only louder |
| `pitch_shift` | `quality: 1` is ours: a cleaner sum, 85 ms late, for a set that asks for it by name. Without it `pitch_shift` is Sonic Pi's |

A set can change `max_delay_time` of `whammy`, `room`, `release`, `ref_level` and `tail_level` of `gverb`, `window_size` of `pitch_shift`, and `min_freq` and `max_formant_ratio` of `autotuner`, as they play. In Sonic Pi these stay as they are
when the effect starts.

And for all of them: in a comment an option changes at once, and there is no `pre_mix`, and only `whammy` has
`pre_amp`. Chance (`probability`) has the same odds, but not the same pattern. `amp` counts once in `pan`, `mono`, `panslicer` and
`gverb`, where Sonic Pi's designs use it twice.

## Licence

GPL-3.0 (`LICENSE`), copyright Curtis D4Q for the code written for susynth.

Why GPL-3.0: the effects were ported from Sonic Pi's, which make their sound with
SuperCollider. SuperCollider is under GPL-3.0, and the filters the effects share follow its
own closely. Their owner chose GPL-3.0 to be safe. This is not legal advice.

By Sonic Pi's licence page, as read on 25 December 2026, most of the designs the effects come
from are under the Eclipse Public License 2.0, or GPL 2.0 or later with an exception. Sonic Pi
as a whole is under AGPL-3.0 or later. `THIRD-PARTY.md` lists each effect, the file its design
is in and that file's licence, and when they came in.

susynth itself is under Apache 2.0. It talks to this program over a pipe and shared memory
and holds none of the effects, nor of the language. [WHAT-CROSSES.md](WHAT-CROSSES.md) says exactly what passes
between the two, and what they have in common.
