package play

import (
	"archive/zip"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"

	"github.com/CurtisD4q/susynth-sonicpi-module/voices"
)

// ArchiveName is the file of samples that lies beside the helper. susynth holds it to the
// SHA-256 that module.json gives each time it starts the helper.
const ArchiveName = "samples.zip"

// mostKept is how many float32 values of samples are kept once they are read: 192 MB. All 195 are
// more than that, and few sets play many. One that is let go is read again.
var mostKept = 48 << 20

// mostFile is the most bytes a sample's file may have.
const mostFile = 32 << 20

// Samples are the sounds of an archive, each read when a note first asks for it.
type Samples struct {
	files  map[string]*zip.File
	names  []string
	closer io.Closer

	mu   sync.Mutex
	have map[string]*recording
	size int
	used uint64 // counts the asking, to tell which was asked for longest ago
}

type recording struct {
	once sync.Once
	s    *voices.Sample
	err  error
	used uint64
	size int // 0 until it is read
}

// OpenSamples opens the archive that go run ./samples makes: a FLAC file for each sample,
// called as Sonic Pi has it.
func OpenSamples(file string) (*Samples, error) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("the samples: %w", err)
	}
	s := &Samples{files: map[string]*zip.File{}, have: map[string]*recording{}, closer: z}
	for _, f := range z.File {
		if name, ok := strings.CutSuffix(f.Name, ".flac"); ok && f.UncompressedSize64 <= mostFile {
			s.files[name] = f
			s.names = append(s.names, name)
		}
	}
	slices.Sort(s.names)
	return s, nil
}

// Close lets the archive go.
func (s *Samples) Close() error { return s.closer.Close() }

// Names are the samples there are, sorted.
func (s *Samples) Names() []string {
	if s == nil {
		return nil
	}
	return s.names
}

// Get is a sample by its name. It may read its file. It can be asked from several threads at once.
func (s *Samples) Get(name string) (*voices.Sample, error) {
	if s == nil || s.files[name] == nil {
		return nil, fmt.Errorf("the sample :%s does not exist", name)
	}
	s.mu.Lock()
	r := s.have[name]
	if r == nil {
		r = &recording{}
		s.have[name] = r
	}
	s.used++
	r.used = s.used
	s.mu.Unlock()
	r.once.Do(func() {
		if r.s, r.err = read(s.files[name]); r.err != nil {
			r.err = fmt.Errorf("the sample :%s cannot be read: %w", name, r.err)
			return
		}
		s.keep(r)
	})
	return r.s, r.err
}

// keep counts a sample that was read, and lets those go that were asked for longest ago where there
// are too many. What plays one still has it.
func (s *Samples) keep(r *recording) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.size = len(r.s.Left) + len(r.s.Right)
	s.size += r.size
	for s.size > mostKept {
		oldest := ""
		for name, x := range s.have {
			if x != r && x.size > 0 && (oldest == "" || x.used < s.have[oldest].used) {
				oldest = name
			}
		}
		if oldest == "" {
			return
		}
		s.size -= s.have[oldest].size
		delete(s.have, oldest)
	}
}

func read(f *zip.File) (*voices.Sample, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, mostFile+1))
	if err != nil {
		return nil, err
	}
	return voices.ReadSample(b)
}
