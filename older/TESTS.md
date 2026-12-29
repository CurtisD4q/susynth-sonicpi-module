# What became of the older program's tests

Written by `go run ./older tests -write`, not by hand; `go run ./older tests` makes it again and says what is not as here. The tests are
those of `susynth-sonicpi` 1.4.1, 445 of them, read at the commit that [README.md](README.md) names.

| | How many |
| --- | --- |
| **asked again** of the language here, with the sets they have there | 42, of which 34 pass |
| **held** by a test of this module | 40 |
| **otherwise** here, on purpose: this module goes by Sonic Pi, and the older program did not | 28 |
| **not here**: what they ask for is not in this module | 22 |
| **susynth's**: what it does with a set in any language, and has its own tests of | 305 |
| **no meaning** here: of how the older program was made inside | 8 |

## Asked again

Each has a new copy of the language, in the sandbox the helper runs it in, with Sonic Pi's tables of random numbers put in. What is
to come of it is what the older test wants, in this module's words for it. A set that names no tempo is given the 60 beats a minute that the older program
begins at; the language here begins at 120, as Sonic Pi does now.

| Test | What it holds | Passes |
| --- | --- | --- |
| `rubyvm/vm_test.go:TestLiveLoopsAndSync` | two loops, one that waits for the other; `use_bpm`, `ring`, `tick`. One that asks at the very time of a cue waits for the next, as in Sonic Pi; in the older program it heard that one | yes |
| `rubyvm/vm_test.go:TestErrorsHaveLines` | a mistake is said with its line: a word there is not, a loop with no `sleep`, a missing `end`, a sample there is not | yes |
| `rubyvm/vm_test.go:TestRubyFeatures` | `define`, blocks, hashes, `chord`, `scale`, `spread`, one `with_fx` in another | yes |
| `rubyvm/vm_test.go:TestStuckLoopStopsOnlyItself` | a loop that never sleeps, four ways, stops itself and no other | yes |
| `rubyvm/vm_test.go:TestKillOneLoop` | one loop is stopped, and the other plays on | yes |
| `rubyvm/vm_test.go:TestBlockRunKeepsTopLevelTempo` | a loop that is changed keeps the tempo of the top of the set | yes |
| `rubyvm/vm_test.go:TestSonicPiCompat` | a synth and a sample there are not are said, and some thirty of Sonic Pi's words run: `time_warp`, a `sleep` below 0, `density`, `comment`, `octs`, `ramp`… A `use_synth :beep` is put in after the first note: a synth there is not is silent here, and was `:beep` there | **no**: all of it but one: a `sleep` of half a beat below 0, as here, goes back further than the quarter of a second there is for it, and its note plays a quarter of a second late, which is said |
| `rubyvm/vm_test.go:TestControlEvents` | `control`, with a slide, twice on one note, and `kill`. Each comes 5 ms after the one before, as in Sonic Pi | yes |
| `rubyvm/vm_test.go:TestSampleOptionsEvents` | `beat_stretch:`, `slice:`, `start:`, `lpf:`, `sample_duration`, `use_sample_bpm`. The fades of a sample are in seconds at any tempo, as in Sonic Pi | yes |
| `rubyvm/vm_test.go:TestModEffects` | an effect in another, `control` of an effect, `:record` that does nothing and is said | yes |
| `rubyvm/vm_test.go:TestSonicPiChordsAndScales` | chords and scales by Sonic Pi's names, 85 and 157 of them: the three more that the older program lists are its own | yes |
| `rubyvm/vm_test.go:TestSynthOptionsAndPlayers` | options of `:dsaw`, `:fm`, `:mod_saw`; `:mono_player` plays a sample; `:level`; `on` | yes |
| `rubyvm/vm_test.go:TestMIDICalls` | `midi`, `midi_cc` and the others send | **no**: MIDI is not sent; it is said, at its line, once |
| `rubyvm/vm_test.go:TestStdlibStandIns` | `Set`, `json`, `stringio`, `csv`, `securerandom`, `ostruct`; `socket` is not there | yes |
| `rubyvm/vm_test.go:TestPitchShiftEvents` | `pitch:` of a sample is its player's, and `with_fx :pitch_shift` an effect | yes |
| `rubyvm/vm_test.go:TestInvertChordAndSettings` | `invert_chord`, `use_timing_warnings` | yes |
| `rubyvm/vm_test.go:TestRandomMatchesSonicPi` | `rand`, `pick`, `use_random_source` give the numbers in Sonic Pi's own pages; `spread` | yes |
| `rubyvm/vm_test.go:TestOSCSend` | `osc`, `osc_send` send | **no**: OSC is not sent; it is said, at its line, once |
| `rubyvm/vm_test.go:TestExternalCues` | a cue from outside wakes what waits for it, by its name or a pattern, with its values; `get` | yes |
| `rubyvm/vm_test.go:TestSoundIn` | `:sound_in` and `live_audio` play what comes in | **no**: live input is not here; each is said, at its line |
| `rubyvm/vm_test.go:TestPitchStretch` | `pitch_stretch:` changes the speed, and the pitch back | yes |
| `rubyvm/vm_test.go:TestSong` | `song` and `section`: the sections in order, and the loops that end with one | yes |
| `rubyvm/vm_test.go:TestGotoSection` | `goto_section`: at the end of the section or the next bar, and held | yes |
| `rubyvm/vm_test.go:TestALoopCanRescueAsOftenAsItLikes` | 2,000 mistakes that a loop catches | yes |
| `rubyvm/block_test.go:TestLiveLoopNamesIgnoreComments` | the names of the loops in a set, and not those in a comment or a text | yes |
| `rubyvm/review_test.go:TestBadRunCodeRunsOnce` | `run_code` with a mistake in it: said once, and what was before it plays once | yes |
| `rubyvm/review_test.go:TestUnarmedRunCodeIsGuarded` | a loop without end in `run_code` that is hidden from the reader stops itself alone | yes |
| `rubyvm/snapshot_test.go:TestMemoryHogStopsOnlyItself` | a loop that takes all the memory stops, and the other plays on | yes |
| `live/swap_test.go:TestSwapIsHeardInPlace` | a loop that is changed. The test has two ways: at once, in the middle of its round, and as in Sonic Pi, from the next round on. The second is asked; there is no other here | yes |
| `live/swap_test.go:TestFailingChangeKeepsTheOldVersion` | a change with a mistake in it gives way to the version that played: for that very round where nothing of the new has sounded, and from the next where something has | yes |
| `live/swap_test.go:TestSwapKeepsTicksAndSyncs` | a loop that is changed keeps its `tick`, and what it waits for | yes |
| `live/swap_test.go:TestQuickChangesInARow` | three changes at one moment: the last one plays, from the next round on | yes |
| `live/live_test.go:TestRubyPassesFilterAndEffectSettings` | `res:` of a note, and the options of `:rlpf`, `:rhpf`, `:reverb`, `:ping_pong` and `:echo` | yes |
| `live/live_test.go:TestRubyScalesPortedSynthTimeByTempo` | an envelope of `:tb303` goes by the tempo | yes |
| `live/live_test.go:TestRubyPassesEnvelopes` | the levels of an envelope, and the filter's envelope of `:tb303` | yes |
| `live/live_test.go:TestRubyPassesDynamics` | `:compressor` and `:eq`; there is no `:chorus`, and its block plays without | yes |
| `live/midiin_test.go` | a key that is struck wakes what waits for it, with its note | yes |
| `live/capture_test.go:TestStretchMode` | `stretch_mode:` plays a sample stretched, as `:tones` or `:beats` | **no**: that sample is silent, and it is said; `pitch_stretch:` alone is here, as Sonic Pi does it |
| `live/capture_test.go:TestBusAndSend` | `bus` and `send`, words of the older program's own | **no**: `bus` ends the set with "undefined method '__fx_emit'", a fault that is mended in #72. A comment does it in any language: `# bus hall reverb`, `# drums sends 0.3 to hall` |
| `live/capture_test.go:TestSidechain` | `sidechain:` has a `:compressor` listen to another loop, a word of the older program's own | **no**: the compressor listens to what is in it, and it is said. A comment does it in any language: `# pad through compressor sidechain kick` |
| `live/capture_test.go:TestSFZFromCode` | `use_synth :sfz` plays an instrument from its file | **no**: the note is given for a synth `sfz`, without its file; it is silent, and nothing is said of it, a fault that is mended in #72. A comment has a loop play one: `# keys plays sfz piano` |
| `live/seq_live_test.go:TestRunAgainKeepsNothingBehind` | a set of five loops that is run 100 times leaves nothing of the loops before behind | yes |

## Held by a test of this module

| Test | How many | What holds it here |
| --- | --- | --- |
| `rubyvm/memory_test.go` | 2 | Ruby's memory stays where it is as it grows (`language/shut/grow_unix.go`): `TestWhatDoesNotEndIsStopped` takes all of it. Zeros are not given back here |
| `rubyvm/snapshot_test.go:TestStuckRubyRestartsQuickly` | 1 | a Ruby that is stuck where it cannot be stopped: `TestASetThatDoesNotEndInTheHelper` |
| `live/live_test.go:TestStuckLoopLeavesTheOthersRunning` | 1 | the same as `TestStuckLoopStopsOnlyItself`, by its sound: `TestWhatRunsOnIsStopped` |
| `live/live_test.go:TestRenderSonicPiCode` | 1 | a set through to its sound: `TestTheNotesOfASetAreSounded` |
| `synth/autotune_test.go` | 1 | `TestAutotuner`, `TestThePitchOfAHumIsFollowed` |
| `synth/builtin_test.go:TestBuiltinSamples` | 1 | `TestEverySampleHasItsEntry`, `TestTheArchiveIsHeldToTheTable`: 195 samples, where the older program had every one |
| `synth/builtin_test.go:TestSampleOptions` | 1 | `TestASampleIsPlayedAsInSonicPi` |
| `synth/catalogue_test.go` | 1 | `TestEverySynthHasItsEntry`, `TestWhatASynthHasOfItsOwn` |
| `synth/control_test.go` | 2 | `TestAnOptionSlidesAsInSonicPi`, `TestANoteIsChanged` |
| `synth/ensure_test.go` | 1 | reading a sample holds nothing up: the voices' helper reads them before they are played, `TestASample` |
| `synth/envelope_test.go` | 4 | `TestANoteWithNoAttack`, `TestAPlainNoteHasTheLanguagesOptions`, `TestEverySynthIsAsLoudAsSonicPis`. A note with no `attack:` is up in two control blocks and not faded in, as in Sonic Pi |
| `synth/fxdsp_test.go` | 3 | the tests of the same names in `effects/` |
| `synth/golden_test.go` | 1 | `TestTheSoundOfEverySynthIsAsItWas`, of this module's own synths. The older program's drums are not here |
| `synth/honest_test.go:TestHighQualityPitchShift` | 1 | the test of the same name in `effects/`: `quality: 1` has to be asked for |
| `synth/mods_test.go` | 1 | `TestPitchShift`, `TestASampleIsPlayedAsInSonicPi` |
| `synth/native_test.go` | 6 | `TestEverySynthIsAsLoudAsSonicPis`, `TestAnOptionSlidesAsInSonicPi`, `TestPinkNoise` |
| `synth/synth_test.go:TestAllVoicesSound` | 1 | `TestTheSoundOfEverySynthIsAsItWas`: none is silent |
| `synth/synth_test.go:TestFiltersChangeTheSound` | 1 | `TestASampleIsPlayedAsInSonicPi`, `TestAnOptionSlidesAsInSonicPi` |
| `synth/tier1_test.go` | 1 | `TestALoudVoiceIsNotCut` |
| `synth/tones_test.go` | 4 | `TestEverySynthIsAsLoudAsSonicPis`, `TestAnOptionSlidesAsInSonicPi`, `TestASampleIsPlayedAsInSonicPi` |
| `engine/fxunit_test.go` | 5 | `TestAnEffectHasWhatIsRoundItInSonicPi`, `TestAnEffectIsChanged`, `TestASetNamesTheEffects` |

## Otherwise here, on purpose

| Test | How many | What is so here |
| --- | --- | --- |
| `live/house_test.go` | 1 | every synth was brought to one loudness. Each is as loud as in Sonic Pi now: `TestEverySynthIsAsLoudAsSonicPis` |
| `live/pitchshift_test.go` | 1 | a render had another pitch shift than what is live. Both are Sonic Pi's now: `TestOurPitchShiftHasToBeAskedFor` |
| `synth/adaa_test.go` | 2 | the shapers were kept from folding back. They are Sonic Pi's sums and no more: `TestTheShapersAreTheirSums` |
| `synth/alias_test.go` | 6 | `:saw`, `:fm`, `:chiplead` and the effects that saturate were kept from folding back. They fold back as much as Sonic Pi's do, as SuperCollider's own waves are what they are made of: `TestEverySynthIsAsLoudAsSonicPis`, `go run ./against synths` |
| `synth/oversample_test.go` | 1 | nothing is worked out at twice the rate: Sonic Pi does not either |
| `synth/dc_test.go` | 1 | no synth leant to one side. Some do in Sonic Pi, and so here; its mixer, which each part goes through, takes that out: `TestAPartGoesThroughTheMixers` |
| `synth/envelope_test.go:TestEnvelopeCurvesItsFades` | 1 | a fade was bent. It is a straight line unless `env_curve:` says otherwise, as in Sonic Pi |
| `synth/filter_test.go` | 4 | a filter of the program's own, 24 dB an octave, on every synth. Each has the filter of its own design now: `go run ./against synths`, `TestAPlainSynthsCutoffIs100`, `TestAnOptionSlidesAsInSonicPi` |
| `synth/honest_test.go` | 3 | `:whammy`, `:ring_mod` and `:pitch_shift` did what their names say. They do what Sonic Pi's do: `TestWhammyIsAsInSonicPi`, `TestRingModIsAsInSonicPi`, `TestPitchShift` |
| `synth/playback_test.go` | 5 | a sample was played cleaner than Sonic Pi plays it, at any speed. It is played as there, with four points and no filter before it: `TestASampleIsPlayedAsInSonicPi` |
| `synth/tier1_test.go:TestPluckIsInTune` | 1 | `:pluck` was tuned to a fraction of a sample. Its string is as long as in Sonic Pi, and it is as flat as there: 8 cents at C5, 31 at C7 |
| `synth/tier1_test.go:TestChipbassAtAnyPitch` | 1 | `:chipbass` was held to be in tune at any pitch, and not to fold back. No test here asks that of it; what its sum is, and where it is not Sonic Pi's, is in `voices/THIRD-PARTY.md` |
| `synth/tune_test.go` | 1 | every synth was held to within a cent. Each is as much in tune as Sonic Pi's own here, which for `:pluck` is not so near, and no test holds the pitch by itself: `go run ./against synths` lays each over Sonic Pi's, frame for frame |

## Not here

| Test | How many | What there is |
| --- | --- | --- |
| `rubyvm/block_test.go` | 5 | which lines are run where the cursor is. A set is run whole |
| `live/plugin_test.go` | 9 | `use_plugin` and the other words for CLAP and VST3 plug-ins, the older program's own. A comment does it in any language: `# lead plays Surge XT` |
| `synth/fxdsp_test.go:TestRecordFillsABufferThatSamplePlays` | 1 | `with_fx :record`. What is in it plays, and it is said |
| `synth/native_test.go:TestSC808Drums` | 1 | the `:sc808_` drums: "the original carries no formal licence text" (`voices/THIRD-PARTY.md`). They are silent, and it is said |
| `synth/stretch_test.go` | 3 | `stretch_mode:`: that sample is silent, and it is said |
| `synth/tier1_test.go:TestHooverHasNoDC` | 1 | `:hoover`, which states no licence (`voices/THIRD-PARTY.md`). It is silent, and it is said |
| `synth/tones_test.go:TestNewDrums` | 1 | the program's own drums, which it had for the samples of no licence. Those are silent here, and it is said |
| `synth/tones_test.go:TestDrumsFollowTheNote` | 1 | the same drums |

## susynth's

| Test | How many | What they are of |
| --- | --- | --- |
| `live/swap_test.go:TestDecksKeepTheirLoopsApart` | 1 | two sets beside each other, as one is mixed into the other: susynth gives each a copy of the language of its own |
| `live/live_test.go` | 3 | how a note is handed on, and when a change is heard: on the next bar, or the next beat |
| `live/osc_test.go` | 1 | what comes in by OSC, to a set: the language's half of it is `TestExternalCues`, above. What goes out is not here |
| `live/capture_test.go:TestSectionKeys` | 1 | keys that send a `song` to a section. `goto_section` in a set is `TestGotoSection`, above; there are no such keys here |
| `live/capture_test.go` | 4 | moves that are played and written down, live input that is recorded, what is told without playing |
| `live/link_test.go` | 3 | keeping time with other programs (Ableton Link) |
| `live/seq_live_test.go` | 5 | how far ahead a set is asked, when a change lands, how one set is mixed into another. That a set that is run again and again keeps nothing behind is held below |
| `synth/lazy_test.go` | 1 | a folder of a person's own samples: susynth reads and plays those |
| `synth/sfz_test.go` | 2 | instruments in SFZ files: a comment has a loop play one (`# keys plays sfz piano`) |
| `synth/sounds_test.go` | 3 | the formats of a person's own samples |
| `synth/synth_test.go` | 2 | the folder of a person's own samples, and reading them |
| `../cmd/` | 7 | the command, its manual page, and playing for a long time |
| `audio/` | 12 | the sound card |
| `audiotest/` | 6 | what a test measures sound with (`kit/audiotest`) |
| `config/` | 1 | the settings |
| `engine/` | 63 | the mixer: tracks, meters, the limiter, stems, plug-ins on a track |
| `fpu/` | 1 | numbers too small to matter (`kit/fpu`) |
| `instruments/` | 3 | instruments that are fetched |
| `journal/` | 3 | what is written down of a run |
| `link/` | 8 | keeping time with other programs |
| `midi/` | 11 | MIDI devices and files |
| `osc/` | 8 | OSC in and out |
| `packs/` | 2 | samples that are fetched |
| `pcm/` | 2 | turning sound into a file's numbers |
| `plughost/` | 22 | CLAP and VST3 plug-ins |
| `plugin/` | 14 | the same |
| `ui/` | 116 | the screen |

## No meaning here

| Test | How many | Why |
| --- | --- | --- |
| `rubyvm/vm_test.go:TestProtocolAndCapabilities` | 1 | the older program's own words between its two halves. `kit/modwire` has the module's, and `TestSonicPiIsALanguage` holds it |
| `rubyvm/vm_test.go:TestMemsetIsReplaced` | 1 | the build does it (`language/build`), and does not go on where it does not find it; what comes of it is held by its SHA-256 |
| `rubyvm/review_test.go:TestCloseLeavesTheSnapshotOnDisk` | 1 | there is no snapshot of Ruby: `reader.wasm` is one, made as it is built |
| `rubyvm/note_text_test.go` | 1 | how the older program wrote a note's line quicker. Its lines are not here |
| `rubyvm/snapshot_test.go` | 4 | there is no snapshot of Ruby: `reader.wasm` is one, made as it is built |
