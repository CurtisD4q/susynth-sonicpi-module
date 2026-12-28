# What the older program plays

What [`susynth-sonicpi`](https://github.com/CurtisD4q/susynth-sonicpi) 1.4.1 plays for the 34
examples that come with Sonic Pi, written down before any of it moves here. Sonic Pi as a language
in this module is compared with it. Nothing in this folder is in the module that is given out.

| File | What it is |
| --- | --- |
| `notes.tsv` | for each example, a SHA-256 of the list of its notes: 120 seconds of when, which synth or sample, its pitch and options |
| `sound.tsv` | for each, a SHA-256 of its sound: a WAV file of the same 120 seconds, 48 kHz, stereo, 24 bits |
| `levels.tsv` | for each, a SHA-256 of the list of its levels: how loud each second is, left and right, to a hundredth of a dB |
| [`EXAMPLES.md`](EXAMPLES.md) | which examples have random numbers, with_fx, options that slide, and samples |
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
go run ./older make                     # writes this folder's checksums anew
go run ./older voices                   # holds this module's synths against the older program's: 3 minutes
```

The folder after `-work` is a new or empty one, and has to be outside this repository. The check says which
examples differ, and whether in the notes, the sound or how loud it is. It cannot say which note: for that,
write the lists out and compare them by hand (`diff`) with those the language here gives.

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

`voices/` has the synths' code, which came from the older program. `go run ./older voices` checks that nothing was lost
on the way:

- The older program's own code plays 40 notes of each synth, with options and control changes. The sums of what comes of
  it are in `voices/testdata/sound.txt`, and the module's own test holds the synths here to them.
- The older program is built again with a change (`into/`, and `handOver` in `voices.go`): where this module has a synth,
  it plays the note. All 34 examples must still have the sound that is in `sound.tsv`. What the module does not have
  is played as before.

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

## Where the older program is not right

It is written down as it plays, and it is not Sonic Pi. Two things were seen, by reading the
example, the older program and Sonic Pi at the commit above. The language here should do as
Sonic Pi does, and will then differ from these files in just these two examples:

- **`algomancer/sonic_dreams`: two of its loops stop,** after 57 and 97 seconds. It shuffles the letters
  of a word, given as a string and as a symbol. Sonic Pi can (`shuffle` of `String` and `Symbol` in its
  `core.rb`); the older program says `undefined method 'to_a'`. Its first 57 seconds can be compared.
- **`magician/ambient`: it plays samples of every kind.** It asks for the names of one group of samples,
  `ambi`, and the older program's `sample_names` does not look at the group. Of the 82 samples it plays 5
  are in it. When each sounds, its pan and its cutoff should be the same, and which it is will not be.

So for these two the lists have to be compared by hand: their checksums will not agree.

## Whose they are

The script is this repository's, GPL-3.0. `THIRD-PARTY.md` has what Sonic Pi's page says of the examples,
and `EXAMPLES.md` who coded each.
