# What crosses between susynth and this module

What susynth and this module's program give each other while they run, and what they have in common.
Read from the code of both on 27 December 2026: susynth at `70c4716`, this module at `20e31e4`. It says
what is there. It is not legal advice, and draws no conclusion about any licence.

**In short.**

- The effects run in a program of their own, `susynth-sonicpi-fx`. susynth starts it, and stops it.
- **Sound, numbers, names and a few lines of text pass between the two. No code passes, and no pointer
  or object of either program's.**
- **The two do have something in common: a part of susynth.** Its `kit/` is compiled into both, and
  that is where the lines and the layout of the shared memory are defined. The kit is susynth's own code, under
  Apache-2.0. None of the effects are in susynth, but two small pieces of code and one table are in both
  (see "What the two have in common").
- **All this is of the effects only.** Sonic Pi the language is in this repository and is not given out
  yet. The owner has decided that it is to run in this module's helper program too. **That is not built yet:** as
  the code is today, it would run inside susynth. See "Sonic Pi the language".

## The two programs

| | susynth | the helper, `susynth-sonicpi-fx` |
| --- | --- | --- |
| Whose code | susynth's | this module's effects, round susynth's kit |
| Licence | Apache-2.0 | GPL-3.0 |
| Given out | in susynth's releases | in this module's releases, never in susynth's |
| Built with the other's source | nothing of this module's | four of susynth's packages: `kit/beside`, `kit/fpu`, `kit/fx`, `kit/fxhelp` |

They are two files, two processes, and neither loads the other. susynth starts the helper the first time it
needs to know of an effect, with no arguments. susynth can run without it: a person whose set asks for an effect is then
told that it is not there.

## Over the pipes

The helper's standard input and output, as lines of text with a tab between the fields.

From susynth to the helper:

| Line | What is in it |
| --- | --- |
| `names` | asks which effects there are |
| `new` | makes an effect: a number for it, its name, the sample rate, **the path of its shared memory**, and its options |
| `set` | changes its options: its number, its name, the options |
| `tick` | a block of sound is ready: the effect's number, how many frames, the block's number, and whether there is a sidechain (0 or 1) |
| `free` | the effect of this number is done with |

Options are names with a number each, as JSON: `{"room":0.8}`.

From the helper to susynth:

| Line | What is in it |
| --- | --- |
| `hello susynth-fx 1` | the first line: the name of this way of talking, and its version |
| `names` | the effects it has, as JSON: each one's name, and its mix unless a set says another |
| `say` | **words for the person playing**, one line of at most 400 letters. susynth shows them. The effects use it when there is no memory left for another |

What it writes to its standard error, susynth keeps the end of, to say why it stopped.

This is a real exchange, recorded as susynth played a set with a reverb and a compressor. The `names`
answer is cut short here, and only the first of the 402 `tick` lines are shown:

```
helper   hello susynth-fx 1
susynth  names
helper   names  [{"name":"autotuner","mix":1},{"name":"band_eq","mix":1}, …
susynth  new    1  reverb      48000  /dev/shm/susynth-fx-2961398429.shm  {"room":0.8}
susynth  new    2  compressor  48000  /dev/shm/susynth-fx-2276638601.shm  {"threshold":0.02}
susynth  tick   1  480  2  0
susynth  tick   2  480  2  1
```

**The set itself does not cross:** not its text, not the names of its parts, not its notes. Only the sound that they made
does, with the effects' names and options.

## In the shared memory

Each effect has a piece of its own, 98,368 bytes. susynth makes it, as a file that only the
person's own account can open, in `/dev/shm`. Its name is taken away once both programs have it open.

| Bytes | What lies there | Written by |
| --- | --- | --- |
| 0 to 32,767 | the sound going in: up to 4096 frames, left and right in turn, as 32-bit numbers | susynth |
| 32,768 to 65,535 | the sound of the sidechain, the same way | susynth |
| 65,536 to 98,303 | the sound coming out, the same way | the helper |
| 98,304 to 98,307 | the number of the last block finished | the helper; susynth sets it to 0 at the start |
| 98,308 to 98,311 | how it went: 0 done, 1 not done | the helper |
| 98,312 to 98,319 | how many seconds the effect rings on after its sound is gone | the helper |
| 98,320 to 98,367 | nothing | nobody |

There are no addresses in it, no text and no code. The word at 98,304 is also what susynth sleeps on:
the helper has the system wake susynth when a block is done.

## What else passes

- **A small environment:** `PATH`, `HOME`, `USER`, `LOGNAME`, `TMPDIR` and `XDG_RUNTIME_DIR` as susynth has them, and
  `LC_ALL`, `LANG`, `TERM`, `NO_COLOR` and `GOGC` as susynth sets them. The last tells Go, in the helper, how often to
  look for free memory.
- **The start and the end.** susynth ends the helper by closing its input, and kills it if it has not
  ended two seconds later. If the helper stops by itself susynth starts it again, and makes its effects again.
- **The helper has the person's rights** on the computer, as any program they start does. It is not shut in.

## What the two have in common

This is more than sound and numbers, so it is said here in full.

- **Both are built with the same code of susynth's.** `kit/fxhelp` holds the lines above and the
  layout of the memory, `kit/beside` the sharing and the waking, `kit/fpu` a setting of the processor,
  and `kit/fx` four Go interfaces. Each program has a copy of its own compiled in, and they need not be of the
  same version.
- **So a structure of susynth's is in both:** `fxhelp.Mem`, which is the layout in the table above.
  "No structure of susynth's own is shared" would not be true. What is true is that it is a
  layout of sound and three numbers, and that no Go object, pointer or function goes from one program to the other.
- **The effects are written to susynth's interfaces.** `effects.Source` has the functions that `kit/fx` asks for
  (`Source`, `Unit`, `Keyed`, `Teller`), and the helper's `main` hands it to `fxhelp.Serve`, which is susynth's.
- **They work closely.** susynth waits for the helper's answer to each block before it goes on, for up to two
  seconds. A set's effects are heard only with this module added.
- **Two small pieces of code are in both**, one copy in each repository. Each is under GPL-3.0 here and
  Apache-2.0 there. They were found by comparing the two repositories' Go files line by line:
  - the filter in `effects/fxfilter.go` here and `internal/synth/biquad.go` in susynth. susynth's `LICENSES.md`
    says it was written for susynth;
  - `besselI0`, a function of 12 lines that works out a sum from mathematics (the modified Bessel function), in
    `effects/effects.go` here and `internal/synth/resample.go` in susynth. It has been in susynth since that
    repository's first commit, on 10 December 2026. susynth's `LICENSES.md` does not name it.
- **One table is in both:** the frequencies and widths of sung vowels, copied from Sonic Pi, in
  `effects/fxvowel.go` here and `kit/voice/formants.go` in susynth. Both lists of licences name it.
- **susynth's own tests** fetch this module's source and build its helper, to test with. None of it is kept in susynth's
  repository or given out with susynth.

Nothing in the lines or the memory is of Sonic Pi's but the names of the effects and of their options.

## Sonic Pi the language

`language/` builds `reader.wasm`: Ruby, with Sonic Pi's words, as one WebAssembly file under this module's
GPL-3.0. **It is not in any release.**

**What is decided** (by the owner, 27 December 2026): the language is to run in this module's own helper program, beside
susynth, and not inside susynth. **It is not built yet.** So what will cross then is not known, and is not said here. This
page is to be read again against the code, and brought up to date, when it is built.

**What the code does today.** If the language is built from this repository and added to susynth, it does not run as the rest of
this page says:

- It is not a program beside susynth. **susynth loads it into its own process** and runs it there, in a
  sandbox (wazero, which is compiled into susynth): `internal/modhost` in susynth.
- The sandbox keeps the two apart: the reader has its own memory and cannot see susynth's. susynth copies a question
  in, calls one function (`susynth_call`), and copies the answer out.
- **Much more crosses than for an effect:** the whole text of the set goes in, and notes, mistakes, words and changes
  to the set come out, as JSON. The shapes of these are susynth's, defined in its `kit/modwire`, `kit/lang` and
  `kit/score`. `answer.rb` here reads and writes them. It is Ruby, and the kit, which is Go, is not built into the reader.

So today "a program of its own beside susynth" is true of the effects, and not of the language.

## Where to look

| What | In susynth | Here |
| --- | --- | --- |
| the lines, and the layout of the memory | `kit/fxhelp/fxhelp.go` | the same file, at the version `go.mod` names |
| sharing the memory, and waking | `kit/beside/` | the same |
| starting the helper and handing it sound | `internal/fxhost/` | |
| the helper's `main` | | `cmd/susynth-sonicpi-fx/main.go` |
| the effects | | `effects/` |

## Not checked

- The line by line comparison finds lines that are the same. Code that was written again in other words would not be found so.
- The recording is of one set, on Linux on an amd64 computer. The rest is read from the code.
- A person can add a changed helper of their own. What such a program sends or takes is not said here.
