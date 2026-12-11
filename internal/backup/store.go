package backup

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/adamsih300u/skein/internal/diskfree"
)

// keepBeforeRestore is how many safety backups stay. They do not count
// against the admin's keep number, so a restore never pushes out a nightly.
const keepBeforeRestore = 3

// Store is the backup directory.
type Store struct{ dir string }

// NewStore returns a Store over dir. The directory is made on first write.
func NewStore(dir string) *Store { return &Store{dir: dir} }

// Dir is the directory.
func (s *Store) Dir() string { return s.dir }

// Free is the space left on the backup disk.
func (s *Store) Free() (uint64, error) { return diskfree.Free(s.dir) }

// Path returns the archive's path, or ErrNotFound.
func (s *Store) Path(name string) (string, error) {
	if !ValidName(name) {
		return "", ErrBadName
	}
	p := filepath.Join(s.dir, name)
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		return "", ErrNotFound
	}
	return p, nil
}

// Get returns one archive.
func (s *Store) Get(name string) (Info, error) {
	p, err := s.Path(name)
	if err != nil {
		return Info{}, err
	}
	st, err := os.Stat(p)
	if err != nil {
		return Info{}, err
	}
	meta, err := s.meta(p)
	if err != nil {
		return Info{}, err
	}
	return Info{Name: name, Size: st.Size(), Meta: meta}, nil
}

// List returns the kept archives, newest first. An archive that fails its
// check is left out.
func (s *Store) List() ([]Info, error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Info
	for _, e := range entries {
		if !ValidName(e.Name()) {
			continue
		}
		if info, err := s.Get(e.Name()); err == nil {
			out = append(out, info)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// meta reads the .json beside an archive. A missing one is rebuilt from the
// archive and marked as uploaded.
func (s *Store) meta(archive string) (Meta, error) {
	raw, err := os.ReadFile(archive + ".json")
	var m Meta
	if err == nil && json.Unmarshal(raw, &m) == nil && m.Format == formatVersion {
		return m, nil
	}
	f, err := os.Open(archive)
	if err != nil {
		return Meta{}, err
	}
	defer f.Close()
	man, err := Verify(f)
	if err != nil {
		return Meta{}, err
	}
	m = Meta{Manifest: man, Kind: Uploaded}
	return m, writeMeta(archive, m)
}

func writeMeta(archive string, m Meta) error {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(archive+".json", raw, 0o644)
}

// Add stores an uploaded archive under name after Verify passes. A failed
// check removes it.
func (s *Store) Add(name string, r io.Reader) (Info, error) {
	if !ValidName(name) {
		return Info{}, ErrBadName
	}
	final := filepath.Join(s.dir, name)
	if _, err := os.Stat(final); err == nil {
		return Info{}, ErrExists
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return Info{}, err
	}
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return Info{}, err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, r); err != nil {
		tmp.Close()
		return Info{}, fmt.Errorf("upload: %w", err)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		tmp.Close()
		return Info{}, err
	}
	man, err := Verify(tmp)
	tmp.Close()
	if err != nil {
		return Info{}, err
	}
	if err := os.Rename(tmp.Name(), final); err != nil {
		return Info{}, err
	}
	if err := writeMeta(final, Meta{Manifest: man, Kind: Uploaded}); err != nil {
		return Info{}, err
	}
	return s.Get(name)
}

// Delete removes an archive and its .json.
func (s *Store) Delete(name string) error {
	p, err := s.Path(name)
	if err != nil {
		return err
	}
	os.Remove(p + ".json")
	return os.Remove(p)
}

// Prune keeps the newest keep archives and the newest few safety backups,
// and deletes the rest.
func (s *Store) Prune(keep int) error {
	list, err := s.List()
	if err != nil {
		return err
	}
	kept, safety := 0, 0
	for _, in := range list {
		if in.Kind == BeforeRestore {
			if safety++; safety <= keepBeforeRestore {
				continue
			}
		} else if kept++; kept <= keep {
			continue
		}
		if err := s.Delete(in.Name); err != nil {
			return err
		}
	}
	return nil
}

// cleanScratch removes leftovers of an interrupted run.
func (s *Store) cleanScratch() {
	entries, _ := os.ReadDir(s.dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".upload-") || strings.HasPrefix(e.Name(), ".work-") || strings.HasSuffix(e.Name(), ".partial") {
			os.RemoveAll(filepath.Join(s.dir, e.Name()))
		}
	}
}
