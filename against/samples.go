package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth-sonicpi-module/against/sound"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
	"github.com/CurtisD4q/susynth-sonicpi-module/voices/voicetest"
)

// playerOf is the design that Sonic Pi plays a sample with (resolve_specific_sampler).
func playerOf(stereo bool, options map[string]float64) string {
	design := "mono_player"
	if stereo {
		design = "stereo_player"
	}
	for k := range options {
		for _, end := range []string{"_slide_shape", "_slide_curve", "_slide"} {
			k = strings.TrimSuffix(k, end)
		}
		if !slices.Contains([]string{"amp", "pan", "rate", "lpf", "hpf", "attack", "decay", "sustain", "release", "attack_level",
			"decay_level", "sustain_level", "env_curve"}, k) {
			return design
		}
	}
	return "basic_" + design
}

// samplePlayers plays a sound in many ways on Sonic Pi's sample players and on this module's, and, where
// there is a folder with Sonic Pi's samples, each of those once.
func samplePlayers(s server, record bool) error {
	const table = "voices/testdata/sonicpi-samples.tsv"
	var out strings.Builder
	out.WriteString("setting\tdB of each tenth of a second, left and right\n")
	both := map[bool]*voices.Sample{false: voicetest.TestSample(false), true: voicetest.TestSample(true)}
	files := map[bool]string{false: filepath.Join(s.work, "mono.wav"), true: filepath.Join(s.work, "stereo.wav")}
	for stereo, x := range both {
		sides := [][]float32{x.Left}
		if stereo {
			sides = append(sides, x.Right)
		}
		if err := writeWAVOf(files[stereo], x.Rate, sides); err != nil {
			return err
		}
	}
	compare := func(name string, p voicetest.SampleSetting, sample *voices.Sample, file string) (float64, [][2]float32, error) {
		design := playerOf(p.Stereo, p.Options)
		opt := map[string]float64{"amp": p.Amp, "pan": p.Pan, "buf": 0}
		maps.Copy(opt, p.Options)
		one := play{design: "sonic-pi-" + design, opt: opt}
		if p.Then != nil {
			one.set = []change{{voicetest.ThenAt, p.Then}}
		}
		x, err := s.render(voicetest.SampleSeconds, []play{one}, nil, []string{file})
		if err != nil {
			return 0, nil, err
		}
		y, err := p.Play(sample)
		if err != nil {
			return 0, nil, err
		}
		x = x[:min(len(x), len(y))]
		keep := strings.NewReplacer(" ", "-", ":", "").Replace(name)
		return sound.Apart(y, x), x, errors.Join(s.keep(keep+"-sonicpi", x), s.keep(keep+"-here", y))
	}
	for _, p := range voicetest.SampleSettings {
		db, x, err := compare(p.String(), p, both[p.Stereo], files[p.Stereo])
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		fmt.Printf("%7.1f dB  %s\n", db, p)
		fmt.Fprint(&out, p)
		for _, l := range sound.Levels(x) {
			fmt.Fprintf(&out, "\t%.1f", l)
		}
		out.WriteByte('\n')
	}
	if s.samples != "" {
		all, err := filepath.Glob(filepath.Join(s.samples, "*.flac"))
		if err != nil {
			return err
		}
		worst, which := -1000.0, ""
		for _, f := range all {
			b, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			x, err := voices.ReadSample(b)
			if err != nil {
				return fmt.Errorf("%s: %w", f, err)
			}
			name := strings.TrimSuffix(filepath.Base(f), ".flac")
			db, _, err := compare(name, voicetest.SampleSetting{Stereo: x.Right != nil, Amp: 1}, x, f)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			if db > worst {
				worst, which = db, name
			}
			if db > -60 {
				fmt.Printf("%7.1f dB  %s\n", db, name)
			}
		}
		fmt.Printf("%d of Sonic Pi's samples, played plainly: %.1f dB apart at most (%s)\n", len(all), worst, which)
	}
	if !record {
		return nil
	}
	return os.WriteFile(table, []byte(out.String()), 0o644)
}
