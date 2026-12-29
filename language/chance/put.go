package chance

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// A person can have a set play the notes it plays in Sonic Pi, with the tables of a Sonic Pi of
// their own. Sonic Pi's page names no licence for its tables, so this module has none of them and fetches none:
// it reads those that are on the computer already.

// Folder is what the folder is called that a person can put Sonic Pi's tables in. It is beside
// the folder that has susynth's modules.
const Folder = "sonicpi-tables"

// files are what Sonic Pi calls each table.
var files = map[string]string{"white": "rand-stream.wav", "pink": "rand-stream-pink.wav", "light_pink": "rand-stream-light-pink.wav",
	"dark_pink": "rand-stream-dark-pink.wav", "perlin": "rand-stream-perlin.wav"}

// sonicPis are the SHA-256 of the numbers in each of Sonic Pi's (at 68a38d0): by them a table is known for Sonic Pi's,
// wherever it is found. They are sums, and nothing of the tables.
var sonicPis = map[string]string{
	"white":      "72c533e72f4360dfcfea686e615aacb152c98e1ce54ea30cffb434f330c95fa3",
	"pink":       "4af4f439cdade2f1b0514241651993263b1caf6b4fe449d1a06cbd0efbfab816",
	"light_pink": "a8ba1c88c33c4311bb219dce78e7f55a3993acd5ef692049eae8ecdb54510ed8",
	"dark_pink":  "fe61801ea8570974f8e626264b05ef22ee0e953494d1e9decf8eeed970d92d86",
	"perlin":     "aba9d25c345c4c2c0a38869905a4b0a27a13f4a2b21b639fcc7e717e18ad6e9d",
}

// Whose tables are, in the words the language is told.
const (
	SonicPis = "sonic-pi" // Sonic Pi's own
	Others   = "others"   // of the right form, and not those this module knows
	Faulty   = "faulty"   // there is a folder of them, and they cannot be read: the module's own play
)

// Tables are those that play in place of the module's own.
type Tables struct {
	Whose   string
	numbers map[string][]byte // by Names, as Table gives them
}

// Of are tables in the form that Table gives them, one for each of Names.
func Of(numbers map[string][]byte) (*Tables, error) {
	t := &Tables{Whose: SonicPis, numbers: numbers}
	for _, name := range Names {
		if len(numbers[name]) != 2*Len {
			return nil, fmt.Errorf("the table %s has %d bytes, and not %d", name, len(numbers[name]), 2*Len)
		}
		if fmt.Sprintf("%x", sha256.Sum256(numbers[name])) != sonicPis[name] {
			t.Whose = Others
		}
	}
	return t, nil
}

// Question is what the language is told of them: whose they are.
func (t *Tables) Question() []byte { return []byte("tables\t" + t.Whose) }

// Table is one of them, as the module's own is given by Table; nil where they are Faulty.
func (t *Tables) Table(name string) []byte { return t.numbers[name] }

// Find gives the tables there are on this computer for the program self (a helper in susynth's folder of modules), or
// nil: then the module's own play. First is the folder that a person puts them in (Folder), which can be a link, and can be
// Sonic Pi's own folder as a whole. What is there and is no set of tables is said (Faulty), and not passed over. Then come the places
// where Sonic Pi is when it is installed. There only tables that are Sonic Pi's to the last bit count.
func Find(self, home string) *Tables {
	if modules := filepath.Dir(filepath.Dir(self)); filepath.Base(modules) == "modules" {
		dir := filepath.Join(filepath.Dir(modules), Folder)
		if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
			t, err := read(dir)
			if err != nil {
				return &Tables{Whose: Faulty}
			}
			return t
		}
	}
	for _, dir := range installed(home) {
		if t, err := read(dir); err == nil && t.Whose == SonicPis {
			return t
		}
	}
	return nil
}

// installed are the folders that Sonic Pi's packages for Linux put it in: its own .deb (app/linux-deb.sh, INSTALL_ROOT), and
// Flathub's, whose manifest has it in /app/sonic-pi, for everyone or for one person.
func installed(home string) []string {
	const flathubs = "flatpak/app/net.sonic_pi.SonicPi/current/active/files/sonic-pi"
	out := []string{"/usr/lib/sonic-pi", "/var/lib/" + flathubs}
	if filepath.IsAbs(home) {
		out = append(out, filepath.Join(home, ".local/share", flathubs))
	}
	return out
}

// read reads the five tables in a folder, or in etc/buffers in it.
func read(dir string) (*Tables, error) {
	if _, err := os.Stat(filepath.Join(dir, files[Names[0]])); err != nil {
		dir = filepath.Join(dir, "etc", "buffers")
	}
	numbers := map[string][]byte{}
	for _, name := range Names {
		b, err := readFile(filepath.Join(dir, files[name]))
		if err != nil {
			return nil, err
		}
		if numbers[name], err = numbersOf(b); err != nil {
			return nil, fmt.Errorf("%s: %w", files[name], err)
		}
	}
	return Of(numbers)
}

// mostFile is the most that a table's file may have: the numbers, and a head.
const mostFile = 2*Len + 1<<16

func readFile(path string) ([]byte, error) {
	// asked before it is opened: to open what is no file can wait for ever
	if st, err := os.Stat(path); err != nil {
		return nil, err
	} else if !st.Mode().IsRegular() || st.Size() > mostFile {
		return nil, fmt.Errorf("%s is no table", filepath.Base(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, mostFile+1))
	if err == nil && len(b) > mostFile {
		err = fmt.Errorf("%s is no table", filepath.Base(path))
	}
	return b, err
}

// numbersOf are the numbers in a WAV file of the form that Sonic Pi's tables have: one side, whole numbers of 16 bits, 44100 a
// second, and as many as a table has.
func numbersOf(b []byte) ([]byte, error) {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, errors.New("it is no WAV file")
	}
	known := false
	for b = b[12:]; len(b) >= 8; {
		name, size := string(b[:4]), int64(binary.LittleEndian.Uint32(b[4:]))
		b = b[8:]
		if size > int64(len(b)) {
			return nil, errors.New("it is cut short")
		}
		part := b[:size]
		switch name {
		case "fmt ":
			if known = len(part) >= 16 && bytes.Equal(part[:16], []byte{1, 0, 1, 0, 0x44, 0xac, 0, 0, 0x88, 0x58, 1, 0, 2, 0, 16, 0}); !known {
				return nil, errors.New("its sound is of another form")
			}
		case "data":
			if !known || size != 2*Len {
				return nil, fmt.Errorf("it has %d bytes of numbers, and a table has %d", size, 2*Len)
			}
			return part, nil
		}
		b = b[min(int64(len(b)), size+size%2):]
	}
	return nil, errors.New("it has no numbers")
}
