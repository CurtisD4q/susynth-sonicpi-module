package language_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/modwire"
)

// sentOf is what a set sends until a time, as "time bytes port" or "time address values port", each time in thousandths.
func sentOf(t *testing.T, r reader, to float64) (out []string) {
	t.Helper()
	g, err := r.Until(to, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range g.Events {
		s := fmt.Sprintf("%.0f ", 1000*e.At)
		switch {
		case !e.Sends():
			if e.Kind == lang.EventMistake || e.Kind == lang.EventSaid {
				out = append(out, fmt.Sprint(e.Line, " ", e.Text))
			}
			continue
		case e.SentWrong() != "" || e.Line == 0:
			t.Errorf("%+v: %s", e, e.SentWrong())
		case e.Kind == lang.EventMIDI:
			s += strings.Trim(fmt.Sprint(e.Bytes), "[]")
		default:
			s += e.Text
			for _, v := range e.Values {
				s += fmt.Sprintf(" %s:%v%s", v.Type, v.Number, v.Text)
			}
		}
		if e.Port != "" {
			s += " @" + e.Port
		}
		out = append(out, s)
	}
	return out
}

// sends is what a set alone sends in its first four seconds.
func sends(t *testing.T, code string) []string {
	t.Helper()
	r, shut := opens(t)
	defer shut()
	if m := run(t, r, lang.Run{Code: code}); len(m) != 0 {
		t.Errorf("%s: %v", code, m)
	}
	return sentOf(t, r, 4)
}

// What each word sends, as Sonic Pi's lang/midi.rb has it.
func TestTheMIDIThatIsSent(t *testing.T) {
	for _, c := range []struct{ code, want string }{
		{"midi_note_on :e3", "0 144 52 127"},
		{"midi_note_on 60.3, 50.5, channel: 3", "0 146 60 51"},
		{"midi_note_on :e3, vel_f: 0.8, port: 'foo'", "0 144 52 102 @foo"},
		{"midi_note_on 60, velocity: 7, port: ['a', 'b']", "0 144 60 7 @a, b"},
		{"midi_note_on 60, 1, channel: [1, 3, 3], port: '*'", "0 144 60 1|0 146 60 1"},
		{"midi_note_on 300, 300", "0 144 127 127"},
		{"midi_note_on :r", ""},
		{"midi_note_on 60, on: false", ""},
		{"midi_note_off 60", "0 128 60 127"},
		{"use_transpose 12\nuse_octave -1\nmidi_note_on 60, pitch: 2", "0 144 62 127"},
		{"use_bpm 120\nmidi 60, 90, sustain: 0.51", "0 144 60 90|250 128 60 127"},
		{"midi 60, sustain: 0, release_velocity: 5", "0 144 60 127|0 128 60 5"},
		{"midi :off, channel: 2", "0 177 123 0"},
		{"midi_cc 7, 100", "0 176 7 100"},
		{"midi_cc 7, val_f: 0.5", "0 176 7 64"},
		{"midi_poly_pressure 60, 3", "0 160 60 3"},
		{"midi_channel_pressure 50, chan: 16", "0 223 50"},
		{"midi_pc 5", "0 192 5"},
		{"midi_program_change 5", "0 192 5"},
		{"midi_pitch_bend", "0 224 0 64"},
		{"midi_pitch_bend 0", "0 224 0 0"},
		{"midi_pitch_bend 1", "0 224 127 127"},
		{"midi_pitch_bend delta_midi: 129", "0 224 1 1"},
		{"midi_sound_off channel: 1", "0 176 120 0"},
		{"midi_reset 3, channel: 1", "0 176 121 3"},
		{"midi_local_control_off", "0 176 122 0"},
		{"midi_local_control_on", "0 176 122 127"},
		{"midi_mode :mono, num_chans: 4", "0 176 126 4"},
		{"midi_start\nmidi_clock_tick\nsleep 0.5\nmidi_continue\nmidi_stop", "0 250|0 248|500 251|500 252"},
		{"midi_raw 176, 1, 2.4", "0 176 1 2"},
		{"use_midi_defaults channel: 4, port: 'x'\nmidi_cc 1, 2\nin_thread { midi_cc 3, 4 }\nuse_merged_midi_defaults channel: 5\nmidi_cc 5, 6\nwith_midi_defaults(channel: 2) { midi_cc 7, 8 }\nmidi_cc 9, 9",
			"0 179 1 2 @x|0 180 5 6 @x|0 177 7 8|0 180 9 9 @x|0 179 3 4 @x"},
	} {
		if got := strings.Join(sends(t, c.code), "|"); got != c.want {
			t.Errorf("%s\nsends %q, want %q", c.code, got, c.want)
		}
	}
	ticks := sends(t, "use_bpm 120\nmidi_clock_beat 2")
	if len(ticks) != 24 || ticks[0] != "0 248" || ticks[23] != "958 248" {
		t.Errorf("a clock of two beats is %q", ticks)
	}
	if got := sends(t, "midi_all_notes_off"); len(got) != 16 || got[15] != "0 191 123 0" {
		t.Errorf("all notes off is %q", got)
	}
	if got := sends(t, "midi_sysex 0xf0, 1, 0xf7"); len(got) != 1 || !strings.HasPrefix(got[0], "1 midi_sysex is not sent") {
		t.Errorf("of a sysex it says %q", got)
	}
}

func TestTheOSCThatIsSent(t *testing.T) {
	for _, c := range []struct{ code, want string }{
		{"use_osc 'localhost', 9000\nosc '/a', 1, 2.5, :go, '', true, false", "0 /a int:1 :2.5 text:0go text:0 true:0 false:0 @localhost:9000"},
		{"use_osc '192.168.1.2:4000'\nosc '/a'\nosc_send '::1', 4001, '/b'\nwith_osc('h', 7) { osc '/c' }", "0 /a @192.168.1.2:4000|0 /b @[::1]:4001|0 /c @h:7"},
		{"osc_send 'localhost', 9000, 'a'", "1 an OSC address starts with /, like \"/trigger/kick\""},
		{"osc '/a', [1]", "1 ArgumentError: OSC takes numbers, texts, true and false, and not [1]"},
		{"osc '/a', 0.0/0", "1 ArgumentError: OSC cannot send NaN"},
		{"osc_send 'localhost', 70000, '/a'", "1 ArgumentError: OSC port 70000 is not a port number"},
	} {
		got := strings.Join(sends(t, c.code), "|")
		if got = strings.Replace(got, "1 ArgumentError: an OSC", "1 an OSC", 1); got != c.want {
			t.Errorf("%s\nsends %q, want %q", c.code, got, c.want)
		}
	}
}

// OSC to Sonic Pi's own port, which is where it goes unless a set says, comes back as a cue, and nothing is sent.
func TestOSCToItselfIsACue(t *testing.T) {
	r := open(t)
	const set = "live_loop :a do\n  n, = sync '/osc*/go'\n  play n\nend\nsleep 0.5\nosc '/go', 61\nsleep 0.5\nosc_send '127.0.0.1', 4560, '/go', 62\n"
	run(t, r, lang.Run{Code: set})
	g, err := r.Until(2, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range g.Events {
		if e.Sends() || e.Kind == lang.EventMistake {
			t.Errorf("it gives %+v", e)
		}
		if e.Kind == lang.EventNote {
			got = append(got, fmt.Sprint(e.At, " ", e.Pitch))
		}
	}
	if want := []string{"0.5 61", "1 62"}; !slices.Equal(got, want) {
		t.Errorf("it plays %q, want %q", got, want)
	}
}

// A part that is stopped ends the note it gave, and one that was not given yet is neither begun nor ended.
func TestAStopLeavesNoMIDINoteSounding(t *testing.T) {
	r := open(t)
	run(t, r, lang.Run{Code: "live_loop :a do\n  midi 60, sustain: 0.81\n  sleep 1\nend"})
	sentOf(t, r, 0.5)
	if err := r.Stop(0.5, "a"); err != nil {
		t.Fatal(err)
	}
	if got := sentOf(t, r, 4); !slices.Equal(got, []string{"800 128 60 127"}) {
		t.Errorf("after a stop it sends %q", got)
	}
	r, shut := opens(t)
	defer shut()
	run(t, r, lang.Run{Code: "midi 61, sustain: 1\nsleep 5\nmidi 62"})
	if err := r.Stop(0, ""); err != nil {
		t.Fatal(err)
	}
	if got := sentOf(t, r, 8); len(got) != 0 {
		t.Errorf("stopped before it began it sends %q", got)
	}
}

func TestWhatIsNotSentIsAHint(t *testing.T) {
	r := open(t)
	a, err := r.Ask(modwire.Question{Ask: modwire.AskHints, Code: "midi 60\nosc '/a'\nmidi_sysex 1\n" +
		"use_osc 'localhost'\nosc_send '127.0.0.1', 4560, '/a'\n" + // as cues, in the set
		"use_osc 'localhost', 9000\nosc_send \"192.0.2.#{1 + 1}\", 4560, '/a'\nwith_osc('localhost:57110') { osc '/a' }"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range a.Mistakes {
		got = append(got, fmt.Sprint(m.Line, " ", strings.Fields(m.Text)[0]))
		if !m.Warning {
			t.Errorf("a hint is a mistake: %+v", m)
		}
	}
	if s := strings.Join(got, ", "); s != "3 midi_sysex, 6 OSC, 7 OSC, 8 OSC" {
		t.Errorf("the hints are %s: %+v", s, a.Mistakes)
	}
}
