package main

import (
	"fmt"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/modwire"
)

const keepAndDrop = "live_loop :keep do\n  play 60\n  sleep 1\nend\nlive_loop :drop do\n  play 64\n  sleep 1\nend\n"

// eight is a loop of two notes, four beats each.
func eight(a, b string) string {
	return fmt.Sprintf("live_loop :a do\n  %s\n  sleep 4\n  %s\n  sleep 4\nend\n", a, b)
}

// oldTests is a line for each of the older program's tests, or for a file or a folder of them that are all of one thing.
var oldTests = []oldTest{
	// ---- the language --------------------------------------------------------------------------
	{where: "rubyvm/vm_test.go:TestLiveLoopsAndSync", word: again, what: "two loops, one that waits for the other; `use_bpm`, `ring`, `tick`. One that asks at the very time of a cue waits for the next, as in Sonic Pi; in the older program it heard that one", ask: func(a *asking) {
		a.play(1.9, "use_bpm 120\nlive_loop :drums do\n  sample :bd_haus\n  sleep 1\nend\nlive_loop :bass do\n  sync :drums\n  use_synth :saw\n  play (ring :e2, :g2).tick, release: 0.2\n  sleep 1\nend\n")
		a.has("0.000 drums note bd_haus", "0.500 drums note bd_haus", "0.500 bass note saw n=40", "1.500 bass note saw n=43")
		a.hasnt("mistake", "0.000 bass note", "1.000 bass note")
	}},
	{where: "rubyvm/vm_test.go:TestErrorsHaveLines", word: again, what: "a mistake is said with its line: a word there is not, a loop with no `sleep`, a missing `end`, a sample there is not", ask: func(a *asking) {
		a.play(1, "live_loop :x do\n  play 60\n  plya 62\n  sleep 1\nend\n")
		a.has("0.000 x mistake line=3")
		a.run(1, "live_loop :y do\n  play 60\nend\n")
		a.until(2)
		a.has("y mistake")
		a.says("did not sleep")
		if m := a.l.Read("live_loop :z do\n  play 60\n  sleep 1\n").Mistakes; len(m) == 0 || m[0].Line != 3 && m[0].Line != 4 {
			a.no("a missing end: %+v", m)
		}
		a.run(2, "sample :loop_nope\n")
		a.has("at-once 1 there is no sample :loop_nope")
	}},
	{where: "rubyvm/vm_test.go:TestRubyFeatures", word: again, what: "`define`, blocks, hashes, `chord`, `scale`, `spread`, one `with_fx` in another", ask: func(a *asking) {
		a.play(3, "define :bassline do |n|\n  n.times { |i| play scale(:c3, :minor_pentatonic)[i], amp: 0.5; sleep 0.25 }\nend\nnotes = {kick: 36, snare: 38}\n"+
			"puts \"hi #{notes[:kick]} #{chord(:c4, :m7).to_a.inspect} #{spread(3, 8).to_a.map { |b| b ? 'x' : '.' }.join}\"\nwith_fx :reverb, mix: 0.5 do\n  with_fx :echo, phase: 0.5 do\n    bassline 3\n  end\nend\n[1, 2].each_with_index.map { |a, i| a * i }.sum.then { |x| puts x }\n")
		a.says("hi 36 [60, 63, 67, 70] x..x..x.", "said 2")
		a.has("effect reverb mix=0.5", "effect echo fx=2 in-fx=1 phase=0.5", "0.000 main note beep n=48 in-fx=2", "0.250 main note beep n=51 in-fx=2", "0.500 main note beep n=53 in-fx=2")
		if n := a.count("effect-end"); n != 2 {
			a.no("%d effects end, and not 2", n)
		}
	}},
	{where: "rubyvm/vm_test.go:TestStuckLoopStopsOnlyItself", word: again, what: "a loop that never sleeps, four ways, stops itself and no other", ask: func(a *asking) {
		at := 0.0
		for _, bad := range []string{"loop do\n    1 + 1\n  end\n  sleep 1\n", "loop do\n  end\n  sleep 1\n", "while true\n  end\n  sleep 1\n", "play 64\n  sleep 0\n"} {
			a.lines = nil
			_, err := a.l.Run(lang.Run{Code: "use_bpm 60; live_loop :ok do\n  play 60\n  sleep 1\nend\nlive_loop :bad do\n  " + bad + "end\n", At: at, Afresh: true, Voices: []string{"beep"}})
			if a.err == nil {
				a.err = err
			}
			a.until(at + 2)
			a.has("bad mistake")
			a.says("did not sleep")
			if n := a.count("ok note"); n < 2 {
				a.no("%q: the other loop plays %d notes in two seconds", bad, n)
			}
			a.lines = nil
			a.until(at + 3.5)
			a.has("ok note")
			a.hasnt("bad note")
			at += 4
		}
	}},
	{where: "rubyvm/vm_test.go:TestKillOneLoop", word: again, what: "one loop is stopped, and the other plays on", ask: func(a *asking) {
		a.play(0.5, keepAndDrop)
		a.lines = nil
		_, err := a.l.Ask(modwire.Question{Ask: modwire.AskStop, Part: "drop", Play: &modwire.Play{At: 0.5}})
		if a.err == nil {
			a.err = err
		}
		a.until(2)
		a.has("1.000 keep note")
		a.hasnt("drop note")
	}},
	{where: "rubyvm/vm_test.go:TestBlockRunKeepsTopLevelTempo", word: again, what: "a loop that is changed keeps the tempo of the top of the set", ask: func(a *asking) {
		set := "use_bpm 120\n\nlive_loop :a do\n  play %d\n  sleep 1\nend\n"
		a.change(fmt.Sprintf(set, 60), fmt.Sprintf(set, 72), 1, 2.9)
		a.has("1.000 a note n=72", "1.500 a note n=72", "2.000 a note n=72", "2.500 a note n=72")
	}},
	{where: "rubyvm/vm_test.go:TestSonicPiCompat", word: again, what: "a synth and a sample there are not are said, and some thirty of Sonic Pi's words run: `time_warp`, a `sleep` below 0, `density`, `comment`, `octs`, `ramp`… A `use_synth :beep` is put in after the first note: a synth there is not is silent here, and was `:beep` there", why: "all of it but one: a `sleep` of half a beat below 0, as here, goes back further than the quarter of a second there is for it, and its note plays a quarter of a second late, which is said", ask: func(a *asking) {
		a.play(10, `
use_synth :rhodey_nope
play release: 0.1
use_synth :beep
sample :loop_nope_two
s = play 60, release: 2
control s, note: 65
puts "ring #{"x-x".ring.tick} #{(:c4 + 12)} #{(chord :c4, :major).to_a.inspect} #{(chord(:c4, :major) + 12).to_a.inspect}"
puts "warp #{rand(2..2)} #{ramp(1, 2)[5]} #{octs(60, 2).to_a.inspect} #{doubles(1, 3).to_a.inspect}"
time_warp 0.5 do
  play 70
end
sleep 1
sleep -0.5
play 72
density 2 do |i|
  puts "d#{i}"
  sleep 1
end
uncomment do
  sample "bd_", 0
end
comment do
  play 99
end
use_random_source :pink
midi_all_notes_off
with_bpm_mul 2 do
  sleep 1
end
`)
		a.says("ring x 72 [60, 64, 67] [72, 76, 79]", "warp 2", " 2 [60, 72] [1, 2, 4]", "d0", "d1", ":rhodey_nope", ":loop_nope_two")
		a.has("0.500 main note n=70", "0.500 main note n=72", "1.500 main note", "change note=65")
		a.hasnt("mistake", "n=99")
	}},
	{where: "rubyvm/vm_test.go:TestControlEvents", word: again, what: "`control`, with a slide, twice on one note, and `kill`. Each comes 5 ms after the one before, as in Sonic Pi", ask: func(a *asking) {
		a.play(4, "s = play 60, release: 4, note_slide: 1\nsleep 1\ncontrol s, note: 65, amp: 0.5\ns.control cutoff: 80, cutoff_slide: 2\nkill s\n")
		a.has("0.000 main note beep n=60 id=1", "1.005 main change id=1 note=65", "1.010 main change id=1 cutoff=80", "1.010 main change id=1 cutoff_slide=2", "1.015 main change id=1 kill=1")
	}},
	{where: "rubyvm/vm_test.go:TestSampleOptionsEvents", word: again, what: "`beat_stretch:`, `slice:`, `start:`, `lpf:`, `sample_duration`, `use_sample_bpm`. The fades of a sample are in seconds at any tempo, as in Sonic Pi", ask: func(a *asking) {
		a.play(2, `
use_bpm 120
sample :loop_amen, beat_stretch: 4
sample :loop_amen, slice: 2, num_slices: 4, rate: -1
sample :loop_amen, start: 0.1, finish: 0.3, sustain: 0.5, release: 0.25, lpf: 80
d = sample_duration(:loop_amen)
puts "dur #{d.round(2)} #{sample_duration(:loop_amen, beat_stretch: 4).round(3)}"
use_sample_bpm :loop_amen
puts "bpm #{current_bpm.round(1)}"
`)
		// the recording is 1.753 s, where the older test makes one of 1.75 up
		a.has("note loop_amen rate=0.87666", "note loop_amen cutoff=80")
		a.says("dur 3.51 4.0", "bpm 34.2", "start=0.5", "finish=0.75", "rate=-1", "start=0.1", "finish=0.3", "sustain=0.5", "release=0.25")
	}},
	{where: "rubyvm/vm_test.go:TestModEffects", word: again, what: "an effect in another, `control` of an effect, `:record` that does nothing and is said", ask: func(a *asking) {
		a.play(4, "use_bpm 120\nwith_fx :slicer, phase: 0.5 do |s|\n  with_fx :wobble do\n    sleep 1\n    play 60\n  end\n  control s, phase: 1\n  play 62\nend\nwith_fx :pitch_shift, pitch: 12 do\n  play 60\nend\nwith_fx :record do\n  play 64\nend\n")
		a.has("0.000 main effect slicer fx=1 phase=0.25", "0.000 main effect wobble fx=2 in-fx=1", "0.500 main note n=60 in-fx=2", "0.505 main change fx=1 phase=0.5", "0.500 main note n=62 in-fx=1", "0.500 main effect pitch_shift fx=3 pitch=12", "0.500 main note n=60 in-fx=3", "0.500 main note n=64")
		a.hasnt("n=64 in-fx=3", "effect record")
		a.says("record")
	}},
	{where: "rubyvm/vm_test.go:TestSonicPiChordsAndScales", word: again, what: "chords and scales by Sonic Pi's names, 85 and 157 of them: the three more that the older program lists are its own", ask: func(a *asking) {
		a.play(1, "puts chord(:e3, :minor9).to_a.inspect\nputs chord(:c4, :'9+5').to_a.inspect\nputs chord(:c4, :maj7).to_a.inspect\nputs \"#{chord_names.size} #{scale_names.size}\"\nputs scale(:c4, :messiaen1).to_a.inspect\nputs scale(:c4, :rast).to_a.map { |x| x.round(3) }.inspect\n")
		a.says("[52, 55, 59, 62, 66]", "[60, 64, 68, 70, 74]", "[60, 64, 67, 71]", "85 157", "[60, 62, 64, 66, 68, 70, 72]", "[60, 62.038, 63.849, 64.981, 67.019, 69.057, 70.868, 72.0]")
	}},
	{where: "rubyvm/vm_test.go:TestSynthOptionsAndPlayers", word: again, what: "options of `:dsaw`, `:fm`, `:mod_saw`; `:mono_player` plays a sample; `:level`; `on`", ask: func(a *asking) {
		a.play(2, "use_bpm 120\nplay 60, synth: :dsaw, detune: 0.3\nplay 60, synth: :fm, divisor: 3, depth: 2\nplay 60, synth: :mod_saw, mod_range: 7, mod_wave: 3\nsynth :mono_player, path: :bd_haus, amp: 0.5\nwith_fx :level, pre_amp: 0.5, amp: 0.5 do\n  play 60\nend\non true do puts \"on-yes\" end\non false do puts \"on-no\" end\n")
		a.has("note dsaw", "note fm", "note mod_saw", "note bd_haus", "effect level", "note beep n=60 in-fx=1")
		a.says("detune=0.3", "divisor=3", "depth=2", "mod_range=7", "mod_phase=0.125", "mod_wave=3", "pre_amp=0.5", "on-yes")
		a.saysNot("on-no")
	}},
	{where: "rubyvm/vm_test.go:TestMIDICalls", word: again, what: "`midi`, `midi_cc` and the others send", why: "MIDI is not sent; it is said, at its line, once", ask: func(a *asking) {
		a.play(2, "use_bpm 120\nmidi_note_on :c4, 100, channel: 2\nmidi :e4, sustain: 2\nmidi_cc 7, 90\n")
		a.saysNot("midi is not sent")
	}},
	{where: "rubyvm/vm_test.go:TestStdlibStandIns", word: again, what: "`Set`, `json`, `stringio`, `csv`, `securerandom`, `ostruct`; `socket` is not there", ask: func(a *asking) {
		a.play(1, `
s = Set.new([1, 2, 3]) << 9
puts "set #{(s & Set[2, 9, 10]).to_a} #{[3, 3, 4].to_set.size}"
require 'json'
puts "json #{JSON.parse('{"a":[1,2.5,null],"b":"x"}', symbolize_names: true)} #{JSON.generate({a: [1, nil, "q"]})}"
require 'stringio'
io = StringIO.new; io.puts "hi"; io << "x"
puts "io #{io.string.inspect}"
require 'csv'
puts "csv #{CSV.parse("a,b\n1,\"x,y\"\n", headers: true).map(&:to_h)} #{CSV.generate_line([1, "a,b"]).inspect}"
require 'securerandom'
require 'ostruct'
puts "misc #{SecureRandom.hex(4).size} #{OpenStruct.new(a: 1).a}"
begin
  require 'socket'
rescue LoadError
  puts "loaderror"
end
`)
		a.says("set [2, 9] 2", `json {a: [1, 2.5, nil], b: \"x\"} {\"a\":[1,null,\"q\"]}`, `io \"hi\\nx\"`, `csv [{\"a\" => \"1\", \"b\" => \"x,y\"}] \"1,\\\"a,b\\\"\\n\"`, "misc 8 1", "loaderror")
	}},
	{where: "rubyvm/vm_test.go:TestPitchShiftEvents", word: again, what: "`pitch:` of a sample is its player's, and `with_fx :pitch_shift` an effect", ask: func(a *asking) {
		a.play(1, "sample :bd_haus, pitch: 3\nwith_fx :pitch_shift, pitch: -12 do\n  sample :bd_haus\n  play 60\nend\n")
		a.has("note bd_haus pitch=3", "effect pitch_shift fx=1 pitch=-12", "note bd_haus in-fx=1", "note beep n=60 in-fx=1")
		a.hasnt("note bd_haus in-fx=1 pitch=3")
	}},
	{where: "rubyvm/vm_test.go:TestInvertChordAndSettings", word: again, what: "`invert_chord`, `use_timing_warnings`", ask: func(a *asking) {
		a.play(1, "puts invert_chord(chord(:c4, :major), 1).to_a.inspect\nputs invert_chord(chord(:c4, :major), -1).to_a.inspect\nuse_timing_warnings false\nwith_timing_warnings(false) { puts \"block\" }\n")
		a.says("[64, 67, 72]", "[55, 60, 64]", "block")
	}},
	{where: "rubyvm/vm_test.go:TestRandomMatchesSonicPi", word: again, what: "`rand`, `pick`, `use_random_source` give the numbers in Sonic Pi's own pages; `spread`", ask: func(a *asking) {
		a.play(1, "puts rand\nat do\n  puts \"at #{rand}\"\nend\nsleep 0.1\nuse_random_seed 1\nputs rand\nputs rand\nuse_random_seed 0\nputs [1, 2, 3, 4, 5].pick(3).inspect\nuse_random_seed 0\nputs (ring 1, 2).pick(5).to_a.inspect\nuse_random_source :pink\nrand_reset\nputs rand\n"+
			"puts spread(5, 8).to_a.map { |x| x ? \"x\" : \".\" }.join\nputs spread(3, 8, rotate: 1).to_a.map { |x| x ? \"x\" : \".\" }.join\n")
		a.says("0.75006103515625", "at 0.9287109375", "0.733917236328125", "0.464202880859375", "[4, 4, 3]", "[2, 2, 1, 1, 1]", "0.47808837890625", "x.xx.xx.", "x..x.x..")
	}},
	{where: "rubyvm/vm_test.go:TestProtocolAndCapabilities", word: gone, what: "the older program's own words between its two halves. `kit/modwire` has the module's, and `TestSonicPiIsALanguage` holds it"},
	{where: "rubyvm/vm_test.go:TestOSCSend", word: again, what: "`osc`, `osc_send` send", why: "OSC is not sent; it is said, at its line, once", ask: func(a *asking) {
		a.play(3, "use_osc \"localhost\", 57000\nosc \"/hello\", 1, 0.5\n")
		a.saysNot("osc is not sent")
	}},
	{where: "rubyvm/vm_test.go:TestExternalCues", word: again, what: "a cue from outside wakes what waits for it, by its name or a pattern, with its values; `get`", ask: func(a *asking) {
		a.play(1, "use_bpm 60\nlive_loop :exact do\n  v = sync \"/osc:127.0.0.1:5000/trigger/kick\"\n  sample :bd_haus, amp: v[0]\nend\nlive_loop :pattern do\n  sync \"/osc*/trigger/*\"\n  play 60\nend\n")
		a.hasnt("note")
		_, err := a.l.Ask(modwire.Question{Ask: modwire.AskCame, Play: &modwire.Play{Came: &lang.Came{At: 1.5, Kind: "cue", Name: "/osc:127.0.0.1:5000/trigger/kick", Values: []lang.Value{{Number: 0.25}, {Text: "x"}}}}})
		if a.err == nil {
			a.err = err
		}
		a.until(3)
		a.has("1.500 exact note bd_haus amp=0.25", "1.500 pattern note n=60")
		if n := a.count("note"); n != 2 {
			a.no("%d notes, and not 2", n)
		}
		a.run(3, "puts get(\"/osc:127.0.0.1:5000/trigger/kick\").inspect, get(\"/osc*/trigger/kick\").inspect")
		a.until(4)
		a.says(`[0.25, \"x\"]`)
	}},
	{where: "rubyvm/vm_test.go:TestSoundIn", word: again, what: "`:sound_in` and `live_audio` play what comes in", why: "live input is not here; each is said, at its line", ask: func(a *asking) {
		a.play(3, "synth :sound_in, sustain: 2\nlive_audio :mic\n")
		a.has("note sound_in")
	}},
	{where: "rubyvm/vm_test.go:TestPitchStretch", word: again, what: "`pitch_stretch:` changes the speed, and the pitch back", ask: func(a *asking) {
		a.play(1, "use_bpm 60\nd = sample_duration(:loop_amen)\nsample :loop_amen, beat_stretch: d * 2\nsample :loop_amen, pitch_stretch: d * 2\nsample :loop_amen, pitch_stretch: d / 2, pitch: 2\n")
		a.has("note loop_amen pitch=12", "note loop_amen pitch=-10")
		if n := a.count("note loop_amen rate=0.5"); n != 2 {
			a.no("%d at half the speed, and not 2", n)
		}
		a.saysNot("pitch_stretch")
	}},
	{where: "rubyvm/vm_test.go:TestSong", word: again, what: "`song` and `section`: the sections in order, and the loops that end with one", ask: func(a *asking) {
		a.play(6, "use_bpm 240\nsong do\n  section :intro, bars: 1 do\n    live_loop(:drums) { sample :bd_haus; sleep 1 }\n  end\n  section :verse, bars: 2 do\n    live_loop(:drums) { sample :bd_haus; sleep 1 }\n    live_loop(:bass) { play :e2; sleep 1 }\n  end\n  section :outro, bars: 1 do\n    live_loop(:bass) { play :e2; sleep 1 }\n  end\nend")
		if d, b := a.count("note bd_haus"), a.count("note beep n=40"); d != 12 || b != 12 {
			a.no("%d drums and %d of the bass, and not 12 of each", d, b)
		}
		a.has("0.000 drums note", "2.750 drums note", "1.000 bass note", "3.750 bass note")
		a.hasnt("3.000 drums note", "4.000 bass note", "0.750 bass note")
		a.says("section :intro (1 bars)", "section :verse (2 bars)", "section :outro (1 bars)")
		a.run(6, "section :x do end")
		a.until(7)
		a.says("inside song")
	}},
	{where: "rubyvm/vm_test.go:TestGotoSection", word: again, what: "`goto_section`: at the end of the section or the next bar, and held", ask: func(a *asking) {
		a.play(6.5, "use_bpm 240\nsong do\n  section :a, bars: 1 do end\n  section :b, bars: 2 do end\n  section :c, bars: 1 do end\nend\nin_thread do\n  sleep 2\n  goto_section :c\n  sleep 5\n  goto_section :b, hold: true\n  sleep 10\n  goto_section :a, at: :bar\n  sleep 3\n  goto_section :nowhere rescue puts \"no such section\"\nend")
		var order []string
		for _, l := range a.lines {
			if _, s, ok := strings.Cut(l, " said section :"); ok {
				order = append(order, strings.Fields(s)[0])
			}
		}
		if got := strings.Join(order, " "); got != "a c b b a b" {
			a.no("the sections are %s, and not a c b b a b", got)
		}
		a.says("no such section")
	}},
	{where: "rubyvm/vm_test.go:TestALoopCanRescueAsOftenAsItLikes", word: again, what: "2,000 mistakes that a loop catches", ask: func(a *asking) {
		a.play(5, "live_loop :t do\n  100.times { begin; raise ArgumentError; rescue ArgumentError; end }\n  play 60\n  sleep 0.25\nend\n")
		a.hasnt("mistake")
		if n := a.count("note"); n != 20 {
			a.no("%d notes, and not 20", n)
		}
	}},
	{where: "rubyvm/vm_test.go:TestMemsetIsReplaced", word: gone, what: "the build does it (`language/build`), and does not go on where it does not find it; what comes of it is held by its SHA-256"},
	{where: "rubyvm/block_test.go:TestLiveLoopNamesIgnoreComments", word: again, what: "the names of the loops in a set, and not those in a comment or a text", ask: func(a *asking) {
		var names []string
		for _, p := range a.l.Read("live_loop :drums do\nend\n# live_loop :gone do\nputs \"live_loop :nope\"\nlive_loop(:bass) do\nend\n").Parts {
			names = append(names, p.Name)
		}
		if got := strings.Join(names, " "); !strings.Contains(got, "drums") || !strings.Contains(got, "bass") || strings.Contains(got, "gone") || strings.Contains(got, "nope") {
			a.no("they are %s", got)
		}
	}},
	{where: "rubyvm/block_test.go", word: without, what: "which lines are run where the cursor is. A set is run whole"},
	{where: "rubyvm/review_test.go:TestBadRunCodeRunsOnce", word: again, what: "`run_code` with a mistake in it: said once, and what was before it plays once", ask: func(a *asking) {
		a.play(0.2, "play 60\nrun_code \"play 61 +\"\nplay 62\n")
		if n, m := a.count("note"), a.count("mistake"); n != 1 || m != 1 {
			a.no("%d notes and %d mistakes, and not one of each", n, m)
		}
	}},
	{where: "rubyvm/review_test.go:TestUnarmedRunCodeIsGuarded", word: again, what: "a loop without end in `run_code` that is hidden from the reader stops itself alone", ask: func(a *asking) {
		a.play(1.2, "live_loop :a do\n  run_code \"x = ev\" + \"al('1')\\nloop do\\n  x += 1\\nend\"\n  sleep 1\nend\nlive_loop :beat do\n  play 60\n  sleep 0.5\nend\n")
		a.has("a mistake")
		a.says("did not sleep")
		if n := a.count("beat note"); n < 2 {
			a.no("the other loop plays %d notes", n)
		}
	}},
	{where: "rubyvm/review_test.go:TestCloseLeavesTheSnapshotOnDisk", word: gone, what: "there is no snapshot of Ruby: `reader.wasm` is one, made as it is built"},
	{where: "rubyvm/note_text_test.go", word: gone, what: "how the older program wrote a note's line quicker. Its lines are not here"},
	{where: "rubyvm/memory_test.go", word: held, what: "Ruby's memory stays where it is as it grows (`language/shut/grow_unix.go`): `TestWhatDoesNotEndIsStopped` takes all of it. Zeros are not given back here"},
	{where: "rubyvm/snapshot_test.go:TestStuckRubyRestartsQuickly", word: held, what: "a Ruby that is stuck where it cannot be stopped: `TestASetThatDoesNotEndInTheHelper`"},
	{where: "rubyvm/snapshot_test.go:TestMemoryHogStopsOnlyItself", word: again, what: "a loop that takes all the memory stops, and the other plays on", ask: func(a *asking) {
		a.play(6, "live_loop :hog do\n  $a ||= []\n  $a << (\"x\" * 50_000_000)\n  sleep 0.1\nend\nlive_loop :ok do\n  play 60\n  sleep 0.5\nend\n")
		a.has("hog mistake")
		a.says("memory is full")
		if n := a.count("ok note"); n != 12 {
			a.no("the other loop plays %d notes, and not 12", n)
		}
	}},
	{where: "rubyvm/snapshot_test.go", word: gone, what: "there is no snapshot of Ruby: `reader.wasm` is one, made as it is built"},

	// ---- a set that is changed as it plays -------------------------------------------------------
	{where: "live/swap_test.go:TestSwapIsHeardInPlace", word: again, what: "a loop that is changed. The test has two ways: at once, in the middle of its round, and as in Sonic Pi, from the next round on. The second is asked; there is no other here", ask: func(a *asking) {
		a.change(eight("play 60", "play 62"), eight("play 70", "play 72"), 2, 12)
		a.has("0.000 a note n=60", "4.000 a note n=62", "8.000 a note n=70")
		a.hasnt("4.000 a note n=72", "0.000 a note n=70", "2.000 a note n=70", "mistake")
	}},
	{where: "live/swap_test.go:TestFailingChangeKeepsTheOldVersion", word: again, what: "a change with a mistake in it gives way to the version that played: for that very round where nothing of the new has sounded, and from the next where something has", ask: func(a *asking) {
		a.change(eight("play 60", "play 62"), eight("plya 70", "play 72"), 2, 11.9)
		a.has("0.000 a note n=60", "4.000 a note n=62", "8.000 a note n=60", "8.000 a mistake")
		a.says("went back to the version that worked")
		a.lines = nil
		a.run(12, "live_loop :b do\n  sleep 1\nend")
		a.until(12.5)
		a.lines = nil
		a.run(12.5, eight("play 60", "play 62"))
		a.until(14.5)
		a.run(14.5, eight("play 70", "plya 72"))
		a.until(33)
		a.has("a note n=60", "16.500 a note n=62", "20.500 a note n=70", "24.500 a mistake", "28.500 a note n=60", "32.500 a note n=62")
	}},
	{where: "live/swap_test.go:TestSwapKeepsTicksAndSyncs", word: again, what: "a loop that is changed keeps its `tick`, and what it waits for", ask: func(a *asking) {
		tick := "live_loop :a do\n  play (ring %s).tick\n  sleep 1\nend\n"
		a.change(fmt.Sprintf(tick, "60, 62, 64, 65"), fmt.Sprintf(tick, "70, 72, 74, 75"), 2.5, 4.9)
		a.has("0.000 a note n=60", "1.000 a note n=62", "2.000 a note n=64", "3.000 a note n=75", "4.000 a note n=70")
		a.hasnt("3.000 a note n=65", "2.000 a note n=74")
	}},
	{where: "live/swap_test.go:TestQuickChangesInARow", word: again, what: "three changes at one moment: the last one plays, from the next round on", ask: func(a *asking) {
		a.play(1, eight("play 60", "play 62"))
		for _, n := range []string{"70", "80", "90"} {
			a.run(2, eight("play "+n, "play "+n))
		}
		a.until(12)
		a.has("0.000 a note n=60", "4.000 a note n=62", "8.000 a note n=90")
		if n := a.count("note"); n != 3 {
			a.no("%d notes, and not 3", n)
		}
	}},
	{where: "live/swap_test.go:TestDecksKeepTheirLoopsApart", word: hosts, what: "two sets beside each other, as one is mixed into the other: susynth gives each a copy of the language of its own"},
	{where: "live/live_test.go:TestStuckLoopLeavesTheOthersRunning", word: held, what: "the same as `TestStuckLoopStopsOnlyItself`, by its sound: `TestWhatRunsOnIsStopped`"},
	{where: "live/live_test.go:TestRenderSonicPiCode", word: held, what: "a set through to its sound: `TestTheNotesOfASetAreSounded`"},
	{where: "live/live_test.go:TestRubyPassesFilterAndEffectSettings", word: again, what: "`res:` of a note, and the options of `:rlpf`, `:rhpf`, `:reverb`, `:ping_pong` and `:echo`", ask: func(a *asking) {
		a.play(1, "use_synth :tb303\nwith_fx :rlpf, cutoff: 90, res: 0.7 do\n  play 60, res: 0.3\nend\nplay 62, res: 0.4\nwith_fx :rhpf, res: 0.6 do\n  play 64\nend\nwith_fx :reverb, damp: 0.8 do\n  play 65\nend\nwith_fx :ping_pong, phase: 0.5 do\n  play 67\nend\nwith_fx :echo do\n  play 69\nend\n")
		a.has("note n=60 in-fx=1 res=0.3", "effect rhpf fx=2 res=0.6", "note n=64 in-fx=2", "effect reverb fx=3 damp=0.8", "note n=65 in-fx=3", "effect ping_pong fx=4 phase=0.5", "note n=67 in-fx=4", "effect echo fx=5", "note n=69 in-fx=5", "note n=62 res=0.4", "effect rlpf cutoff=90", "effect rlpf res=0.7")
		a.hasnt("n=62 in-fx=1")
		if n := a.count("effect-end"); n != 5 {
			a.no("%d effects end, and not 5", n)
		}
	}},
	{where: "live/live_test.go:TestRubyScalesPortedSynthTimeByTempo", word: again, what: "an envelope of `:tb303` goes by the tempo", ask: func(a *asking) {
		a.play(1, "use_bpm 120\nuse_synth :tb303\nplay 50, release: 2, attack: 1\n")
		a.has("note tb303 release=1", "note tb303 attack=0.5")
	}},
	{where: "live/live_test.go:TestRubyPassesEnvelopes", word: again, what: "the levels of an envelope, and the filter's envelope of `:tb303`", ask: func(a *asking) {
		a.play(1, "use_bpm 60\nplay 60, attack: 0.1, decay: 0.2, sustain: 0.3, release: 0.4, attack_level: 0.8, sustain_level: 0.3\nuse_synth :tb303\nplay 40, cutoff: 90, cutoff_min: 50, cutoff_release: 0.2, res: 0.2\nuse_synth :saw\nplay 41\n")
		for _, o := range []string{"attack=0.1", "decay=0.2", "sustain=0.3", "release=0.4", "attack_level=0.8", "sustain_level=0.3"} {
			a.has("note beep n=60 " + o)
		}
		for _, o := range []string{"cutoff=90", "cutoff_min=50", "cutoff_release=0.2", "res=0.2"} {
			a.has("note tb303 n=40 " + o)
		}
		a.hasnt("note saw n=41 res=0.2", "note saw n=41 cutoff_min=50")
	}},
	{where: "live/live_test.go:TestRubyPassesDynamics", word: again, what: "`:compressor` and `:eq`; there is no `:chorus`, and its block plays without", ask: func(a *asking) {
		a.play(1, "with_fx :compressor, threshold: 0.1, slope_above: 0.3 do\n  play 60\nend\nwith_fx :eq, low_shelf: 3, mid: -2, mid_note: 81 do\n  play 62\nend\nwith_fx :chorus, mix: 0.4, rate: 1.2 do\n  play 64\nend\nplay 65\n")
		a.has("effect compressor threshold=0.1", "effect compressor slope_above=0.3", "note n=60 in-fx=1", "effect eq mid=-2", "note n=62 in-fx=2", "note n=64", "note n=65")
		a.hasnt("n=64 in-fx=3", "n=65 in-fx=3", "effect chorus")
	}},
	{where: "live/live_test.go", word: hosts, what: "how a note is handed on, and when a change is heard: on the next bar, or the next beat"},
	{where: "live/midiin_test.go", word: again, what: "a key that is struck wakes what waits for it, with its note", ask: func(a *asking) {
		a.play(1, "live_loop :keys do\n  n, v = sync \"/midi*/note_on\"\n  play n, amp: v / 127.0\nend\n")
		_, err := a.l.Ask(modwire.Question{Ask: modwire.AskCame, Play: &modwire.Play{Came: &lang.Came{At: 1.25, Kind: "note", Name: "a keyboard", Channel: 1, Number: 64, Level: 1}}})
		if a.err == nil {
			a.err = err
		}
		a.until(2)
		a.has("1.250 keys note n=64 amp=1")
	}},
	{where: "live/osc_test.go", word: hosts, what: "what comes in by OSC, to a set: the language's half of it is `TestExternalCues`, above. What goes out is not here"},
	{where: "live/capture_test.go:TestStretchMode", word: again, what: "`stretch_mode:` plays a sample stretched, as `:tones` or `:beats`", why: "that sample is silent, and it is said; `pitch_stretch:` alone is here, as Sonic Pi does it", ask: func(a *asking) {
		a.play(1, "use_bpm 60\nsample :loop_amen, pitch_stretch: 3, stretch_mode: :beats\n")
		a.saysNot("stretch_mode")
	}},
	{where: "live/capture_test.go:TestBusAndSend", word: again, what: "`bus` and `send`, words of the older program's own", why: "`bus` ends the set with \"undefined method '__fx_emit'\", a fault that is mended in #72. A comment does it in any language: `# bus hall reverb`, `# drums sends 0.3 to hall`", ask: func(a *asking) {
		a.play(1, "bus :rep, :echo, phase: 0.5\nsend :rep, 0.5\nsample :drum_snare_hard\nputs [3, 4].send(:max)\nputs 5.send(:+, 2)\n")
		a.saysNot("not")
		a.says("said 4", "said 7")
	}},
	{where: "live/capture_test.go:TestSidechain", word: again, what: "`sidechain:` has a `:compressor` listen to another loop, a word of the older program's own", why: "the compressor listens to what is in it, and it is said. A comment does it in any language: `# pad through compressor sidechain kick`", ask: func(a *asking) {
		a.play(1, "live_loop :pad do\n  with_fx :compressor, sidechain: :kick do\n    play 60\n  end\n  sleep 1\nend\nlive_loop :kick do\n  sample :bd_haus\n  sleep 1\nend\n")
		a.saysNot("sidechain: is not heard")
	}},
	{where: "live/capture_test.go:TestSFZFromCode", word: again, what: "`use_synth :sfz` plays an instrument from its file", why: "the note is given for a synth `sfz`, without its file; it is silent, and nothing is said of it, a fault that is mended in #72. A comment has a loop play one: `# keys plays sfz piano`", ask: func(a *asking) {
		a.play(1, "use_synth :sfz, file: \"piano.sfz\"\nplay 60\n")
		a.says("sfz is not", "the synth :sfz")
	}},
	{where: "live/capture_test.go:TestSectionKeys", word: hosts, what: "keys that send a `song` to a section. `goto_section` in a set is `TestGotoSection`, above; there are no such keys here"},
	{where: "live/capture_test.go", word: hosts, what: "moves that are played and written down, live input that is recorded, what is told without playing"},
	{where: "live/house_test.go", word: changed, what: "every synth was brought to one loudness. Each is as loud as in Sonic Pi now: `TestEverySynthIsAsLoudAsSonicPis`"},
	{where: "live/pitchshift_test.go", word: changed, what: "a render had another pitch shift than what is live. Both are Sonic Pi's now: `TestOurPitchShiftHasToBeAskedFor`"},
	{where: "live/link_test.go", word: hosts, what: "keeping time with other programs (Ableton Link)"},
	{where: "live/plugin_test.go", word: without, what: "`use_plugin` and the other words for CLAP and VST3 plug-ins, the older program's own. A comment does it in any language: `# lead plays Surge XT`"},
	{where: "live/seq_live_test.go", word: hosts, what: "how far ahead a set is asked, when a change lands, how one set is mixed into another. That a set that is run again and again keeps nothing behind is held below"},
	{where: "live/seq_live_test.go:TestRunAgainKeepsNothingBehind", word: again, what: "a set of five loops that is run 100 times leaves nothing of the loops before behind", ask: func(a *asking) {
		set := "%d\nputs \"fibers #{GC.start; ObjectSpace.each_object(Fiber).count { |f| f.alive? }}\"\n"
		for i := range 5 {
			set += fmt.Sprintf("live_loop :l%d do\n  play %d\n  sleep 0.25\nend\n", i, 60+i)
		}
		for i := range 100 {
			a.run(float64(i)/4, fmt.Sprintf(set, i))
			a.until(float64(i+1) / 4)
		}
		var most int
		for _, l := range a.lines {
			var n int
			if _, s, ok := strings.Cut(l, "said \"fibers "); ok {
				fmt.Sscan(s, &n)
				most = max(most, n)
			}
		}
		if most == 0 || most > 20 {
			a.no("%d of Ruby's fibers are alive, for five loops", most)
		}
		if n := a.count("l3 note"); n != 100 {
			a.no("one of the loops plays %d notes, and not 100", n)
		}
	}},

	// ---- the sound -------------------------------------------------------------------------------
	{where: "synth/adaa_test.go", word: changed, what: "the shapers were kept from folding back. They are Sonic Pi's sums and no more: `TestTheShapersAreTheirSums`"},
	{where: "synth/alias_test.go", word: changed, what: "`:saw`, `:fm`, `:chiplead` and the effects that saturate were kept from folding back. They fold back as much as Sonic Pi's do, as SuperCollider's own waves are what they are made of: `TestEverySynthIsAsLoudAsSonicPis`, `go run ./against synths`"},
	{where: "synth/oversample_test.go", word: changed, what: "nothing is worked out at twice the rate: Sonic Pi does not either"},
	{where: "synth/autotune_test.go", word: held, what: "`TestAutotuner`, `TestThePitchOfAHumIsFollowed`"},
	{where: "synth/builtin_test.go:TestBuiltinSamples", word: held, what: "`TestEverySampleHasItsEntry`, `TestTheArchiveIsHeldToTheTable`: 195 samples, where the older program had every one"},
	{where: "synth/builtin_test.go:TestSampleOptions", word: held, what: "`TestASampleIsPlayedAsInSonicPi`"},
	{where: "synth/catalogue_test.go", word: held, what: "`TestEverySynthHasItsEntry`, `TestWhatASynthHasOfItsOwn`"},
	{where: "synth/control_test.go", word: held, what: "`TestAnOptionSlidesAsInSonicPi`, `TestANoteIsChanged`"},
	{where: "synth/dc_test.go", word: changed, what: "no synth leant to one side. Some do in Sonic Pi, and so here; its mixer, which each part goes through, takes that out: `TestAPartGoesThroughTheMixers`"},
	{where: "synth/ensure_test.go", word: held, what: "reading a sample holds nothing up: the voices' helper reads them before they are played, `TestASample`"},
	{where: "synth/envelope_test.go:TestEnvelopeCurvesItsFades", word: changed, what: "a fade was bent. It is a straight line unless `env_curve:` says otherwise, as in Sonic Pi"},
	{where: "synth/envelope_test.go", word: held, what: "`TestANoteWithNoAttack`, `TestAPlainNoteHasTheLanguagesOptions`, `TestEverySynthIsAsLoudAsSonicPis`. A note with no `attack:` is up in two control blocks and not faded in, as in Sonic Pi"},
	{where: "synth/filter_test.go", word: changed, what: "a filter of the program's own, 24 dB an octave, on every synth. Each has the filter of its own design now: `go run ./against synths`, `TestAPlainSynthsCutoffIs100`, `TestAnOptionSlidesAsInSonicPi`"},
	{where: "synth/fxdsp_test.go:TestRecordFillsABufferThatSamplePlays", word: without, what: "`with_fx :record`. What is in it plays, and it is said"},
	{where: "synth/fxdsp_test.go", word: held, what: "the tests of the same names in `effects/`"},
	{where: "synth/golden_test.go", word: held, what: "`TestTheSoundOfEverySynthIsAsItWas`, of this module's own synths. The older program's drums are not here"},
	{where: "synth/honest_test.go:TestHighQualityPitchShift", word: held, what: "the test of the same name in `effects/`: `quality: 1` has to be asked for"},
	{where: "synth/honest_test.go", word: changed, what: "`:whammy`, `:ring_mod` and `:pitch_shift` did what their names say. They do what Sonic Pi's do: `TestWhammyIsAsInSonicPi`, `TestRingModIsAsInSonicPi`, `TestPitchShift`"},
	{where: "synth/lazy_test.go", word: hosts, what: "a folder of a person's own samples: susynth reads and plays those"},
	{where: "synth/mods_test.go", word: held, what: "`TestPitchShift`, `TestASampleIsPlayedAsInSonicPi`"},
	{where: "synth/native_test.go:TestSC808Drums", word: without, what: "the `:sc808_` drums: \"the original carries no formal licence text\" (`voices/THIRD-PARTY.md`). They are silent, and it is said"},
	{where: "synth/native_test.go", word: held, what: "`TestEverySynthIsAsLoudAsSonicPis`, `TestAnOptionSlidesAsInSonicPi`, `TestPinkNoise`"},
	{where: "synth/playback_test.go", word: changed, what: "a sample was played cleaner than Sonic Pi plays it, at any speed. It is played as there, with four points and no filter before it: `TestASampleIsPlayedAsInSonicPi`"},
	{where: "synth/sfz_test.go", word: hosts, what: "instruments in SFZ files: a comment has a loop play one (`# keys plays sfz piano`)"},
	{where: "synth/sounds_test.go", word: hosts, what: "the formats of a person's own samples"},
	{where: "synth/stretch_test.go", word: without, what: "`stretch_mode:`: that sample is silent, and it is said"},
	{where: "synth/synth_test.go:TestAllVoicesSound", word: held, what: "`TestTheSoundOfEverySynthIsAsItWas`: none is silent"},
	{where: "synth/synth_test.go:TestFiltersChangeTheSound", word: held, what: "`TestASampleIsPlayedAsInSonicPi`, `TestAnOptionSlidesAsInSonicPi`"},
	{where: "synth/synth_test.go", word: hosts, what: "the folder of a person's own samples, and reading them"},
	{where: "synth/tier1_test.go:TestHooverHasNoDC", word: without, what: "`:hoover`, which states no licence (`voices/THIRD-PARTY.md`). It is silent, and it is said"},
	{where: "synth/tier1_test.go:TestPluckIsInTune", word: changed, what: "`:pluck` was tuned to a fraction of a sample. Its string is as long as in Sonic Pi, and it is as flat as there: 8 cents at C5, 31 at C7"},
	{where: "synth/tier1_test.go:TestChipbassAtAnyPitch", word: changed, what: "`:chipbass` was held to be in tune at any pitch, and not to fold back. No test here asks that of it; what its sum is, and where it is not Sonic Pi's, is in `voices/THIRD-PARTY.md`"},
	{where: "synth/tier1_test.go", word: held, what: "`TestALoudVoiceIsNotCut`"},
	{where: "synth/tones_test.go:TestNewDrums", word: without, what: "the program's own drums, which it had for the samples of no licence. Those are silent here, and it is said"},
	{where: "synth/tones_test.go:TestDrumsFollowTheNote", word: without, what: "the same drums"},
	{where: "synth/tones_test.go", word: held, what: "`TestEverySynthIsAsLoudAsSonicPis`, `TestAnOptionSlidesAsInSonicPi`, `TestASampleIsPlayedAsInSonicPi`"},
	{where: "synth/tune_test.go", word: changed, what: "every synth was held to within a cent. Each is as much in tune as Sonic Pi's own here, which for `:pluck` is not so near, and no test holds the pitch by itself: `go run ./against synths` lays each over Sonic Pi's, frame for frame"},
	{where: "engine/fxunit_test.go", word: held, what: "`TestAnEffectHasWhatIsRoundItInSonicPi`, `TestAnEffectIsChanged`, `TestASetNamesTheEffects`"},

	// ---- what susynth is ------------------------------------------------------------------------------
	{where: "../cmd/", word: hosts, what: "the command, its manual page, and playing for a long time"},
	{where: "audio/", word: hosts, what: "the sound card"},
	{where: "audiotest/", word: hosts, what: "what a test measures sound with (`kit/audiotest`)"},
	{where: "config/", word: hosts, what: "the settings"},
	{where: "engine/", word: hosts, what: "the mixer: tracks, meters, the limiter, stems, plug-ins on a track"},
	{where: "fpu/", word: hosts, what: "numbers too small to matter (`kit/fpu`)"},
	{where: "instruments/", word: hosts, what: "instruments that are fetched"},
	{where: "journal/", word: hosts, what: "what is written down of a run"},
	{where: "link/", word: hosts, what: "keeping time with other programs"},
	{where: "midi/", word: hosts, what: "MIDI devices and files"},
	{where: "osc/", word: hosts, what: "OSC in and out"},
	{where: "packs/", word: hosts, what: "samples that are fetched"},
	{where: "pcm/", word: hosts, what: "turning sound into a file's numbers"},
	{where: "plughost/", word: hosts, what: "CLAP and VST3 plug-ins"},
	{where: "plugin/", word: hosts, what: "the same"},
	{where: "ui/", word: hosts, what: "the screen"},
}
