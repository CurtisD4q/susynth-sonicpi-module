package voices

import (
	"maps"
	"slices"
)

// A synth is what one of Sonic Pi's names plays.
type synth struct {
	design nativeMaker // designs.go
	level  float32     // how far below Sonic Pi's level it sits, so that mixes stay clear of the limiter
	// even is the dB that brings it to beep's loudness with its own defaults
	// (the loudest moment of a note, BS.1770, averaged over C3, C4 and C5).
	// Played as they were, the older program's synths spanned 43 LU, so changing a synth
	// changed the mix.
	even float64
}

// ported is the level of all but a few: 12.9 dB below Sonic Pi's, so that Sonic
// Pi's balance between the designs is kept.
const ported = 0.226

var synths = map[string]synth{
	"beep": {design: newBeep, level: 0.248, even: -0.17},
	"sine": {design: newBeep, level: 0.248, even: -0.17}, // Sonic Pi's other name for beep

	"mod_sine":  {design: filtered(1, sineWave), level: ported, even: 0.83},
	"mod_beep":  {design: filtered(1, sineWave), level: ported, even: 0.83}, // its other name for mod_sine
	"saw":       {design: filtered(0.8, sawWave), level: ported, even: 4.43},
	"mod_saw":   {design: filtered(0.8, sawWave), level: ported, even: 4.19},
	"square":    {design: filtered(0.8, squareWave), level: ported, even: 0.58},
	"pulse":     {design: filtered(0.8, pulseWave), level: ported, even: 0.58},
	"mod_pulse": {design: filtered(0.8, pulseWave), level: ported, even: 0.51},
	"dpulse":    {design: filtered(1.1, twoPulses), level: ported, even: -0.23},
	"tri":       {design: filtered(1.4, triWave), level: ported, even: -0.60},
	"mod_tri":   {design: filtered(1.5, triWave), level: ported, even: -1.39},
	"dtri":      {design: filtered(1.1, two(lfTriBL)), level: ported, even: 0.40},
	"fm":        {design: newFM, level: ported, even: 1.20},
	"mod_fm":    {design: newFM, level: ported, even: 1.15},
	"dsaw":      {design: filtered(1.1, two(sawBL)), level: 0.237, even: 1.66},
	"mod_dsaw":  {design: filtered(1.1, two(sawBL)), level: 0.237, even: 1.66},

	"supersaw":        {design: newSupersaw, level: ported, even: 7.36},
	"tb303":           {design: newTB303, level: ported, even: 4.80},
	"zawa":            {design: newZawa, level: ported, even: 0.22},
	"prophet":         {design: newProphet, level: ported, even: 10.34},
	"growl":           {design: newGrowl, level: ported, even: 2.02},
	"hollow":          {design: newHollow, level: ported, even: 16.45},
	"subpulse":        {design: newSubpulse, level: ported, even: 5.37},
	"winwood_lead":    {design: newWinwoodLead, level: ported, even: 9.01},
	"bass_foundation": {design: newBassFoundation, level: ported, even: 6.77},
	"bass_highend":    {design: newBassHighend, level: ported, even: 1.42},
	"organ_tonewheel": {design: newOrgan, level: ported, even: 10.08},
	"rodeo":           {design: newRodeo, level: ported, even: -2.46},

	"pretty_bell": {design: newBellSynth([]bellPart{{1, 0.5, 1}, {4, 0.25, 0.5}, {6.8, 0.125, 0.25}}), level: ported, even: 5.67},
	"dull_bell": {design: newBellSynth([]bellPart{{0.56, 0.5, 1}, {1.19, 0.25, 0.5}, {3, 0.125, 0.25}, {3.76, 0.0625, 0.125}}),
		level: 0.447, even: 0.57},

	"chipbass":  {design: newChipbass, level: ported, even: 1.88},
	"chiplead":  {design: newChiplead, level: ported, even: 9.55},
	"chipnoise": {design: newChipnoise, level: ported, even: 4.91},

	"noise":  {design: noiseSynth(whiteSrc, 0.9), level: ported, even: 5.73},
	"pnoise": {design: noiseSynth(pinkSrc, 3), level: ported, even: 7.35},
	"bnoise": {design: noiseSynth(brownSrc, 1.2), level: ported, even: 4.06},
	"gnoise": {design: noiseSynth(graySrc, 1), level: ported, even: 1.68},
	"cnoise": {design: noiseSynth(clipSrc, 0.6), level: ported, even: 4.44},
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
