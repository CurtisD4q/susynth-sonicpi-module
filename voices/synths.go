package voices

import (
	"maps"
	"slices"
)

// synths are the designs of Sonic Pi's names (designs.go). Each is as loud as Sonic Pi's
// own: nothing is brought to the level of another (voices.RunLevel, voicetest.Loudness).
var synths = map[string]nativeMaker{
	"beep":            newBeep,
	"sine":            newBeep,
	"mod_sine":        filtered(1, sineWave),
	"mod_beep":        filtered(1, sineWave),
	"saw":             filtered(0.8, sawWave),
	"mod_saw":         filtered(0.8, sawWave),
	"square":          filtered(0.8, squareWave),
	"pulse":           filtered(0.8, pulseWave),
	"mod_pulse":       filtered(0.8, pulseWave),
	"dpulse":          filtered(1.1, twoPulses),
	"tri":             filtered(1.4, triWave),
	"mod_tri":         filtered(1.5, triWave),
	"dtri":            filtered(1.1, two(lfTriBL, false)),
	"fm":              fmSynth(0.8),
	"mod_fm":          fmSynth(1),
	"dsaw":            filtered(1.1, two(sawBL, true)),
	"mod_dsaw":        filtered(1.3, two(sawBL, true)),
	"supersaw":        newSupersaw,
	"tb303":           newTB303,
	"zawa":            newZawa,
	"prophet":         newProphet,
	"growl":           newGrowl,
	"hollow":          newHollow,
	"dark_ambience":   newDarkAmbience,
	"subpulse":        newSubpulse,
	"winwood_lead":    newWinwoodLead,
	"bass_foundation": newBassFoundation,
	"bass_highend":    newBassHighend,
	"organ_tonewheel": newOrgan,
	"rodeo":           newRodeo,
	"pretty_bell":     newBellSynth([]bellPart{{1, 0.5, 1}, {4, 0.25, 0.5}, {6.8, 0.125, 0.25}}),
	"dull_bell":       newBellSynth([]bellPart{{0.56, 0.5, 1}, {1.19, 0.25, 0.5}, {3, 0.125, 0.25}, {3.76, 0.0625, 0.125}}),
	"piano":           newPiano,
	"pluck":           newPluck,
	"chipbass":        newChipbass,
	"chiplead":        newChiplead,
	"chipnoise":       newChipnoise,
	"noise":           noiseSynth(whiteSrc, 0.9),
	"pnoise":          noiseSynth(pinkSrc, 3),
	"bnoise":          noiseSynth(brownSrc, 1.2),
	"gnoise":          noiseSynth(graySrc, 1),
	"cnoise":          noiseSynth(clipSrc, 0.6),
}

// Names are the synths there are, in the order of their names.
func Names() []string { return slices.Sorted(maps.Keys(synths)) }

// Has reports whether there is a synth called name.
func Has(name string) bool {
	_, ok := synths[name]
	return ok
}

// Shape is the amplitude envelope's shape (SuperCollider's: 1 linear, 2
// exponential, 3 sine, 4 welch, 5 custom with a curve, 6 squared, 7
// cubed) that a synth has for an env_curve: option (given says it was given).
func Shape(name string, envCurve float64, given bool) (shape int, curve float64) {
	switch name {
	case "tb303":
		if !given {
			envCurve = 2
		}
		return 5, envCurve
	case "piano":
		if !given {
			envCurve = 1
		}
		return 5, envCurve
	case "organ_tonewheel":
		return 3, 0
	case "bass_foundation", "bass_highend", "winwood_lead", "rodeo":
		return 1, 0
	}
	if s := int(envCurve); given && s >= 1 && s <= 7 && s != 5 {
		return s, 0
	}
	return 1, 0
}
