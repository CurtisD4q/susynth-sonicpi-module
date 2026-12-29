package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/modwire"
	"github.com/CurtisD4q/susynth/kit/voicehelp"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/language/chance"
	"github.com/CurtisD4q/susynth-sonicpi-module/language/shut"
	notes "github.com/CurtisD4q/susynth-sonicpi-module/voices/play"
)

// The 34 examples that come with Sonic Pi, as the language here plays them, with Sonic Pi's tables of random numbers: each note, each
// effect and each change of one, once on Sonic Pi's compiled designs and once on this module's. What the module has not, for want of
// a licence, is left out of both. The mixers after them are not in it (go run ./against mixer).

const (
	examplesPage = "older/EXAMPLES-HERE.md"
	examplesLast = 120 // seconds of each, as in older/
	block        = 64
	runs         = 5 // of the sound of each: noise is another each time, on both sides
)

// notInIt is why a few differ by more, by their effects.
var notInIt = map[string]string{"bitcrusher": "`:bitcrusher`, whose sums are our own"}

func examples(s server, record bool) error {
	if s.sonicpi == "" || s.archive == "" || s.reader == "" {
		return errors.New("examples needs -sonicpi, a folder with Sonic Pi's etc (examples, buffers, samples, synthdefs), -archive, a samples.zip that go run ./samples made, and -reader, a reader.wasm that go run ./language/build made")
	}
	sum, err := os.ReadFile("language/shut/reader.sha256")
	if err != nil {
		return err
	}
	// put in as a person puts them in
	link := filepath.Join(s.work, chance.Folder)
	from, err := filepath.Abs(s.sonicpi)
	if err != nil {
		return err
	}
	if err := os.Symlink(from, link); err != nil {
		return err
	}
	tables := chance.Find(filepath.Join(s.work, "modules", "sonicpi", "helper"), "")
	if tables == nil || tables.Whose != chance.SonicPis {
		return errors.New("Sonic Pi's tables of random numbers are not in its etc/buffers")
	}
	samples, err := notes.OpenSamples(s.archive)
	if err != nil {
		return err
	}
	defer samples.Close()
	open := shut.Open(func() (string, error) { return s.reader, nil }, strings.TrimSpace(string(sum)), tables)
	own, err := askSonicPi(from, s.work)
	if err != nil {
		return err
	}
	sets, err := filepath.Glob(filepath.Join(s.sonicpi, "etc", "examples", "*", "*.rb"))
	if err != nil || len(sets) == 0 {
		return errors.Join(err, errors.New("there are no examples in etc/examples"))
	}
	var rows []string
	for _, set := range sets {
		name := filepath.Base(filepath.Dir(set)) + "/" + strings.TrimSuffix(filepath.Base(set), ".rb")
		if !strings.HasPrefix(name, s.only) {
			continue
		}
		code, err := os.ReadFile(set)
		if err != nil {
			return err
		}
		c, err := open(context.Background(), "")
		if err != nil {
			return err
		}
		src := notes.New(samples)
		got, err := eventsOf(c, string(code), src.Names())
		c.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		theirs, err := own.of(name)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		same := verdict(theirs, own.here(got.all))
		var h heard
		for run := range runs {
			y, ends, err := playedHere(notes.New(samples), got.events)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			x, err := s.playedThere(samples, got.events, ends)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			n := min(len(x), len(y))
			x, y = x[:n], y[:n]
			if keep := strings.ReplaceAll(name, "/", "-"); run == 0 {
				if err := errors.Join(s.keep(keep+"-sonicpi", x), s.keep(keep+"-here", y)); err != nil {
					return err
				}
			}
			h.add(x, y)
		}
		got.silent = h.silent
		cell := soundCell(got, h)
		fmt.Printf("%-32s %s; notes: %s\n", name, cell, same)
		rows = append(rows, fmt.Sprintf("| `%s` | %s | %s | %s |", name, same, cell, saidCell(got)))
	}
	if !record {
		return nil
	}
	return os.WriteFile(examplesPage, []byte(examplesHead+strings.Join(rows, "\n")+"\n"), 0o644)
}

const examplesHead = `# The 34 examples here

Each of the examples that come with Sonic Pi, as this module plays it: two minutes, with Sonic Pi's tables of random numbers put in. Written by
` + "`go run ./against -write examples`" + `, not by hand. Every column is of one set of files: the examples, the language, the designs and the samples of Sonic Pi 5.1.0, at ` + "`68a38d0`" + `.

- **Notes** are against Sonic Pi's own language, which ` + "`against/sonicpi.rb`" + ` runs with its server stood in for: each note, sample and effect with all of its options,
  each ` + "`control`" + `, and what is printed. A time is the same within 1.2 ms, and any other number within one part in 10,000 (or 0.0002). What differs is counted, and
  [README.md](README.md#the-language-here-against-sonic-pi-itself) says why.
- **Sound** is against Sonic Pi's own compiled synths, sample players and effects, given the notes, effects and changes of the language here and played
  by SuperCollider: how much louder or softer ours is as a whole, and in the third of an octave where it differs most, of those no more than 30 dB under the
  loudest. What the module leaves out is left out of both. Noise is another each time, on both sides, so each is played five times:
  the middle one is given, and in brackets the least and the most, where they are apart. A set with noise can be more than 1 dB apart in its lowest bands in one run. The mixers after them are measured apart (` + "`go run ./against mixer`" + `), and the limiter is not in it.
- **Left out, and what is said:** the synths and samples with no clear licence that the set asks for. Those are silent, nothing plays in their place, and
  susynth says so at the line, in these words.

To make it again: SuperCollider's scsynth 3.13 with its plug-ins (see ` + "`against/main.go`" + ` for the two that were built again), Ruby 3.3, a checkout of Sonic Pi at ` + "`68a38d0`" + `, and

` + "```sh" + `
go run ./language/build -o reader.wasm
go run ./samples -o samples.zip
go run ./against -write -sonicpi SONIC-PI -compiled SONIC-PI/etc/synthdefs/compiled -reader reader.wasm -archive samples.zip examples
` + "```" + `

| Example | Notes | Sound | Left out, and what is said |
| --- | --- | --- | --- |
`

// got is what the language gives of a set.
type given struct {
	events  []lang.Event
	all     []lang.Event // also what is left out, and what is printed
	said    []string     // of what is left out, in the words a person reads
	effects map[string]bool
	silent  bool // all that it plays is left out
}

func eventsOf(c interface {
	Ask(context.Context, []byte) ([]byte, error)
}, code string, names voicehelp.Names) (g given, err error) {
	l := modwire.Asked{Ask: modwire.Asker(func(q []byte) ([]byte, error) { return c.Ask(context.Background(), q) })}
	g.effects = map[string]bool{}
	say := func(line int, text string) {
		if text = strings.TrimSpace(text); !slices.ContainsFunc(g.said, func(s string) bool { return strings.HasSuffix(s, ": "+text) }) {
			g.said = append(g.said, fmt.Sprintf("line %d: %s", line, text))
		}
	}
	wrong, err := l.Run(lang.Run{Code: code, Voices: names.Voices, Samples: names.Samples})
	if err != nil {
		return g, err
	}
	for _, m := range wrong {
		say(m.Line, m.Text)
	}
	for upTo := 0.0; upTo < examplesLast; {
		u, err := l.Until(examplesLast, 0)
		if err != nil {
			return g, err
		}
		if len(u.Events) == 0 && u.UpTo <= upTo {
			return g, fmt.Errorf("it stands still at %g s", upTo)
		}
		upTo = u.UpTo
		g.all = append(g.all, u.Events...)
		for _, e := range u.Events {
			switch e.Kind {
			case lang.EventSaid:
				if strings.Contains(e.Text, "it is silent") {
					say(e.Line, e.Text)
				}
				continue
			case lang.EventMistake:
				return g, fmt.Errorf("line %d: %s", e.Line, e.Text)
			case lang.EventNote:
				if e.Drum != "" && !slices.Contains(names.Samples, e.Drum) || e.Drum == "" && !slices.Contains(names.Voices, e.Voice) {
					continue
				}
			case lang.EventEffect:
				g.effects[e.Voice] = true
			}
			g.events = append(g.events, e)
		}
	}
	return g, nil
}

func blockOf(at float64) int { return int(math.Floor(at*rate/block + 1e-6)) }

// ---- on this module's --------------------------------------------------------------------------

type opened struct {
	ev    lang.Event
	at    int // the block it is opened with
	ended bool
	order int
	of    map[string]*unit // for each part one of its own, as susynth has it
}

type unit struct {
	of    *opened
	fx    voicehelp.Effect
	into  *unit
	x     []float32
	last  int // the last block in which something played into it
	parts int // how many effects are open into it
	gone  bool
}

type voiced struct {
	v    voicehelp.Voice
	into *unit
}

// playedHere gives the sound of a set's events, and the block after which each effect has rung out.
func playedHere(src *notes.Source, events []lang.Event) ([][2]float32, map[int64]int, error) {
	p := src.Open(rate)
	makes := p.(voicehelp.Effects)
	out := make([][2]float32, examplesLast*rate)
	master := make([]float32, 2*block)
	fx, sounds, ends := map[int64]*opened{}, map[int64]voicehelp.Voice{}, map[int64]int{}
	var live []voiced
	var units []*unit
	var unitOf func(id int64, part string, now int) (*unit, error)
	unitOf = func(id int64, part string, now int) (*unit, error) {
		o := fx[id]
		if id == 0 || o == nil {
			return nil, nil
		}
		if u := o.of[part]; u != nil && !u.gone {
			return u, nil
		}
		e, err := makes.Effect(o.ev, int64(now-o.at)*block)
		if err != nil {
			return nil, err
		}
		u := &unit{of: o, fx: e, x: make([]float32, 2*block), last: now}
		if u.into, err = unitOf(o.ev.Into, part, now); err != nil {
			return nil, err
		}
		if u.into != nil {
			u.into.parts++
		}
		o.of[part] = u
		units = append(units, u)
		slices.SortStableFunc(units, func(a, b *unit) int { return cmp.Compare(b.of.order, a.of.order) }) // the inner first
		return u, nil
	}
	next := 0
	for b := range len(out) / block {
		for ; next < len(events) && blockOf(events[next].At) <= b; next++ {
			switch e := events[next]; e.Kind {
			case lang.EventEffect:
				fx[e.ID] = &opened{ev: e, at: b, order: next, of: map[string]*unit{}}
				ends[e.ID] = b
			case lang.EventEffectEnd:
				if o := fx[e.ID]; o != nil {
					o.ended = true
				}
			case lang.EventChange:
				if o := fx[e.ID]; o != nil {
					for _, u := range o.of {
						u.fx.Change(e.Options)
					}
					o.ev.Options = merged(o.ev.Options, e.Options)
				} else if v, ok := sounds[e.ID].(voicehelp.Changer); ok {
					v.Change(e.Options)
				}
			case lang.EventNote:
				v, err := p.Start(e)
				if err != nil {
					return nil, nil, err
				}
				u, err := unitOf(e.Into, e.Part, b)
				if err != nil {
					return nil, nil, err
				}
				sounds[e.ID] = v
				live = append(live, voiced{v, u})
			}
		}
		clear(master)
		left := live[:0]
		for _, n := range live {
			to := master
			if n.into != nil {
				to, n.into.last = n.into.x, b
			}
			if n.v.Make(to) {
				left = append(left, n)
			}
		}
		live = left
		keep := units[:0]
		for _, u := range units {
			u.fx.Process(u.x)
			to := master
			if u.into != nil {
				to = u.into.x
			}
			for i, x := range u.x {
				to[i] += x
			}
			clear(u.x)
			ends[u.of.ev.ID] = b
			if u.of.ended && u.parts == 0 && float64(b-u.last)*block > u.fx.Rings()*rate {
				if r, ok := u.fx.(voicehelp.Releaser); ok { // its memory is for the next
					r.Release()
				}
				if u.gone = true; u.into != nil {
					u.into.parts--
					u.into.last = max(u.into.last, b)
				}
				continue
			}
			keep = append(keep, u)
		}
		units = keep
		for i := range block {
			out[b*block+i] = [2]float32{master[2*i], master[2*i+1]}
		}
	}
	return out, ends, nil
}

// merged is options with others put in their place.
func merged(was, now []lang.Option) []lang.Option {
	out := slices.Clone(was)
	for _, o := range now {
		if i := slices.IndexFunc(out, func(w lang.Option) bool { return w.Name == o.Name }); i >= 0 {
			out[i] = o
		} else {
			out = append(out, o)
		}
	}
	return out
}

// ---- on Sonic Pi's -------------------------------------------------------------------------------

// playedThere gives the sound of the same events on Sonic Pi's compiled designs.
func (s server) playedThere(samples *notes.Samples, events []lang.Event, ends map[int64]int) ([][2]float32, error) {
	const (
		sounds  = 1 // the groups, in the order they are worked out in
		effects = 2
		first   = 1000 // the first node of a sound
	)
	score := []packet{{0, message("/g_new", int32(sounds), int32(1), int32(0), int32(effects), int32(1), int32(0))}}
	loaded, buffers := map[string]bool{}, map[string]int32{}
	load := func(design string) error {
		if loaded[design] {
			return nil
		}
		loaded[design] = true
		path, err := s.design(design)
		score = append(score, packet{0, message("/d_load", path)})
		return err
	}
	var free []int // buses, two sides each, that no effect has now
	for i := 1000; i >= 8; i -= 2 {
		free = append(free, i)
	}
	type busy struct{ bus, until int }
	var used []busy
	bus, node := map[int64]int{}, map[int64]int32{}
	out := func(e lang.Event) float64 { return float64(bus[e.Into]) } // 0: what is heard
	for i, e := range events {
		at, b := float64(blockOf(e.At)*block)/rate, blockOf(e.At)
		opt := map[string]float64{}
		for _, o := range e.Options {
			opt[o.Name] = o.Value
		}
		switch e.Kind {
		case lang.EventEffect:
			used = slices.DeleteFunc(used, func(u busy) bool {
				if u.until < b {
					free = append(free, u.bus)
				}
				return u.until < b
			})
			if len(free) == 0 {
				return nil, errors.New("too many effects at once")
			}
			design := "sonic-pi-fx_" + e.Voice
			if err := load(design); err != nil {
				return nil, err
			}
			opt["out_bus"] = out(e)
			bus[e.ID], free = free[len(free)-1], free[:len(free)-1]
			used = append(used, busy{bus[e.ID], ends[e.ID] + 2})
			opt["in_bus"] = float64(bus[e.ID])
			node[e.ID] = int32(first + i)
			// the last that is opened is worked out first: it can be in one before it
			score = append(score, packet{at, message("/s_new", append([]any{design, node[e.ID], int32(0), int32(effects)}, options(opt)...)...)},
				packet{float64((ends[e.ID]+1)*block) / rate, message("/n_free", node[e.ID])})
		case lang.EventChange:
			n, ok := node[e.ID]
			if !ok {
				continue
			}
			// that Sonic Pi has a change come 5 ms after its time, and the next 5 ms later, the language here gives already
			if opt["kill"] != 0 {
				score = append(score, packet{at, message("/n_free", n)})
				continue
			}
			score = append(score, packet{at, message("/n_set", append([]any{n}, options(opt)...)...)})
		case lang.EventNote:
			design := designOf(e.Voice)
			if e.Drum != "" {
				x, err := samples.Get(e.Drum)
				if err != nil {
					return nil, err
				}
				if _, ok := buffers[e.Drum]; !ok {
					buffers[e.Drum] = int32(len(buffers))
					score = append(score, packet{0, message("/b_allocRead", buffers[e.Drum], filepath.Join(s.sonicpi, "etc", "samples", e.Drum+".flac"), int32(0), int32(0))})
				}
				for _, k := range slices.Sorted(maps.Keys(opt)) { // the language has a name for a sample's filter that its players have not
					if strings.HasPrefix(k, "cutoff") {
						opt["lpf"+strings.TrimPrefix(k, "cutoff")] = opt[k]
						delete(opt, k)
					}
				}
				delete(opt, "index")
				design = "sonic-pi-" + playerOf(x.Right != nil, opt)
				opt["buf"] = float64(buffers[e.Drum])
			} else {
				opt["note"] = e.Pitch
			}
			if err := load(design); err != nil {
				return nil, err
			}
			opt["out_bus"] = out(e)
			node[e.ID] = int32(first + i)
			score = append(score, packet{at, message("/s_new", append([]any{design, node[e.ID], int32(1), int32(sounds)}, options(opt)...)...)})
		}
	}
	return s.perform(examplesLast, score, nil)
}

// ---- what is said of it ----------------------------------------------------------------------------

// heard is how far this module's sound is from Sonic Pi's, in dB, in each run.
type heard struct {
	whole        []float64
	bands        [][]float64 // of each third of an octave, each run's
	theirs, ours [][]float64 // how loud each is
	silent       bool
}

func (h *heard) add(there, here [][2]float32) {
	x, y := sound.Whole(there), sound.Whole(here)
	h.whole, h.silent = append(h.whole, y-x), x < -100 && y < -100
	a, b := sound.Bands(there), sound.Bands(here)
	if h.bands == nil {
		h.bands, h.theirs, h.ours = make([][]float64, len(a)), make([][]float64, len(a)), make([][]float64, len(a))
	}
	for i := range a {
		h.bands[i], h.theirs[i], h.ours[i] = append(h.bands[i], b[i]-a[i]), append(h.theirs[i], a[i]), append(h.ours[i], b[i])
	}
}

func middle(x []float64) float64 { return slices.Sorted(slices.Values(x))[len(x)/2] }

// widest is the third of an octave in which the two differ most in the middle run, of those that are not far under the loudest.
func (h *heard) widest() (band int) {
	top := math.Inf(-1)
	for i, x := range h.theirs {
		if m := middle(x); m > top {
			top, band = m, i // where nothing differs
		}
	}
	most := 0.0
	for i, d := range h.bands {
		if m := math.Abs(middle(d)); max(middle(h.theirs[i]), middle(h.ours[i])) > top-30 && m > most {
			most, band = m, i
		}
	}
	return band
}

func db(x float64) string {
	if math.Abs(x) < 0.05 {
		return "0.0 dB"
	}
	return fmt.Sprintf("%+.1f dB", x)
}

// ofRuns is the middle of the runs, with the least and the most where they are apart.
func ofRuns(x []float64) string {
	if lo, hi := db(slices.Min(x)), db(slices.Max(x)); lo != hi {
		return fmt.Sprintf("%s (%s to %s)", db(middle(x)), strings.TrimSuffix(lo, " dB"), strings.TrimSuffix(hi, " dB"))
	}
	return db(middle(x))
}

func soundCell(g given, h heard) string {
	if g.silent {
		return "**silent**: all that it plays is left out"
	}
	text, band := ofRuns(h.whole), h.widest()
	if d := ofRuns(h.bands[band]); d != "0.0 dB" {
		text += fmt.Sprintf("; %s at %.0f Hz", d, sound.Thirds()[band])
	}
	for _, name := range slices.Sorted(maps.Keys(g.effects)) {
		if why := notInIt[name]; why != "" {
			text += ". It has " + why
		}
	}
	return text
}

func saidCell(g given) string {
	if len(g.said) == 0 {
		return "nothing"
	}
	return strings.Join(g.said, "<br>")
}
