# Sonic Pi, the language

`reader.wasm`: Ruby, with Sonic Pi's words loaded, as one WebAssembly file that susynth asks as it
asks any language. It reads a set (`.rb`), says what is wrong in it, and gives its notes ahead of time
(`lang.NotePlayer`, in susynth's `kit/lang/ahead.go`). It makes no sound.

It is in the module from 0.2.0 on, which needs susynth 2.1.0 or newer (one that knows `module.json`'s form 2), on Linux. To build it and try it:

```sh
./build.sh
susynth modules add dist/sonicpi               # -replace where the effects are added: they are in it too
susynth modules check sonicpi song.rb
```

## What is in it

| File | What it is |
| --- | --- |
| `build/` | makes `reader.wasm`. What it does, step by step, is at the top of `main.go` |
| `runtime.rb` | Sonic Pi's words and the scheduler that runs them, from `susynth-sonicpi` |
| `stdlib.rb` | small ones of Ruby's libraries, for a set that asks for one (`require 'set'`) |
| `answer.rb` | what susynth asks, and the answers |
| `names.txt` | the names of synths and samples, what each synth has where a set does not say, and which options of each go by the tempo, written by `names.sh` |
| `tempo.rb` | reads which options those are from Sonic Pi's own list, for `names.sh` |
| `ranges.txt` | what Sonic Pi lets each option of a synth, a sample and an effect be, written by `ranges.rb` |
| `chance/` | makes the five tables that `rrand`, `choose` and the rest read. **They are not Sonic Pi's**; `put.go` finds a person's own, and checks them: see "Random numbers" |
| `shut/` | runs `reader.wasm` in the module's helper program, in a sandbox: see below |
| `shut/reader.sha256` | the SHA-256 of the file that this tree builds |
| `THIRD-PARTY.md` | where every part is from, and its licence |

## Random numbers

In Sonic Pi `rrand`, `choose`, `shuffle` and the rest read their numbers from five tables that never change, so a set plays the same each time.
So it does here, but the tables are this module's own, and **a set that leaves something to chance plays other notes than in Sonic Pi.** Sonic Pi's
page names no licence for its tables: this module does not have them, and does not fetch them.

**Have you Sonic Pi on the computer? Then its tables play, and the notes are Sonic Pi's.** Nothing has to be done where it is
installed from Sonic Pi's own `.deb` (`/usr/lib/sonic-pi`) or from Flathub.

Otherwise put it where susynth has its modules, once. `susynth modules folder` says where that is: a folder that ends in `modules`. Beside it make
one called `sonicpi-tables`, as a link to the folder of your Sonic Pi:

```sh
ln -s /where/sonic-pi/is ~/.local/share/susynth/sonicpi-tables
```

or as a folder with the five files `rand-stream.wav`, `rand-stream-pink.wav`, `rand-stream-light-pink.wav`, `rand-stream-dark-pink.wav` and
`rand-stream-perlin.wav`, which are in Sonic Pi's `etc/buffers`. This folder comes before a Sonic Pi that is installed. Start susynth again after it.

**Which tables play is said** as a set first leaves something to chance, in the log and by `render` and `check`: Sonic Pi's (known by their
SHA-256), others that are in the folder, or this module's own, and that the folder's cannot be read where that is so.

The helper reads the files, before it gives up its rights, and not the sandbox. Each has to be a WAV file of 441,000 whole numbers of
16 bits, one side, and all five have to be there. They are written over this module's own in the memory of each new copy, which are as long; the
sandbox gets no file, no function and no memory more, and a set is not told where they were. That takes 2 to 6 ms a copy.

**Measured:** with Sonic Pi's tables put in, `rand`, `rand_i`, `shuffle` and `choose` gave the same as Sonic Pi's own code (`core.rb` at `68a38d0`), for four seeds of
each of the five. So are the chances in [its 34 examples](#held-to-sonic-pis-own-code).

## The same file every time

`go run ./language/build -o reader.wasm` gives the same bytes each time, here and on GitHub's
computers: a test holds what it builds to `shut/reader.sha256`. Change anything that goes into it, and the test
says the new sum to write there. Nothing in Ruby can tell one build from another: it is started with
a clock that stands still, with no chances of its own, no files, no arguments and no environment.

## What it costs

On two cores of a 2.3 GHz Xeon, in the module's helper, asked by susynth:

| | |
| --- | --- |
| the file | 40 MB; 23 MB zipped |
| compiling it, once for each version, as the module is added | from ten seconds to under a minute, which susynth keeps (79 MB) |
| each start after | 0.4 s, and 20 ms for each copy more |
| memory | about 200 MB, with a copy that reads and a copy that plays, after a minute of `acid` |
| reading a set of 55 lines | 13 to 15 ms |
| what comes of a set in the next 10 ms, asked every 10 ms (`acid`) | 0.6 ms in the middle, 3 ms for one in a hundred, the longest of 2,000 10 ms |
| an hour of `acid`, asked for a tenth of a second at a time | 41 s to work out; the longest answer 10 ms |
| an hour of `blockgame`, the busiest example | 83 s; the longest answer 14 ms |

The two hours were asked in a sandbox and not through the helper, which adds about a quarter of a millisecond to a question.
Memory did not grow in those hours.

## In the helper, shut in

susynth runs the language in this module's helper program, beside itself and not inside. `susynth-sonicpi-fx
language` is that: it runs the `reader.wasm` that lies beside it, and no other file than the one it was built for.

**The helper is not shut in, and a set is.** The helper is a program with the rights of whoever plays. What runs
sets is a sandbox within it (wazero, as in susynth), which is given no folder, no connection, no arguments, no environment
and nowhere to write: a clock, 512 MB, and the time susynth allows for each answer. The tests ask it for all of that
in two ways: from Ruby, through the helper as it is given out, and from a guest that is not Ruby and has nothing
between it and the sandbox. The second is needed, for Ruby carries a file system of its own and says "no such file"
whatever the sandbox would give.

**On Linux there is a second wall, round the first.** Once the helper has read its file, and before it opens a copy, it gives
up its own rights: Linux then refuses it every call but the few that Go needs to run (`shut/wall_linux.go`). It can
open no file, start no program and call nowhere, whatever became of the sandbox, and it cannot take that back. Where a
system will not have it, the sandbox is what there is, as in susynth. The process that makes the effects' sound is
another, and has no such wall: it opens memory to share with susynth as it goes.

**The notes sound as Sonic Pi's own synths and samples**, those of them that have a clear licence: 42 synths
(`voices/`) and 195 samples (`SAMPLES.md`). They are in a third process of the same helper. A synth or a sample of Sonic
Pi's that is left out is silent, nothing plays in its place, and it is said, at its line, as the set is run.
A sample of the person's own is played by its name as Sonic Pi plays one: with all its options, at its level, through every `with_fx`
around it. susynth reads the file and hands over the sound (64 MB of it at the most: a longer one susynth plays itself, louder and without
effects). One that has the name of a sample of Sonic Pi's is the one that is meant. What goes by a
sample's length (`beat_stretch:`, `sample_duration`, `use_sample_bpm`) goes by the file's, as it is when the set is run.

## What a set may do

- **It is Sonic Pi 5.1 that is followed**: its source at `68a38d0`, the commit the synths and samples are from, too. Since 5.1 a set that gives no tempo is at 120 beats a
  minute, and before it was 60. An older set that gives none plays twice as fast, here as there: put `use_bpm 60` at its top, and it plays as it did.
  A line of susynth's own, `# bpm 90`, gives such a set its tempo too. Where the code has a `use_bpm`, that is what counts, for its loops and for susynth's bars.
  The bars have one tempo, read off the text: of a `use_bpm` with a number that stands before the first sound. Where a set changes its tempo later, or works it out (`use_bpm t`), the notes go by it
  and the bars don't: `susynth check` says so, with the tempo they are counted at. A section of a song
  (`# chorus tempo 140`) has no tempo of its own yet.
- **Which options go by the tempo** is Sonic Pi's own list, for each synth and effect by itself. All others are in seconds at any tempo.
  A sample's `attack:`, `decay:`, `sustain:` and `release:` are seconds, and so are the slides of its filters, pitch and rate. `slide:` is in
  seconds as a sound starts and in beats in `control`, as there.
- **`:link`** and a cue from outside have the set's own tempo, which is the one susynth goes by.
- **A mistake as it plays** ends its loop, or gives way to the version of the loop that worked, and is said
  with its line.
- **Code that runs on without a sleep** is ended after so many steps, and so are a thread too many (300)
  and a set that takes all the memory. The rest plays on. It goes by a count and never by a clock, so a slow
  computer plays the same notes.
- **More than there is time to work out:** a loop with a very short sleep would have the whole set late, and so silent.
  Where a set asks for the work of more than 20,000 sleeps in any two seconds of its own time, a note being the work of
  four, the loops and threads that did the most are stopped, and said with their line, until the rest is within that. It
  goes by what each did, and by a count, so that a set plays the same whenever and wherever it is run. Many notes at
  one moment are only as many as they are. The busiest of Sonic Pi's examples asks for some 600.
- **What Ruby cannot be stopped in,** one long sum or a loop that catches every error, is stopped by the
  limit susynth gives with each question: two seconds for a set that plays. susynth then gives the set to a new copy from the
  moment that has come, and leaves it stopped after three times in a row.
- **Its effects hold 256 MB together at the most,** each counted as what it holds. An effect for which there is no room as it begins is left out, and that
  is said at its line. What an effect that is over held is used for the next, so that a set can open them for hours.
- **It has no files, no network and no programs.**

## Not yet, or not as Sonic Pi

- **An option that is out of its range** (`pan: 2`, `amp: -1`) ends the loop in Sonic Pi. Here the loop plays on with it, and the set is told, once and with its line: which
  option, what it may be, and that Sonic Pi would stop there. `check` says it too, of what the text shows. `use_arg_checks true` has it as in Sonic Pi, and with `use_arg_checks false`
  nobody is told.
- **An effect of `with_fx` is each loop's own.** In Sonic Pi loops that play into one `with_fx` go through one effect together. susynth
  has a track, a fader and a stem for each loop, so each has an effect of its own there, made alike and changed alike. That
  sounds the same but for the eight that go by how loud a sound is (`:autotuner`, `:bitcrusher`, `:compressor`, `:distortion`, `:krush`,
  `:normaliser`, `:octaver`, `:tanh`): the set is told of those, once.
- **In a `with_fx`,** `sidechain:` is not heard, and `:record`, `:sound_out` and `:chorus` are not there: what is in them plays without. A
  loop that plays an instrument by a comment plays without the effects round it.
- With susynth's own voices, where this module's cannot be started, no `with_fx`, `control` or slide is heard, and that is said.
- **MIDI and OSC** go out by susynth, and the sandbox reaches nothing. MIDI goes to the output chosen in its Settings, whatever `port:` says, and
  `use_midi_ports` does nothing. `midi_sysex` is not sent, as it can change what an instrument has stored, and `midi_raw` sends one whole message to a
  channel, or clock, start, continue or stop. OSC is off until you turn on "OSC from sets" in Settings: then it goes to
  programs on this computer, and to one address more if you allow it there. To Sonic Pi's own port,
  4560 on this computer, which is where `osc` goes unless a set says, it comes back as the cue `/osc:127.0.0.1:4560/...`, and nothing is sent.
  From a set's first MIDI message on, its `play`s are not sent to the MIDI output as well.
- `stretch_mode:` on a sample (`:tones`, `:beats`): that sample is silent, and it is said.
- **A sample by a file's path** (`sample "~/loops/break.wav"`) is the person's own of that name in susynth's samples folder, for
  a set reads no files: `break`, and `my_break` for `My Break.wav`. One that is not there is silent, and it is said; a sample of Sonic Pi's by that name does not stand in for it.
- **A loop goes through an effect by a comment,** as in any set of susynth's: `# drums through echo phase 0.25 mix 0.4`, or
  `# bus hall reverb room 0.8` with `# drums sends 0.3 to hall`. All 40 of the module's effects have their names there. Times are
  in beats, and frequencies in Hz.
- **A sleep or a `time_warp` below 0** puts a sound back in time, as in Sonic Pi, up to half a second. For a
  set that does it (`sleep -t`) the language works further ahead than it answers, so a change to the set, and
  a cue from outside, is heard a quarter of a second later than in another set, or half a second where the set goes back
  by more than a quarter. A sound asked for before the set began, or
  further back, plays late (Sonic Pi leaves it out), and that is said. So is the first one, where the text does not show that the set goes back
  (`sleep x`, with `x` below 0).
- **Text is UTF-8.** Ruby's converters to Chinese, Japanese and Korean encodings are left out: some of their tables
  state no licence (`THIRD-PARTY.md`).
- **Left out on purpose,** and each said as the set plays, most of them by `check` too: `onset:` and `onset_slices` (the whole sample plays); live sound
  (`live_audio`, `:sound_in`); `use_bpm :midi` (the set's own tempo goes on) and what comes from a gamepad; what reads a file (`run_file`, `load_example`,
  `load_synthdef`); and Sonic Pi's words for its mixer, its tracks and its plug-ins (`set_volume!`, `set_mixer_control!`, `with_track`, `with_send`, `tracks`, `use_plugin`), which a set's
  comment lines do in susynth.

## When a sync is in time

Two loops that count the same beats do not come to one moment at every tempo: Sonic Pi adds up times that are held in steps of a quarter of a millionth of a second, so four quarters end a little before
or after one whole, and whether a `sync` hears the cue of that moment, or waits for the next, goes by it. This module adds them up in the same way, to the last
bit, from one fixed time of day, so that a set has the notes it has in Sonic Pi, the same each time, and in a render.

## A set that is run again

As in Sonic Pi, a `live_loop` that plays is not interrupted: the round that has begun is played to its end, and the next one has the new code. A run that comes as a round
begins is in time for it, and of two runs within a round the last counts. The loop is the one it was, with its `tick`, its chances, its synth and the effects round it; `sync:`,
`delay:`, `init:` and `seed:` are only for a loop that begins. A new loop begins at the run. A function (`define`) is new at once. An `in_thread` with a `name:` plays on as it is.

Four things are otherwise here, on purpose:

- **A loop that is taken out of the set ends** as the set is run. One that waits for its rounds (`sync:`) and has another to wait for now does so at once. In Sonic Pi it plays on until all is stopped; here its track is gone.
- **What plays outside a loop**, and in a thread with no name, begins again, and what the run before had of it ends. In Sonic Pi both play at once.
- **A `use_bpm` that is changed above the loops** is taken by each at its next round: susynth counts its bars by it. A synth, defaults or effects that are changed there are not heard by a loop that plays, as in Sonic Pi, and it is said
  which: stop the loop or play from the start to hear them.
- **A new version that goes wrong** gives way to the one that worked, which plays that very round where nothing of the new had sounded or slept, and is back where the next would begin where something had, and what is wrong is said. In Sonic Pi the loop ends. This is for a new version's first round: one that has played a whole round has worked, and if it goes wrong later, its loop ends, and that is said, as in Sonic Pi.

## Held to Sonic Pi's own code

On 29 December 2026 the language of Sonic Pi itself (`68a38d0`, its sound server stood in for) and this one each played the 655 examples of
its documentation and the 34 sets that come with it, for a minute each, with the same tables of random numbers, and what they asked to be sounded was compared: every note, its time, its options and the
effects it goes through. The 34 have the same sounds at the same times, but for the first of `lorezzed`, which asks for one before the set begins.

## Notes, as susynth gets them

A note's `voice` is the synth or the sample. Its `options` have Sonic Pi's names, and those that are
times are in seconds. `level` is `amp:` kept between 0.001 and 1, and `amp` itself is among the
options as the set has it. A part is a `live_loop` or a named `in_thread` that the set names in so many words;
everything else is of the part that started it, or of `main`.

## Tests

`go test ./language` builds the reader and asks it. `READER=file` takes one that is built,
and `READER_CACHE=folder` keeps it compiled between runs. `langtest.CheckNotes`, susynth's test for a
language that gives notes, asks for each of five songs in pieces of every size, by some 14,500 questions.
