# The 34 examples here

Each of the examples that come with Sonic Pi, as this module plays it: two minutes, with Sonic Pi's tables of random numbers put in. Written by
`go run ./against examples -write`, not by hand. Every column is of one set of files: the examples, the language, the designs and the samples of Sonic Pi 5.1.0, at `68a38d0`.

- **Notes** are against Sonic Pi's own language, which `against/sonicpi.rb` runs with its server stood in for: each note, sample and effect with all of its options,
  each `control`, and what is printed. A time is the same within 1.2 ms, and any other number within one part in 10,000 (or 0.0002). What differs is counted, and
  [README.md](README.md#the-language-here-against-sonic-pi-itself) says why.
- **Sound** is against Sonic Pi's own compiled synths, sample players and effects, given the notes, effects and changes of the language here and played
  by SuperCollider: how much louder or softer ours is as a whole, and in the third of an octave where it differs most, of those no more than 30 dB under the
  loudest. What the module leaves out is left out of both. Noise is another each time, and moves a band by some tenths of a dB, and
  the lowest by more. The mixers after them are measured apart (`go run ./against mixer`), and the limiter is not in it.
- **Left out, and what is said:** the synths and samples with no clear licence that the set asks for. Those are silent, nothing plays in their place, and
  susynth says so at the line, in these words.

To make it again: SuperCollider's scsynth 3.13 with its plug-ins (see `against/main.go` for the two that were built again), Ruby 3.3, a checkout of Sonic Pi at `68a38d0`, and

```sh
go run ./language/build -o reader.wasm
go run ./samples -o samples.zip
go run ./against -sonicpi SONIC-PI -compiled SONIC-PI/etc/synthdefs/compiled -reader reader.wasm -archive samples.zip examples -write
```

| Example | Notes | Sound | Left out, and what is said |
| --- | --- | --- | --- |
| `algomancer/blockgame` | the same, all 2673 | 0.0 dB | line 101: the synth :tech_saws isn't in this module; it is silent |
| `algomancer/cloud_beat` | of 3119, [differ](README.md#the-language-here-against-sonic-pi-itself): 105 × sample is not here at its time | 0.0 dB | line 91: the synth :blade isn't in this module; it is silent |
| `algomancer/sonic_dreams` | the same, all 419 | -0.1 dB; -0.8 dB at 25 Hz | line 28: the sample :bd_haus isn't in this module; it is silent |
| `apprentice/haunted` | the same, all 124 | 0.0 dB | nothing |
| `illusionist/ambient_experiment` | the same, all 39 | +0.1 dB; -0.3 dB at 1000 Hz | nothing |
| `illusionist/chord_inversions` | the same, all 72 | 0.0 dB | nothing |
| `illusionist/filtered_dnb` | of 180, [differ](README.md#the-language-here-against-sonic-pi-itself): 60 × sample: rate | 0.0 dB | line 6: the sample :loop_amen isn't in this module; it is silent |
| `illusionist/fm_noise` | the same, all 200 | 0.0 dB | nothing |
| `illusionist/jungle` | of 204, [differ](README.md#the-language-here-against-sonic-pi-itself): 200 × sample: rate | **silent**: all that it plays is left out | line 11: the sample :loop_amen isn't in this module; it is silent |
| `illusionist/ocean` | of 81, [differ](README.md#the-language-here-against-sonic-pi-itself): 40 × note: attack, cutoff, cutoff_slide, pan, release, sustain | 0.0 dB; +0.4 dB at 62 Hz | nothing |
| `illusionist/reich_phase` | the same, all 807 | 0.0 dB | nothing |
| `incubation/crushed` | the same, all 121 | +0.1 dB; +0.2 dB at 39 Hz. It has `:bitcrusher`, whose sums are our own | nothing |
| `incubation/dark_neon` | the same, all 390 | 0.0 dB. It has `:bitcrusher`, whose sums are our own | line 10: the synth :blade isn't in this module; it is silent<br>line 4: the sample :bd_haus isn't in this module; it is silent |
| `incubation/mod_303_phade` | the same, all 3 | 0.0 dB | nothing |
| `incubation/orchard_improv` | the same, all 790 | 0.0 dB | nothing |
| `incubation/syncer` | the same, all 238 | 0.0 dB | nothing |
| `magician/acid` | the same, all 1577 | 0.0 dB | nothing |
| `magician/ambient` | the same, all 163 | 0.0 dB | nothing |
| `magician/compus_beats` | of 1215, [differ](README.md#the-language-here-against-sonic-pi-itself): 956 × note is not here at its time; 254 × sample is not here at its time; 144 × note is only here; 40 × sample is only here; 2 × note: mod_phase, release; 1 × note: amp, cutoff, mod_phase, release; 1 × note: mod_phase, mod_range, pulse_width, release | 0.0 dB | line 6: the sample :loop_compus isn't in this module; it is silent |
| `magician/echo_drama` | the same, all 196 | 0.0 dB | nothing |
| `magician/idm_breakbeat` | of 683, [differ](README.md#the-language-here-against-sonic-pi-itself): 675 × sample is not here at its time; 359 × sample is only here; 2 × sample: start | 0.0 dB | line 8: the sample :loop_amen isn't in this module; it is silent |
| `magician/tron_bike` | the same, all 60 | 0.0 dB | nothing |
| `magician/wob_rhyth` | the same, all 609 | 0.0 dB | nothing |
| `sorcerer/bach` | the same, all 406 | 0.0 dB | nothing |
| `sorcerer/driving_pulse` | the same, all 720 | 0.0 dB | nothing |
| `sorcerer/lorezzed` | of 2041, [differ](README.md#the-language-here-against-sonic-pi-itself): 100 × sample: rate; 59 × fx: when; 1 × note is not here at its time; 1 × note is only here | 0.0 dB | line 50: the sample :bd_haus isn't in this module; it is silent |
| `sorcerer/monday_blues` | the same, all 831 | 0.0 dB | nothing |
| `sorcerer/rerezzed` | of 1349, [differ](README.md#the-language-here-against-sonic-pi-itself): 120 × sample: rate | +0.1 dB; +0.1 dB at 25 Hz. It has `:bitcrusher`, whose sums are our own | line 25: the sample :bd_haus isn't in this module; it is silent |
| `sorcerer/square_skit` | the same, all 794 | 0.0 dB; +0.1 dB at 250 Hz | line 25: the sample :bd_haus isn't in this module; it is silent |
| `wizard/blimp_zones` | the same, all 1043 | 0.0 dB; +0.1 dB at 1260 Hz | line 30: the sample :bd_haus isn't in this module; it is silent |
| `wizard/blip_rhythm` | the same, all 483 | 0.0 dB | nothing |
| `wizard/shufflit` | the same, all 1148 | 0.0 dB | nothing |
| `wizard/tilburg_2` | of 1366, [differ](README.md#the-language-here-against-sonic-pi-itself): 120 × sample: rate | 0.0 dB; -0.1 dB at 25 Hz | line 31: the sample :bd_haus isn't in this module; it is silent |
| `wizard/time_machine` | the same, all 2190 | 0.0 dB | line 22: the sample :bd_haus isn't in this module; it is silent |
