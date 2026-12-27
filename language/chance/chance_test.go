package chance

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// The tables are what they were: another table is other notes in every set that
// leaves something to chance.
func TestTheTablesAreWhatTheyWere(t *testing.T) {
	for name, want := range map[string]string{
		"white":      "2308d1ea85295e8eed3ac65dbd750f41bb11be564bf2b5be8b52f960f1d46000",
		"pink":       "56919b63b91b56ddbb0172a002fe4e14ac20b67ca776eb9cbf127ab7a87d6f41",
		"light_pink": "026e9bd687fd8fcee5ffb81d98c69f4d3e1637ba03ff212826060e2db5eba43d",
		"dark_pink":  "65860b41446de95fcb3542c8dcb04c18197c9eb0a8e93a2532a2880b25de1346",
		"perlin":     "f16d3b79f68d89f8397ca8ff3c57d1255b691726ceae0f9629acd66d9f6848ba",
	} {
		if got := fmt.Sprintf("%x", sha256.Sum256(Table(name))); got != want {
			t.Errorf("%s: %s", name, got)
		}
	}
	if Table("green") != nil {
		t.Error("there is a table of a name that is none")
	}
}

// Every table goes over the whole of 0 to 1, and stands nowhere in particular.
func TestTheTablesAreNoise(t *testing.T) {
	for _, name := range Names {
		b := Table(name)
		if len(b) != 2*Len {
			t.Fatalf("%s: %d bytes", name, len(b))
		}
		sum, lo, hi := 0, 1<<15, 0
		for i := 0; i < len(b); i += 2 {
			v := int(b[i]) | int(b[i+1])<<8
			sum, lo, hi = sum+v, min(lo, v), max(hi, v)
		}
		if mean := float64(sum) / Len / 32768; lo > 10 || hi < 32757 || hi > 32767 || mean < 0.45 || mean > 0.55 {
			t.Errorf("%s: from %d to %d, %.3f in the middle", name, lo, hi, mean)
		}
	}
}
