# The 34 examples here

Each of the examples that come with Sonic Pi, as this module plays it: two minutes, with Sonic Pi's tables of random numbers put in. Written by
`go run ./against examples -write`, not by hand; the notes are from `language.tsv` (`go run ./older language`).

- **Notes** are against the older program, susynth-sonicpi 1.4.1: the same to a millionth of a second, or what differs, and who is right ([README.md](README.md)).
- **Sound** is against Sonic Pi's own compiled synths, sample players and effects (at `68a38d0`), given the same notes, effects and changes and played
  by SuperCollider: how much louder or softer ours is as a whole, and in the third of an octave where it differs most, of those no more than 30 dB under the
  loudest. What the module leaves out is left out of both. Noise is another each time, and moves a band by some tenths of a dB, and
  the lowest by more. Sonic Pi has a `control` come 5 ms after its time, and this module at its time: `fm_noise` hears that. The mixers after them are measured apart (`go run ./against mixer`), and the limiter is not in it.
- **Left out, and what is said:** the synths and samples with no clear licence that the set asks for. Those are silent, nothing plays in their place, and
  susynth says so at the line, in these words.

To make it again: SuperCollider's scsynth 3.13 with its plug-ins (see `against/main.go` for the two that were built again), a checkout of Sonic Pi, and

```sh
go run ./language/build -o reader.wasm
go run ./samples -o samples.zip
go run ./against -sonicpi SONIC-PI -compiled SONIC-PI/etc/synthdefs/compiled -reader reader.wasm -archive samples.zip examples
```

| Example | Notes | Sound | Left out, and what is said |
| --- | --- | --- | --- |
| `algomancer/blockgame` | the same | 0.0 dB | line 101: the synth :tech_saws isn't in this module; it is silent |
| `algomancer/cloud_beat` | the same | 0.0 dB; +0.1 dB at 25 Hz | line 91: the synth :blade isn't in this module; it is silent |
| `algomancer/sonic_dreams` | [differ](README.md#the-language-here-against-those-notes) | -0.1 dB; -0.7 dB at 25 Hz | line 28: the sample :bd_haus isn't in this module; it is silent |
| `apprentice/haunted` | the same | 0.0 dB | nothing |
| `illusionist/ambient_experiment` | the same | +0.2 dB; +0.5 dB at 315 Hz | nothing |
| `illusionist/chord_inversions` | the same | 0.0 dB | nothing |
| `illusionist/filtered_dnb` | the same | 0.0 dB | line 6: the sample :loop_amen isn't in this module; it is silent |
| `illusionist/fm_noise` | the same | +0.1 dB; -1.4 dB at 1260 Hz | nothing |
| `illusionist/jungle` | the same | **silent**: all that it plays is left out | line 11: the sample :loop_amen isn't in this module; it is silent |
| `illusionist/ocean` | the same | 0.0 dB; -0.3 dB at 62 Hz | nothing |
| `illusionist/reich_phase` | the same | 0.0 dB | nothing |
| `incubation/crushed` | the same | +0.1 dB; +0.1 dB at 31 Hz. It has `:bitcrusher`, whose sums are our own | nothing |
| `incubation/dark_neon` | [differ](README.md#the-language-here-against-those-notes) | 0.0 dB. It has `:bitcrusher`, whose sums are our own | line 10: the synth :blade isn't in this module; it is silent<br>line 4: the sample :bd_haus isn't in this module; it is silent |
| `incubation/mod_303_phade` | the same | 0.0 dB | nothing |
| `incubation/orchard_improv` | the same | 0.0 dB | nothing |
| `incubation/syncer` | the same | 0.0 dB | nothing |
| `magician/acid` | [differ](README.md#the-language-here-against-those-notes) | 0.0 dB | nothing |
| `magician/ambient` | [differ](README.md#the-language-here-against-those-notes) | 0.0 dB | nothing |
| `magician/compus_beats` | the same | 0.0 dB | line 6: the sample :loop_compus isn't in this module; it is silent |
| `magician/echo_drama` | the same | 0.0 dB | nothing |
| `magician/idm_breakbeat` | the same | 0.0 dB | line 8: the sample :loop_amen isn't in this module; it is silent |
| `magician/tron_bike` | the same | 0.0 dB | nothing |
| `magician/wob_rhyth` | the same | 0.0 dB | nothing |
| `sorcerer/bach` | the same | 0.0 dB | nothing |
| `sorcerer/driving_pulse` | the same | 0.0 dB | nothing |
| `sorcerer/lorezzed` | [differ](README.md#the-language-here-against-those-notes) | 0.0 dB; +0.6 dB at 250 Hz | line 50: the sample :bd_haus isn't in this module; it is silent |
| `sorcerer/monday_blues` | the same | 0.0 dB | nothing |
| `sorcerer/rerezzed` | [differ](README.md#the-language-here-against-those-notes) | +0.1 dB; +0.3 dB at 39 Hz. It has `:bitcrusher`, whose sums are our own | line 25: the sample :bd_haus isn't in this module; it is silent |
| `sorcerer/square_skit` | the same | 0.0 dB | line 25: the sample :bd_haus isn't in this module; it is silent |
| `wizard/blimp_zones` | the same | 0.0 dB; -0.2 dB at 25 Hz | line 30: the sample :bd_haus isn't in this module; it is silent |
| `wizard/blip_rhythm` | the same | 0.0 dB | nothing |
| `wizard/shufflit` | the same | 0.0 dB | nothing |
| `wizard/tilburg_2` | the same | 0.0 dB; -0.1 dB at 50 Hz | line 31: the sample :bd_haus isn't in this module; it is silent |
| `wizard/time_machine` | the same | 0.0 dB | line 22: the sample :bd_haus isn't in this module; it is silent |
