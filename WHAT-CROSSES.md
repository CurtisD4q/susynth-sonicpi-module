# What crosses between susynth and this module

What susynth and this module's program give each other while they run, and what they have in common.
Read from the code of both on 27 December 2026: susynth at `c031e69`, this module at `c7d3452`. It says
what is there. It is not legal advice, and draws no conclusion about any licence.

**In short.**

- The effects run in a program of their own, `susynth-sonicpi-fx`. susynth starts it, and stops it.
- **Sound, numbers, names and a few lines of text pass between the two. No code passes, and no pointer
  or object of either program's.**
- **The two do have something in common: a part of susynth.** Its `kit/` is compiled into both, and
  that is where the lines and the layout of the shared memory are defined. The kit is susynth's own code, under
  Apache-2.0. None of the effects are in susynth, but two small pieces of code and one table are in both
  (see "What the two have in common").
- **That is so of the effects, which are what is given out.** Sonic Pi the language, which is not given out yet, runs in the
  same program, in a process of its own, and more passes for it: **the text of a set goes to it, and notes and words come
  back.** Its synths and samples run in it too, in a third process: **notes go to it, and sound comes back.** The parts that
  follow are of the effects; the last two are of the language and its sounds.

## The two programs

| | susynth | the helper, `susynth-sonicpi-fx` |
| --- | --- | --- |
| Whose code | susynth's | this module's effects, and what runs its language, round susynth's kit |
| Licence | Apache-2.0 | GPL-3.0 |
| Given out | in susynth's releases | in this module's releases, never in susynth's |
| Built with the other's source | nothing of this module's | nine of susynth's packages: `kit/beside`, `kit/fpu`, `kit/fx`, `kit/fxhelp`, `kit/langhelp`, and for the sounds of the language `kit/voicehelp`, `kit/lang`, `kit/music`, `kit/score`; and one file of its own, copied (see "Sonic Pi the language") |

They are two files, two processes, and neither loads the other. susynth starts the helper the first time it
needs to know of an effect, with no arguments. (For the language it starts it again, with one, and once more for its sounds.) susynth can run without it: a person whose set asks for an effect is then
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
GPL-3.0. **It is not in any release.** `./build.sh whole` makes a module with it, which a susynth later than 2.0.3 takes.

**It runs in this module's helper, and not in susynth.** By the owner's decision of 27 December 2026, and as the code is
built. susynth starts the same program a second time, with one argument, the word `language`. That process runs
`reader.wasm`, which lies beside it, in a sandbox of its own, and makes no sound. The effects are in the other. susynth loads
nothing of the language: it holds `reader.wasm` to its SHA-256 and does not run it.

**More crosses than for an effect: the whole text of a set goes to the helper, and notes, mistakes and words come back.**
Over the pipes, as for the effects, with no memory shared:

| Line | What is in it |
| --- | --- |
| `hello susynth-lang 1` | from the helper, its first line |
| `open` | from susynth: a number for a copy of the language, how long opening it may take, and **the path of a folder** in susynth's cache to keep what is compiled in |
| `opened` | the copy of this number is open |
| `ask` | from susynth: a copy's number, the question's number, how long the answer may take, and **the question, as JSON** |
| `answer` | the copy's number, the question's, and **the answer, as JSON**, on one line |
| `stopped` | the copy of this number is no more, and why, in words |
| `close` | from susynth: the copy of this number is done with |

This is a real exchange, recorded as susynth read a set of one loop with one copy and played it with another. Answers are cut
short, and only the first of the 58 `until` questions is shown. (susynth also sends the names of the effects it has with
each question. They are left out here.)

```
helper   hello susynth-lang 1
susynth  open     1  60000  /home/…/.cache/susynth/compiled/ae171f6c…
helper   opened   1
susynth  ask      1  1  10000  {"ask":"describe"}
helper   answer   1  1  {"wire":1,"can":["check","play"],"description":{"Name":"sonicpi","Title":"Sonic Pi", …
susynth  ask      1  2  10000  {"ask":"read","code":"live_loop :beat do\n  sample :bd_haus\n  sleep 0.5\nend\n"}
helper   answer   1  2  {"reading":{"Parts":[{"Name":"beat","First":1,"Last":4,"Heard":true}], …
susynth  open     2  60000  /home/…/.cache/susynth/compiled/ae171f6c…
helper   opened   2
susynth  ask      2  2  2000  {"ask":"run","code":"live_loop :beat do\n  sample :bd_haus\n  sleep 0.5\nend\n", …
helper   answer   2  2  {"mistakes":[]}
susynth  ask      2  3  2000  {"ask":"until","play":{"to":0.26,"most":8192}}
helper   answer   2  3  {"given":{"events":[{"at":0.0,"kind":"tempo","tempo":60.0},{"at":0.0,"kind":"note","part":"beat", …
susynth  close    2
```

- **The shapes of the questions and answers are susynth's**, defined in its `kit/modwire`, `kit/lang` and `kit/score`.
  `answer.rb` here reads and writes them. It is Ruby, and has none of those packages, which are Go, in it. (Two of them
  are in the helper for the sounds: see below.) The lines are `kit/langhelp`'s, which is in both programs.
- **No code crosses**, and no pointer or object of either program's. What a set is, a program in Ruby, crosses as its text,
  to the helper.
- **susynth checks what comes back**, as it does for any language: an answer in time, notes in their order, plain
  names.
- **The helper's rights.** The process is a program with the person's rights. What runs a set in it has none of them (a sandbox),
  and on Linux the process gives its own up before it runs a set: `language/README.md`.
- **The end.** susynth kills this process when it is done with it or when it does not answer. It ends by itself when susynth
  does. The environment is the one above, without `GOGC`.
- **What the two have in common for it:** `kit/langhelp`; one file copied from susynth into `language/shut/grow_unix.go`, under
  Apache-2.0, which says so; and wazero, a library by others under Apache-2.0, of which each has a copy of its own compiled in.

## Sonic Pi's synths and samples

`voices/` has the synths and the sample player, and `samples.zip`, beside the helper in the whole module, the samples. **They
are not in any release either.** susynth starts the same program a third time for them, with the word `voices`. That
process sounds the notes that the language gave. susynth has none of the synths, and does not open `samples.zip` but to
hold it to its SHA-256.

**Notes cross, and sound comes back. The text of the set does not cross to this process.** Over the pipes:

| Line | What is in it |
| --- | --- |
| `hello susynth-voices 1` | from the helper, its first line |
| `names` | from susynth, a question; and the answer: the names of the synths and the samples, as JSON |
| `open` | from susynth: a player's number, the sample rate, and **the path of its shared memory** |
| `opened`, `refused` | the player is there, or why it is not, in words |
| `notes` | from susynth: a player's number, and **notes, as JSON**, with the time up to which all are given. A note is as the language gave it: when, which part and line it is from, the name of the synth or sample, the pitch, and its options, names with a number each |
| `restart` | from susynth: forget it all, and count from this frame |
| `wrong`, `late`, `say` | words for the person: a note that cannot be played, with its line; how many came too late; anything else |
| `close` | from susynth: the player of this number is done with |

**In the shared memory**, 8,392,704 bytes for each set that plays: 4096 bytes of numbers (how far the sound is made, how far
it is read, and until when each part sounds), and then 64 rings of 16,384 frames of sound, one for each part, left and right
in turn as 32-bit numbers. susynth makes it, in `/dev/shm`, and its name is taken away once both have it open. The helper
writes the sound about a tenth of a second ahead, and susynth copies it out. susynth does not wait for the helper as it does for an effect.

- **What the two have in common for it:** `kit/voicehelp`, which has the lines and the layout, and `kit/lang`, whose `Event`
  is a note. `kit/music` and `kit/score` come with that. `voices/play` is written to `voicehelp`'s interfaces, as the
  effects are to `kit/fx`.
- **No code crosses**, and no pointer or object of either program's.
- **The helper's rights** are the person's, as for the effects: it is not shut in. It runs none of a set's code.
- **The end** is as for the effects.

## Where to look

| What | In susynth | Here |
| --- | --- | --- |
| the lines, and the layout of the memory | `kit/fxhelp/fxhelp.go` | the same file, at the version `go.mod` names |
| sharing the memory, and waking | `kit/beside/` | the same |
| starting the helper and handing it sound | `internal/fxhost/` | |
| the helper's `main` | | `cmd/susynth-sonicpi-fx/main.go` |
| the effects | | `effects/` |
| the language's lines | `kit/langhelp/` | the same, at the version `go.mod` names |
| asking the language, and checking what it says | `internal/langhost/`, `internal/modhost/` | |
| running the language, shut in | | `language/shut/` |
| the questions and answers | `kit/modwire/` | `language/answer.rb` |
| the lines for the sounds, and that memory | `kit/voicehelp/`, `docs/voices.md` | the same, at the version `go.mod` names |
| starting the sounds and taking them | `internal/voicehost/` | |
| the synths and the samples | | `voices/`, `voices/play/` |

## Not checked

- The line by line comparison finds lines that are the same. Code that was written again in other words would not be found so.
- Each recording is of one set, on Linux on an amd64 computer. The rest is read from the code.
- A person can add a changed helper of their own. What such a program sends or takes is not said here.
