# What each of the 34 examples asks for

Written by `go run ./older make` from the notes of the first 120 seconds. Not written by hand.

**Random numbers** says what became of the notes when each table of random numbers was read back to
front: *none* (the set asks for none), *nothing* (it asks, and its notes stay as they were), *shades*
(the same sounds at the same times, with another level, pan or cutoff), *pitches* (the same times,
other notes or samples) or *times* (sounds at other times).
**Slides** are the options that glide, and how many times `control` changed a sound that was playing.
**Samples** are named where there are four or fewer.

| Example | Coded by | Sounds | Synths | Samples | with_fx | Slides | Random numbers |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `algomancer/blockgame` | DJ_Dave | 2542 | beep, tech_saws | bd_tek, drum_cymbal_closed, drum_snare_hard, drum_splash_soft | echo, panslicer, reverb | - | pitches |
| `algomancer/cloud_beat` | SonicPit | 1159 | blade, pnoise, sine | sn_dub, vinyl_hiss | distortion, hpf, lpf, reverb | note (154 controls) | pitches |
| `algomancer/sonic_dreams` | Sam Aaron | 227 | beep, bnoise, cnoise, fm, gnoise, mod_saw, noise, tb303 | ambi_lunar_land, bd_haus | echo, reverb | cutoff, pan (7 controls) | times |
| `apprentice/haunted` | Sam Aaron | 124 | - | perc_bell | - | - | times |
| `illusionist/ambient_experiment` | Darin Wilson | 40 | hollow | - | reverb | - | pitches |
| `illusionist/chord_inversions` | Adrian Cheater | 72 | beep | - | - | - | none |
| `illusionist/filtered_dnb` | Sam Aaron | 138 | - | bass_dnb_f, loop_amen | rlpf | cutoff (68 controls) | shades |
| `illusionist/fm_noise` | Sam Aaron | 100 | fm | - | - | - | times |
| `illusionist/jungle` | Sam Aaron | 202 | - | loop_amen | compressor, distortion, lpf, reverb | - | pitches |
| `illusionist/ocean` | Sam Aaron | 40 | bnoise, cnoise, gnoise | - | reverb | cutoff, pan (40 controls) | times |
| `illusionist/reich_phase` | not said | 808 | beep | - | - | - | none |
| `incubation/crushed` | not said | 121 | mod_dsaw, mod_fm | - | bitcrusher | - | pitches |
| `incubation/dark_neon` | Sam Aaron | 303 | blade | bass_trance_c, bd_haus | bitcrusher, reverb, wobble | - | none |
| `incubation/mod_303_phade` | not said | 1 | tb303 | - | reverb, slicer | - | none |
| `incubation/orchard_improv` | not said | 723 | tri | - | reverb | - | times |
| `incubation/syncer` | not said | 242 | mod_saw | drum_heavy_kick | - | - | pitches |
| `magician/acid` | Sam Aaron | 1533 | fm, prophet, tb303 | ambi_lunar_land, drum_bass_hard, elec_cymbal | echo, reverb, slicer | (34 controls) | pitches |
| `magician/ambient` | Sam Aaron | 82 | - | 70 of them | reverb | pan (82 controls) | times |
| `magician/compus_beats` | Sam Aaron | 191 | mod_pulse | bass_voxy_c, loop_compus | - | - | times |
| `magician/echo_drama` | Sam Aaron | 146 | tb303 | - | echo, reverb | - | times |
| `magician/idm_breakbeat` | Sam Aaron | 367 | - | ambi_drone, ambi_lunar_land, drum_heavy_kick, loop_amen | - | - | times |
| `magician/tron_bike` | Sam Aaron | 16 | dsaw | - | reverb, slicer | cutoff, note (16 controls) | pitches |
| `magician/wob_rhyth` | Sam Aaron | 483 | - | ambi_choir, bass_hit_c, drum_heavy_kick | echo, reverb, wobble | - | pitches |
| `sorcerer/bach` | Robin Newman | 406 | beep | - | - | - | none |
| `sorcerer/driving_pulse` | Sam Aaron | 722 | mod_pulse | drum_heavy_kick | - | - | none |
| `sorcerer/lorezzed` | Sam Aaron | 1124 | dsaw, fm, rodeo, square | ambi_lunar_land, bd_haus, loop_industrial | compressor, krush, lpf, reverb | note (400 controls) | times |
| `sorcerer/monday_blues` | Sam Aaron | 759 | mod_saw | drum_heavy_kick, drum_snare_soft | - | - | none |
| `sorcerer/rerezzed` | Sam Aaron | 378 | dsaw | bd_haus, loop_industrial | bitcrusher | note (960 controls) | pitches |
| `sorcerer/square_skit` | Sam Aaron | 753 | square | ambi_piano, bd_haus, loop_mika | slicer | - | shades |
| `wizard/blimp_zones` | Sam Aaron | 1016 | beep, fm, noise | ambi_lunar_land, bd_haus | reverb | - | times |
| `wizard/blip_rhythm` | Sam Aaron | 401 | dsaw, tri | drum_heavy_kick, elec_plip | echo, reverb | - | pitches |
| `wizard/shufflit` | Sam Aaron | 1075 | beep, tb303 | ambi_lunar_land, bd_tek, sn_dub | echo, hpf | - | times |
| `wizard/tilburg_2` | Sam Aaron | 1369 | dsaw, zawa | bd_haus, guit_em9, loop_industrial | reverb | - | pitches |
| `wizard/time_machine` | Sam Aaron | 1234 | beep, pulse, tb303 | bd_haus, loop_garzul | hpf | - | pitches |

| Of the 34 | how many |
| --- | --- |
| play a synth | 28 |
| play a sample | 23 |
| have an effect (with_fx) | 24 |
| have an option that slides | 8 |
| change a sound that is playing (control) | 9 |
| ask for random numbers | 27 |
| and with other tables: nothing, shades, pitches, times | 0, 2, 13, 12 |
| ask for live input, MIDI, a plug-in or an instrument | 0 |

A loop stopped with an error in: `algomancer/sonic_dreams`, line 77 (synths); `algomancer/sonic_dreams`, line 191 (drums).
