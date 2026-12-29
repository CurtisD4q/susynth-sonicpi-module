package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// Where Sonic Pi's own language did not play a set to its end, that is said, and there is nothing to count.
func TestASetThatStoppedEarlyIsNotCounted(t *testing.T) {
	var s sonicPis
	const wrote = `{"sets": {"a/whole": {"how": "limit", "at": 120, "events": [{"t": 1, "k": "said", "v": "x"}]}, "a/over": {"how": "idle", "at": 3, "events": []},
		"a/early": {"how": "stopped early", "at": 17.5, "events": [{"t": 1, "k": "said", "v": "x"}]}}}`
	if err := json.Unmarshal([]byte(wrote), &s); err != nil {
		t.Fatal(err)
	}
	for set, want := range map[string]string{"a/whole": "", "a/over": "", "a/early": "stopped at 17.5 of 120 seconds", "a/none": "has not played it"} {
		got, err := s.of(set)
		if want == "" && err != nil || want != "" && (err == nil || len(got) > 0 || !strings.Contains(err.Error(), set) || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %d things, %v; want %q", set, len(got), err, want)
		}
	}
}

// Of the runs of a sound the middle one is given, with how far they are apart.
func TestTheMiddleOfTheRuns(t *testing.T) {
	for want, x := range map[string][]float64{"0.0 dB (-1.8 to +0.6)": {0.6, -1.8, 0.01, -0.3, 0.2}, "+0.3 dB": {0.31, 0.28, 0.3, 0.29, 0.33}, "0.0 dB": {0.01, -0.04, 0, 0.02, 0.03}} {
		if got := ofRuns(x); got != want {
			t.Errorf("%v: %q, want %q", x, got, want)
		}
	}
}
