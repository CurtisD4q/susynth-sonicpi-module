# What the older program plays

What [`susynth-sonicpi`](https://github.com/CurtisD4q/susynth-sonicpi) 1.4.1 plays for the 34
examples that come with Sonic Pi, written down before any of it moved here. Sonic Pi as a language
in this module ([`language/`](../language)) is compared with it. Nothing in this folder is in the module that is given out.

| File | What it is |
| --- | --- |
| `notes.tsv` | for each example, a SHA-256 of the list of its notes: 120 seconds of when, which synth or sample, its pitch and options |
| `sound.tsv` | for each, a SHA-256 of its sound: a WAV file of the same 120 seconds, 48 kHz, stereo, 24 bits |
| `levels.tsv` | for each, a SHA-256 of the list of its levels: how loud each second is, left and right, to a hundredth of a dB |
| `language.tsv` | for each, a SHA-256 of what the language here can say of the older program's notes, and one of the language's own notes, or `the same` |
| [`EXAMPLES.md`](EXAMPLES.md) | which examples have random numbers, with_fx, options that slide, and samples |
| [`EXAMPLES-HERE.md`](EXAMPLES-HERE.md) | the same 34, as Sonic Pi 5.1.0 has them, as this module plays them: their notes and their sound against Sonic Pi's own, and what is left out |
| [`TESTS.md`](TESTS.md) | the older program's own tests: which are asked again of the language here, which pass, and where the others went |
| `*.go` | the script that makes all of it, and checks it |

**The lists and the sound are made, and not kept.** The owner chose so: the notes and the levels follow the
songs, second by second, and the songs are not in this repository either. The sound is also 1.1 GB. The
script makes all of it again, the same to the byte.

## Make it again

Go 1.25 or later (this repository asks for 1.26), git and the internet, on Linux with an amd64
processor. A check takes about 4 minutes on 2 cores, and 2 GB of disk while it runs.

```sh
go run ./older check                    # makes it all again and compares: ends with 1 when anything differs
go run ./older notes -work /tmp/older   # writes the lists of notes to /tmp/older/notes, to read: a minute
go run ./older check -work /tmp/older   # a check that keeps notes/, levels/ and sound/ in /tmp/older
go run ./older make                     # writes this folder's checksums anew, but for language.tsv
go run ./older tests                    # asks the older program's own tests of the language here: a minute
go run ./older language                 # holds the language here to the older program's notes: a minute and a half
```

The folder after `-work` is a new or empty one, and has to be outside this repository. The check says which
examples differ, and whether in the notes, the sound or how loud it is. It cannot say which note.

Each run clones both repositories afresh, builds the program, and plays with an empty home folder.
`check` and `make` also hold the first 16 seconds of the notes against those the older program's own
repository keeps (`testdata/golden`), which were recorded another day.

| It is made from | Exactly |
| --- | --- |
| the older program | `CurtisD4q/susynth-sonicpi` at `c389060ec285b89a9713d8a733989251cde981b3`, its release 1.4.1 |
| its Go packages | in that commit (`vendor/`); nothing is fetched |
| Ruby | CRuby 4.0.0 (2025-12-25, revision `553f1675f3`), compiled to WebAssembly by ruby.wasm: the npm package `@ruby/4.0-wasm-wasi` 2.10.1. It is in that commit (`internal/rubyvm/ruby.wasm.gz`); uncompressed its SHA-256 is `84504b924bbaa5745c8280d711a1f0597d6374969b5a324d7e53994f32a94d32` |
| what runs it | wazero 1.11.0, in `vendor/` |
| the samples and the tables of random numbers | in that commit |
| the examples | `sonic-pi-net/sonic-pi` at `33a17f5173ba5421ab69041161823ad20a5014c2`, `etc/examples` |

No Ruby has to be installed, and one that is installed is not used.

**What matters and what does not.** The sound was the same to the byte with Go 1.25.0 (the program
as it was released), 1.25.1 and 1.26.8, and with 1, 2 and 4 threads. It was not on a processor
without the FMA instruction, tried by telling Go there is none: 7 examples differ, each sample by
one step of 24 bits at most (-138 dB). Their notes and their levels stay as they are. arm64, macOS and Windows were not tried; for the effects, arm64 is known to
differ (this repository's `README.md`).

## This module's synths

The synths of `voices/` came from the older program, and until 28 December 2026 `go run ./older voices` held them to it. They
follow Sonic Pi itself now, in their levels, their envelopes and their waves, so nothing of that was the same any more. They are held to Sonic Pi's own
compiled designs instead: `go run ./against synths`.

## How to read the notes

A list is what Ruby said to the rest of the program, a line for each, as `susynth-sonicpi events`
prints it, but without its first column (when Go had asked, which is no part of the music). The
columns are parted by tabs.

`ev` makes or changes a sound: the time in seconds, the loop, the line in the set, the kind, the name,
the options and the run (always 1 here).

| Kind | What |
| --- | --- |
| `p` | a note on a synth |
| `s` | a sample |
| `c` | `control`: the sound, or with `fx=1` the effect, whose `id` it names is changed |
| `f`, `fc` | `with_fx` begins, and its block has ended |

The options are the program's own short names, with times in seconds and not in beats: `n` the
note, `a` `d` `s` `r` attack, decay, sustain and release, `st` and `fi` where a sample starts and ends (0 to
1), `i` which of a bank, `bus` the `id` of the effect it goes through, `parent` that effect's own; `nsl`
`asl` `psl` `cusl` `rsl` how long note, amp, pan, cutoff and rate take to slide; `o_` and a name, an option as
the set gave it. The rest are in `internal/rubyvm/runtime.rb`. `id` counts the sounds and effects.

The other lines: `thr+` and `thr-` (a loop or thread begins, and ends), `ran`, `bpm`, `cue`, `log` (what the
set prints) and `err` (a loop stopped with a mistake: its line, its name and what Ruby said).

## The language here, against those notes

`go run ./older language` builds the language of this tree, asks it for the same 120 seconds of each example,
writes what it answers in the older program's lines, and compares the two. It says for each example that differs
which notes, from which line of the set, when, and by how much, and ends with 1 when anything is not as
`language.tsv` says: also when a note that was wrong is right. It needs node as well (the workflow has 22) and npm's
registry, as building the language does.

```sh
go run ./older language -work /tmp/l    # keeps notes/, language/ and differences/ in /tmp/l, to read
go run ./older language -write          # writes language.tsv anew, after a change that is meant
```

The examples of that commit name no tempo and are from before Sonic Pi 5.1, when a set began at 60 beats a minute, as the older program does. The language begins at
120, as Sonic Pi does now, so the command puts `use_bpm 60` before each.

The tables of random numbers are not in this module. The command takes them from the older program's
clone (`internal/rubyvm/randstream`), holds them to be Sonic Pi's, and puts them in as the helper puts in a person's own
([`language/`](../language/README.md#random-numbers)). The reader is the one that is given out.

**12 of the 34 have the same notes**, by a checksum of what both say. The language follows Sonic Pi itself since 29 December 2026, where the older program did not: its notes were
compared with those of Sonic Pi's own code at `68a38d0` ([`language/`](../language/README.md#held-to-sonic-pis-own-code)), for these 34 sets as that commit has them, and are the same but for the
first sound of `lorezzed`. So this comparison finds what has changed, and no longer says who is right by itself. A name that is left out is still in the notes.

| What differs | Which notes | By how much | Who is right |
| --- | --- | --- | --- |
| `apprentice/haunted`, `illusionist/jungle`, `illusionist/reich_phase`, `magician/echo_drama`, and others that differ in more | when | by 0.05 ms at the most in two minutes: the language adds times up in Sonic Pi's steps ([`language/`](../language/README.md#when-a-sync-is-in-time)), and the older program did not | the language |
| `illusionist/filtered_dnb`, `magician/idm_breakbeat`, `magician/compus_beats` | all, from the second round on | by 0.09 ms at the most in two minutes | the language |
| `incubation/dark_neon` | 30 samples (line 14) | `window_size:` and `time_dis:` of the sample are told | the language |
| `algomancer/blockgame`, `incubation/syncer`, `incubation/mod_303_phade` | many | half a second or a round later or earlier: which cue a `sync` hears of those at one time | the language |
| `illusionist/chord_inversions`, `sorcerer/bach`, `sorcerer/lorezzed`, `wizard/blip_rhythm` | chords, and `play_pattern_timed` | the notes of a chord share its `amp:`, a turned chord is in order, and a pattern's notes are held up to the next | the language |
| `orchard_improv`, `monday_blues`, `blimp_zones`, `shufflit`, `sonic_dreams` | what is printed | a text in quotes, as in Sonic Pi | the language |
| `wizard/time_machine` | 9 notes (line 4) | another `cutoff:`: a `line` begins and goes on as in Sonic Pi | the language |
| `algomancer/cloud_beat` | 50 samples (line 36) | a release of as many seconds as the set says | the language |
| `sorcerer/square_skit` | 480 notes of `:square` (line 18) | an attack half as long: it is in `density 2` | the language |
| `sorcerer/lorezzed` | the first of the synth in line 13 | 48 ms later in the language | neither: it is asked for before the set begins |
| `sorcerer/rerezzed` | the first of the synth in line 11 | 40 ms later in the language | neither: the same |
| `algomancer/sonic_dreams` | 140 notes (lines 43, 47, 57, 60, 63, 66, 237, 238 and 243, from 57.5 s), 16 samples (line 48, from 97.3 s) and 19 printed lines | only the language has them; the older program has two mistakes instead (lines 77 and 191) | the language |
| `magician/acid` | 223 notes of `:prophet` (line 36, from 8.1 s) | an attack of 0.01 beats where the set names none | the language |
| `magician/ambient` | all 81 samples (line 16) | another sample; when, pan, cutoff and rate are the same | the language |

Who is right was read in Sonic Pi's source, at the commit above:

- **`lorezzed` and `rerezzed`** begin each round with `sleep -t`. In Sonic Pi a `sleep` of less than nothing puts the
  thread's time back (`sleep` in `lang/core.rb`), and what follows sounds at that time. So does the language here, but for
  the first round: its sound is asked for before the set begins, and the language gives nothing before that.
- **`sonic_dreams`** shuffles the letters of a word, given as a string and as a symbol. Sonic Pi can (`shuffle`
  of `String` and `Symbol` in its `core.rb`); the older program says `undefined method 'to_a'`, and two of its loops
  stop. Its first 57 seconds are the same in both.
- **`filtered_dnb`, `idm_breakbeat` and `compus_beats`** take their tempo from the length of a sample (`use_sample_bpm`). The older
  program knows a length to five places, and the language as the file has it, as Sonic Pi does.
- **`square_skit`** plays in `density 2`. In Sonic Pi that is twice the tempo, for the times of a sound as for a `sleep` (`__get_spider_sleep_mul` in
  `runtime.rb`); in the older program only a `sleep` was shorter.
- **`dark_neon`** gives a sample `window_size:` and `time_dis:`, which Sonic Pi's players have (`synthinfo.rb`). The older
  program leaves them out, and says nothing.
- **`acid`** plays `:prophet`, whose design has an attack of 0.01 (`retro.clj`, `synthinfo.rb`). The older program's own list
  of what a synth has by default is without it.
- **`cloud_beat`** gives a sample `sustain:` and `release:`. In Sonic Pi a sample's are seconds at any tempo: they are not in the list of what
  goes by it (`synthinfo.rb`, which `language/tempo.rb` reads). In the older program they were beats.
- **`ambient`** asks for the names of one group of samples, `ambi`. Sonic Pi gives the group's names in the order of the
  alphabet (`sample_names` in `lang/sound.rb`), as the language does; the older program does not look at the group. The 81 picks
  were also worked out apart from both programs, from Sonic Pi's `rand-stream.wav` and its rules, and are the language's.

### What the language cannot say

It answers with susynth's events (`lang.Event`), and these columns of the older lists are not in them. They are taken out of
both sides, so nothing is known of them from this:

- `control` (`c`): that a sound is changed while it plays, and to what;
- `with_fx` (`f`, `fc`), `id`, `bus` and `parent`: which effects there are, and which sound goes through which;
- `thr+`, `thr-`, `cue`, `ran` and the run;
- what the set gave for an option where the program works out another value (`o_cutoff` beside `cutoff`): the value it
  worked out is compared;
- when a thing is printed or a mistake is made. The older lists have no time for these: what is printed is compared in its order, up
  to the last sound.

The loop is not in the checksum. The language names those the set names in so many words, and the command holds each of
their sounds to be of the same loop; a sound of any other thread it gives to the part that started it. What each side
warns of by itself is left out as well. Of what an event says besides, the level and the length are held to be what the
options make.

A time is compared to a millionth of a second, any other number to five places.

## The language here, against Sonic Pi itself

The page of the 34 examples ([`EXAMPLES-HERE.md`](EXAMPLES-HERE.md)) does not go by the older program. Its sets are those of Sonic Pi 5.1.0 (`68a38d0`), and
`against/sonicpi.rb` plays them with that Sonic Pi's own language, with its sound server stood in for. What it asks for in two minutes is held to what the language here gives:
every note, sample and effect with all of its options, what it goes through, every `control`, and what is printed. What still differs there, and why:

| What differs | Where | Why |
| --- | --- | --- |
| `release` of samples | `cloud_beat`, `dark_neon`, `acid`, `idm_breakbeat`, `shufflit` | Sonic Pi has a sample's times in seconds, and the language here has them in beats. It is mended in #85, and the page is to be written again with it |
| the options of all 40 notes | `ocean` | the set names `amp:` twice, with a random number each. The Ruby 3.3 that ran Sonic Pi's language works out the one that is not used after the next option's, and Ruby 4.0, which is in `reader.wasm`, in the order they are written. So each option has its neighbour's number. The notes are at the same times |
| the first note, and two effects round it | `lorezzed` | it goes back 48 ms before anything has played (`sleep -t`). Nothing sounds before a set begins here: the note comes at its start |
| when 59 effects open | `lorezzed` | its compressor opens after what plays into it, by those 48 ms. In Sonic Pi they are lost; here the compressor opens as much sooner, and they are heard |

## Whose they are

The script is this repository's, GPL-3.0. The tables of random numbers are Sonic Pi's: they are fetched for the
comparison, and none is kept here. `THIRD-PARTY.md` has what Sonic Pi's page says of the examples,
and `EXAMPLES.md` who coded each.
