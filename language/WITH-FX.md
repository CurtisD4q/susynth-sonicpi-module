# with_fx, control and options that slide: a design

Step 9 of the plan. **Nothing here is built.** It says how an effect in the code goes from the language to this
module's effects, block by block, and what it asks of susynth. It stands on step 8: the voices run in this module's
helper (`voices`), and susynth is given each part's sound (`ahead.Source`).

## What sets ask for

Counted in the first 120 seconds of Sonic Pi's 34 examples (`older/`):

| | |
| --- | --- |
| examples with `with_fx` | 24 |
| effects opened | up to 1,218 in one example (`cloud_beat`): a loop opens a new one each time round |
| effects alive at once, with those that still ring | 22 at the most (`lorezzed`); 4 or fewer in 18 of the 24 |
| `with_fx` in the text, and round a whole loop | 70, and 31 of them. 3 are round more than one loop |
| `control` of a sound, and of an effect | 7 examples, up to 960 times; 2 examples, 34 and 68 times |

So effects are many and short, and most that last are round one loop.

## In short

- **An effect in the code runs in the voices' process, inside the part it is of.** The sound still crosses once for each
  part, whatever is in it. Nothing is added to what susynth does in a block.
- **The language says four things more:** a note's own number, an effect that opens, one that closes, and a change.
- **A slide is an option of a change:** where to, and over how many seconds.
- **susynth hands these on** as it hands on the notes. It makes no sound with them, and shows the effects nowhere yet.

## From the language

New kinds of `lang.Event`, and three fields. All are left out where they are 0, so a language that has none is as it was.

| Kind | Carries |
| --- | --- |
| `note`, as now | `id`: its number (0: nothing will change it). `into`: the effect it plays into (0: none) |
| `effect` | `id`, `into` (the effect round it), its name in `voice`, its options, the part and line that opened it |
| `effect-end` | `id`. Its block is over: no new sound goes into it. It rings on |
| `change` | `id` of a note or an effect, and options. `amp` 0.5 with `amp_slide` 2 goes there in 2 seconds |

- The numbers are the language's and are never used again in a run. The runtime counts them already (`__node_id`) and
  gives all of this to `__event` (`f`, `fc`, `c`), where today it is said not to be heard.
- Times are in seconds from the set's start, and options that are times (`phase`, `decay`, slides) are in seconds, worked out
  with the tempo of the thread that says them.
- Of one moment, the order is that of the events: an effect opens before the note that plays into it.
- `kill` is a change with the option `kill`.
- An effect counts as a note in the bound of 1000 in a second (#48).

`langtest.CheckNotes` is to hold a language to it: every `into` and `id` names something that is open or began before; an effect
closes once; and all of it is the same however it is asked for.

## Through susynth

1. `internal/modhost` checks the new events as it does notes: names plain, numbers finite, at most 200 options.
2. `internal/ahead` hands them to the source (`Give`) with the notes, in their order. **A note that comes late is left out.
   An effect that opens or ends, and a change, never is:** late, it is taken at once. Else a note would play into nothing.
3. A new start (a hang, `^G`, another set) forgets all, as `Restart` does for notes.
4. The roll, MIDI and the note pages leave the new kinds alone. An old susynth leaves out kinds it does not know: it
   plays the notes dry, as today.

## Round more than one loop

```ruby
with_fx :reverb do
  live_loop(:a) { ... }
  live_loop(:b) { ... }
end
```

Sonic Pi has one reverb here. susynth has a track, a fader and a stem for each loop, so **each part has an effect of
its own**, made when its first sound plays into it, with the same options from the same moment, and a change goes to each.

- For an effect where the sum goes through as the parts do, that is the same sound: reverb, echo, filters, slicer and the
  rest, 32 of the 40 by how they are made (not measured). The three in the examples are two reverbs and an echo.
- For the eight that answer to how loud the sound is (`autotuner`, `bitcrusher`, `compressor`, `distortion`, `krush`,
  `normaliser`, `octaver`, `tanh`) it is not: two loops in one distortion do not grate against each other. That is said once, with
  the line. No example does it.

**Decided so, and it departs from Sonic Pi on purpose.** The other way, one effect with a track of its own, keeps the sound
of the eight, but the loops' faders and stems would then do nothing: in susynth a loop is what a person mixes, mutes and writes to a file. It would
also need a new track to look at.

**A loop that begins inside a `with_fx` plays through it**, as above and as in Sonic Pi. The older program left the effect out there.

## In the helper, block by block

A part has its voices and its effects. The clock and the ring of sound for each part are step 8's.

For each block of a part:

1. **Take what is due before the block ends**, in order. An effect that opens is made (it was given 250 ms ahead, so its memory
   is made beside the thread that renders). One that ends is marked. A change is set to begin on its frame.
2. **Voices write.** Each writes into the input of its `into`, or into the part's own sound.
3. **Effects run, the deepest first.** Each, as in the older program (`fxunit.go`) and in Sonic Pi's `def_fx`:
   - its input times `pre_amp`; `pre_mix` of that goes into the effect, the rest round it;
   - the effect's sound and its input are joined at equal power by `mix`, the input held back by the effect's own delay;
   - times `amp`, and added to the input of the effect round it, or to the part.
4. **Let go.** One that has ended, that no voice and no effect plays into, and whose `KillDelay` is over, is let go.

5. **Sonic Pi's mixers come last** (`voicehelp.Part`): the level of a run and the main mixer's filters, for the part's whole sound after
   its effects.

The block has one length (128 frames, unless what is measured says otherwise: 64 is measured beside it), counted from the set's start, and not what susynth asks for.
So the sound does not depend on how it is asked for, nor on where a file's blocks fall.

A part taken out of the set is given until its effects have rung out: `Rings` is true while one is there.

**Bounds.** The effects' own budget (`effects/limits.go`: 1 GB, about 1,000 effects) holds for the voices' process too, in a
count of its own. An effect there is no room for is left out, its sound goes by it, and that is said. The deepest nesting
is 32.

## Slides

A `control` of `amp:` or `pan:` with no slide does not jump in Sonic Pi: the two gains get there over one block of 64 frames. So here.

**Notes.** `voices.Voice` has it: `Control` takes note, amp, pan and cutoff with a time for each, sample by sample. To add: `rate` for
samples, `divisor`, `res` and the other options a synth reads at each block, by name.

**Effects.** None slides today: `Set` is at once. I would add to this module, beside `kit/fx` and not in it, a `glide` for
each number an effect has: `Set` with `_slide` moves it in a straight line, in steps of 32 frames, and `mix`, `amp`, `pre_amp`
and `pre_mix` by the sample. An option that sizes something (`room` of `gverb`, `max_phase`) does not slide in Sonic Pi either, and is taken at once.
`_slide_shape` and `_slide_curve` are read and said not to be heard, until asked for.

The same glides then serve comment effects: a move of `# move` could slide in place of stepping. That is not in this step.

## What is not heard, and is said with its line

| | |
| --- | --- |
| `with_fx` round a loop that plays an instrument or a plug-in (`# lead plays sfz piano`) | that sound is made in susynth, and does not pass the helper. A comment effect does it |
| a sample of the person's own inside `with_fx` | the same, until susynth hands such samples to the helper. **It is the one people will meet**: I would do it last in this step |
| `with_fx :record`, `:sound_out`, `:live_audio` | as now |

A comment effect (`# drums through echo`) works on the part's sound after all of this, in susynth, as #52 has it.

## What is asked of susynth

1. `kit/lang/ahead.go`: the three kinds and `id` and `into`; `langtest.CheckNotes` with them. `kit/modwire` needs nothing: the events
   cross as JSON.
2. `internal/modhost/notes.go`: check them.
3. `internal/ahead`: give them to the source, never leave them out for being late, and drop them where there is no source.
4. `kit/`'s lines to the voices (step 8, second half): **an event as it is, with fields to come**, so that these need no new form. This
   one is worth settling now, while the lines are being written.
5. Later: a person's own samples, handed to the helper.

No look or layout changes, and no set that plays today sounds other than it does, but a `.rb` set with `with_fx` or `control`.

## Steps, one pull request each

1. susynth: 1 to 3 above, with a toy language and a toy source.
2. Module, language: the events. *Check:* `older language` compares effects and changes too, where today it leaves them out.
3. Module, voices: the effects inside a part, with `pre_amp`, `pre_mix` and nesting. *Check:* see below.
4. Module, effects: slides.
5. susynth and module: a person's own samples.

**Checks.** The older program is built with this module's voices and effects in place of its own (`older/into`), for the 15
examples with effects or slides that name nothing left out. The difference is measured part by part in dB, and not by checksum: an effect now begins on its frame, where
the older one began with a block. And the owner's ear, on five: `acid`, `lorezzed`, `cloud_beat`, `ocean`, `echo_drama`.

## Not known

- What effects cost (28 December 2026, a computer of 2.3 GHz with other work on it, so roughly): a second through each of the 40 takes 130 ms for all of them
  together in blocks of 128 frames, and 160 ms in blocks of 64. The options are read each 64 frames in both, as in Sonic Pi, so 128 stays.
- Whether an effect that opens each time round needs its memory kept for the next (`cloud_beat` opens up to 17 in a second).
