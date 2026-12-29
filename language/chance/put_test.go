package chance

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// other is a table that is none of the module's own.
func other(name string) []byte {
	b := slices.Clone(Table(name))
	for i := range b {
		if i%2 == 0 {
			b[i] ^= 0x55
		}
	}
	return b
}

// wav is numbers as a WAV file, with extra before them.
func wav(sides uint16, extra string, numbers []byte) []byte {
	b := []byte("RIFF\x00\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00")
	b = binary.LittleEndian.AppendUint16(b, sides)
	b = append(b, 0x44, 0xac, 0, 0, 0x88, 0x58, 1, 0, 2, 0, 16, 0)
	b = append(b, extra...)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(numbers)))
	b = append(b, numbers...)
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	return b
}

// put writes five tables to a folder.
func put(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, file := range files {
		if err := os.WriteFile(filepath.Join(dir, file), wav(1, "", other(name)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// sonicPisAre has the tables of other be known for Sonic Pi's: those are not in this repository.
func sonicPisAre(t *testing.T) {
	was := maps.Clone(sonicPis)
	t.Cleanup(func() { sonicPis = was })
	sonicPis = map[string]string{}
	for _, name := range Names {
		sonicPis[name] = fmt.Sprintf("%x", sha256.Sum256(other(name)))
	}
}

func whose(t *Tables) string {
	if t == nil {
		return "the module's"
	}
	return t.Whose
}

// A person's tables are found in the folder beside susynth's modules, as five files, as Sonic Pi's own folder or as a link to it, and
// else where Sonic Pi is installed. There they have to be Sonic Pi's to the last bit.
func TestAPersonsTablesAreFound(t *testing.T) {
	data, home := t.TempDir(), t.TempDir()
	self := filepath.Join(data, "modules", "sonicpi", "helper")
	theirs := filepath.Join(home, ".local/share/flatpak/app/net.sonic_pi.SonicPi/current/active/files/sonic-pi")
	own := filepath.Join(data, Folder)
	is := func(want, when string) {
		t.Helper()
		if got := whose(Find(self, home)); got != want {
			t.Errorf("%s: %s, and not %s", when, got, want)
		}
	}
	if Find("/nowhere/helper", "") != nil && whose(Find("/nowhere/helper", "")) != SonicPis {
		t.Error("something is found nowhere")
	}
	if _, err := os.Stat("/usr/lib/sonic-pi/etc/buffers"); err == nil {
		t.Skip("Sonic Pi is installed on this computer")
	}
	is("the module's", "nothing is there")
	put(t, filepath.Join(theirs, "etc", "buffers"))
	is("the module's", "a Sonic Pi with tables that are not known")
	put(t, own)
	is(Others, "tables of a person's own")
	sonicPisAre(t)
	is(SonicPis, "Sonic Pi's five files")
	os.RemoveAll(own)
	is(SonicPis, "installed")
	if err := os.Symlink(theirs, own); err != nil {
		t.Fatal(err)
	}
	is(SonicPis, "a link to Sonic Pi's folder")
	os.Remove(own)
	os.Mkdir(own, 0o755)
	is(Faulty, "an empty folder, though Sonic Pi is installed")
	if got := Find("/elsewhere/helper", home); whose(got) != SonicPis {
		t.Errorf("a helper that is in no folder of modules: %s", whose(got))
	}
}

// A file that is no table is refused, whatever it is, and none that is too large is read.
func TestWhatIsNoTableIsRefused(t *testing.T) {
	good := other("pink")
	for name, b := range map[string][]byte{
		"empty": nil, "words": []byte("not a table"), "two sides": wav(2, "", good), "short": wav(1, "", good[:len(good)-2]), "long": wav(1, "", append(slices.Clone(good), 0, 0)),
		"cut": wav(1, "", good)[:1000], "no form": append([]byte("RIFF\x00\x00\x00\x00WAVEdata\x10\x5d\x0d\x00"), good...), "large": make([]byte, mostFile+1),
		"a part too long": wav(1, "LIST\xff\xff\xff\xff", good), "no numbers": wav(1, "", good)[:36],
	} {
		dir := t.TempDir()
		put(t, dir)
		os.WriteFile(filepath.Join(dir, files["perlin"]), b, 0o644)
		if got, err := read(dir); err == nil {
			t.Errorf("%s: it is taken as %s", name, whose(got))
		}
	}
	dir := t.TempDir()
	put(t, dir)
	os.Remove(filepath.Join(dir, files["white"]))
	os.Mkdir(filepath.Join(dir, files["white"]), 0o755)
	if _, err := read(dir); err == nil {
		t.Error("a folder is taken as a table")
	}
	put(t, t.TempDir())
	got, err := numbersOf(wav(1, "LIST\x03\x00\x00\x00abc\x00", good))
	if err != nil || !bytes.Equal(got, good) {
		t.Errorf("with something else before its numbers: %v", err)
	}
	if _, err := Of(map[string][]byte{"white": good}); err == nil {
		t.Error("one table is taken for five")
	}
}

// What the language is told of them names no folder, and the tables are as they were in the files.
func TestWhatIsToldOfTheTables(t *testing.T) {
	dir := t.TempDir()
	put(t, dir)
	got, err := read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if q := string(got.Question()); q != "tables\tothers" {
		t.Errorf("%q", q)
	}
	for _, name := range Names {
		if !bytes.Equal(got.Table(name), other(name)) {
			t.Errorf("%s is not as it was", name)
		}
	}
	if (&Tables{Whose: Faulty}).Table("white") != nil {
		t.Error("there are numbers where none could be read")
	}
}
