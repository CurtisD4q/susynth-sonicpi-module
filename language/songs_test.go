package language_test

import (
	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/lang/langtest"
)

// The songs the language is held to: written for these tests, each for what it
// asks of the runtime.
var songs = []langtest.Song{
	{
		Name: "two loops and a change",
		Code: `# two loops
use_bpm 97
live_loop :drums do
  sample :bd_haus, amp: 2
  sleep 1
  sample :sn_dub, rate: 0.8 if one_in(3)
  sleep 0.7
end

live_loop :lead do
  use_synth :tb303
  play scale(:e3, :minor_pentatonic).choose, cutoff: rrand(60, 100), release: 0.2
  sleep [0.33, 0.25].tick
end
`,
		Change: `# two loops
use_bpm 131
live_loop :lead do
  use_synth :prophet
  play (chord :e3, :minor).tick, amp: rrand(0.1, 1)
  sleep 0.21
end

live_loop :hats do
  sample :drum_cymbal_closed, amp: 0.3
  sleep 0.25
end
`,
		Wrong: "live_loop :lead do\n  play :e3\n  sleep 0.5\n",
	},
	{
		Name: "back in time, and a change to a set that is not",
		Code: `use_bpm 110
live_loop :early do
  t = rrand(0.01, 0.2)
  sleep -t
  play :c3, note_slide: t
  sleep 0.5 + t
  cue :over if one_in 2
end
live_loop :beat do
  sample :bd_haus
  with_swing(-0.05, 2) { sample :sn_dub }
  sleep 0.5
end
live_loop :answer do
  sync :over
  play rrand(60, 70)
end
`,
		Change: `use_bpm 70
live_loop :beat do
  sample :bd_haus
  sleep 0.3
end
live_loop :answer do
  sync :beat
  play rrand(60, 70)
end
`,
	},
	{
		Name: "what waits and what comes in",
		Code: `use_bpm 60
live_loop :beat do
  sample :bd_haus
  sleep 0.5
end
live_loop :answer, sync: :beat do
  a, b = sync :go
  play a || 60, amp: 0.5
  puts "went", b
  sleep 0.1
end
live_loop :keys do
  n, v = sync "/midi*/note_on"
  play n, amp: v / 127.0
end
live_loop :knob do
  c, v = sync "/midi:keyboard:1/control_change"
  play 40 + v / 4
  use_real_time
end
live_loop :last do
  play (get "/midi*/note_on" || [50])[0]
  sleep 1.3
end
`,
		Change: `live_loop :beat do
  sample :sn_dub
  sleep 1
  cue :go, 71, 2
end
live_loop :answer do
  a, b = sync :go
  play a.to_i + 12
end
`,
		Wrong: "live_loop :beat do\n  sample :bd_haus\n  sleep 1\nend\nplay 60)\n",
		Came: []lang.Came{
			{At: 0.5, Kind: lang.CameCue, Name: "go", Values: []lang.Value{{Number: 64}, {Text: "loud"}}},
			{At: 0.51, Kind: lang.CameCue, Name: "go", Values: []lang.Value{{Number: 65}}},
			{At: 1.2345, Kind: lang.CameNote, Name: "keyboard", Channel: 1, Number: 72, Level: 0.7},
			{At: 1.4, Kind: lang.CameNote, Name: "keyboard", Channel: 1, Number: 72},
			{At: 2, Kind: lang.CameControl, Name: "Keyboard", Channel: 1, Number: 7, Level: 0.4},
			{At: 2, Kind: lang.CameCue, Name: "go", Values: []lang.Value{{Number: 67}}},
			{At: 2, Kind: "a kind to come"},
			{At: 7.77, Kind: lang.CameCue, Name: "go"},
			{At: 8, Kind: lang.CameNote, Name: "keyboard", Channel: 2, Number: 50, Level: 1},
		},
	},
	{
		Name: "threads, time and what is not heard yet",
		Code: `use_bpm 90
define :riff do |n|
  play_pattern_timed [n, n + 7, n + 12], [0.25, 0.1]
end
in_thread do
  4.times { play 40, release: 0.1; sleep 1.7 }
end
in_thread name: :named do
  6.times { riff 60; sleep 0.31 }
end
at [0.5, 2, 3.25], [70, 72, 74] do |n|
  play n
end
live_loop :warped do
  time_warp(0.1) { play 50 }
  time_warp(-0.2) { play 51 }
  with_swing 0.05 do play 52 end
  density(2) { sample :elec_tick; sleep 0.5 }
  with_fx :reverb, mix: 0.4 do |r|
    s = play 53, sustain: 2, note_slide: 1
    sleep 0.25
    control s, note: 60
    control r, mix: 0.8
  end
  stop if tick > 6
end
live_loop :bad do
  play 80
  sleep 0.9
  play nil.no_such_word if tick == 3
end
live_loop :stuck do
  play 81
  sleep 0.4
  loop { } if tick == 2
end
play :c5
sleep 2
play chord(:c4, :major7), pan: -0.5
`,
		Wrong: "use_bpm 90\nplay 60\nend\n",
	},
	{
		Name: "by chance",
		Code: `use_bpm 60
use_random_seed 42
%i[white pink light_pink dark_pink perlin].each_with_index do |source, i|
  in_thread do
    use_random_source source
    8.times do
      play rrand(40 + 10 * i, 50 + 10 * i), pan: rrand(-1, 1), amp: rand
      play [60, 62, 64].shuffle.first, amp: [0, 0.5].choose
      sleep [0.25, 0.5, 0.125].choose
    end
  end
end
live_loop :more do
  with_random_seed(7) { play (ring 60, 62, 64, 67).pick(2)[1] }
  sample :loop_amen, slice: dice(8), num_slices: 8 if spread(3, 8).tick
  sample (sample_names :elec).to_a.sample if one_in 4
  sleep 0.2
end
`,
	},
	{
		Name: "effects and changes",
		Code: `use_bpm 110
with_fx :reverb, room: 0.8 do |r|
  live_loop :lead do
    control r, mix: rrand(0, 0.5), mix_slide: 0.25
    with_fx :echo, phase: 0.25 do
      s = play 60 + tick, sustain: 1, note_slide: 0.5
      sleep 0.5
      control s, note: 72
      sleep 0.25
    end
  end
  in_thread { 6.times { sample :bd_tek; sleep 0.7 } }
end
live_loop :beat do
  with_fx(:lpf, cutoff: 90) { in_thread { sleep 0.1; sample :bd_tek } }
  sleep 1
end
`,
		Change: "live_loop :lead do\n  with_fx :slicer do\n    s = play 50\n    sleep 0.3\n    kill s\n  end\nend",
		Wrong:  "with_fx :reverb do\n",
	},
	{
		Name: "what it sends",
		Code: `use_bpm 100
use_midi_defaults channel: 2, port: "synth"
live_loop :keys do
  midi 60 + tick, 90, sustain: 0.7
  midi_cc 7, rrand(0, 127)
  play 40
  sleep 0.5
end
live_loop :clock do
  midi_clock_beat
  sleep 1
end
live_loop :osc do
  osc_send "localhost", 9000, "/step", tick, 0.5, "go", true
  osc "/own", 70
  sleep 0.75
end
live_loop :back do
  n, = sync "/osc*/own"
  play n
end
`,
		Change: "use_bpm 100\nlive_loop :keys do\n  midi_note_on 50\n  sleep 0.3\n  midi_note_off 50\n  play 41\n  sleep 0.2\nend",
		Wrong:  "midi 60 do\n",
	},
	{Name: "a great many", Seconds: 1, Code: "use_bpm 60\nlive_loop :flood do\n  play rrand(50, 90)\n  sleep 0.004\nend\n"},
}
