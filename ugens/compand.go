package ugens

import "math"

// CompanderGain is the gain that SuperCollider's Compander asks for at a level: (level/threshold) to the power of the
// slope less 1, with a slope of its own on each side of the threshold. It is not let over 100, nor is it ever not a number.
func CompanderGain(level, threshold, below, above float64) float64 {
	slope := below
	if level >= threshold {
		slope = above
	}
	if slope == 1 {
		return 1
	}
	g := math.Pow(level/max(threshold, 0), slope-1)
	switch {
	case math.IsNaN(g), level == 0 && g > 1: // silence stays as it is
		return 1
	case g < 1e-15:
		return 0
	}
	return min(g, 100)
}

// CompanderMost is the most gain for a block of sound whose loudest frame is peak. A level that is slow to rise
// (clamp_time) is still that of the quiet before as a sound begins, and with a slope below the threshold of less than 1 its
// gain would let the beginning through as a burst, many times as loud as it is to be. In SuperCollider it does. Here such a
// gain is no more than twice what the peak itself asks for: so nothing comes out at more than twice the threshold, or twice what it was.
func CompanderMost(peak, threshold, below, above float64) float64 {
	if peak == 0 {
		return 1
	}
	if peak >= threshold {
		return max(1, 2*CompanderGain(peak, threshold, 1, above))
	}
	return max(1, 2*CompanderGain(peak, threshold, below, above))
}
