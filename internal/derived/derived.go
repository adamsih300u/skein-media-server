// Package derived is the one place the server writes files that cost worker
// time to make (ADR 0059). Nothing else touches the derived directory.
package derived

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// Store keeps made files under one root, by kind and item.
type Store struct{ root string }

// MinFree is the space a writer leaves on the disk. Postgres and the
// settings may share it: a full disk stops them, so work stops first.
const MinFree uint64 = 20 << 30

// Roomy says whether the disk has more than MinFree left. When the disk
// cannot be read, it says yes: the write then fails with its own error.
func (s *Store) Roomy() bool {
	free, err := s.Free()
	return err != nil || free > MinFree
}

// New returns a Store rooted at dir. The directory is made on first write.
func New(dir string) *Store { return &Store{root: dir} }

// dir is where one item's files of one kind live.
func (s *Store) dir(kind string, id uuid.UUID) string {
	h := id.String()
	return filepath.Join(s.root, kind, h[:2], h)
}

// Replace swaps an item's files of a kind for the given ones. A reader sees
// the old set or the new set, never a mix.
func (s *Store) Replace(kind string, id uuid.UUID, files map[string][]byte) error {
	final := s.dir(kind, id)
	next := final + ".new"
	if err := os.RemoveAll(next); err != nil {
		return err
	}
	if err := os.MkdirAll(next, 0o755); err != nil {
		return fmt.Errorf("derived store: %w", err)
	}
	for name, data := range files {
		if err := checkName(name); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(next, name), data, 0o644); err != nil {
			os.RemoveAll(next)
			return fmt.Errorf("derived store: %w", err)
		}
	}
	old := final + ".old"
	os.RemoveAll(old)
	if err := os.Rename(final, old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(next, final); err != nil {
		return err
	}
	return os.RemoveAll(old)
}

// Path returns the file's path, or os.ErrNotExist.
func (s *Store) Path(kind string, id uuid.UUID, name string) (string, error) {
	if err := checkName(name); err != nil {
		return "", os.ErrNotExist
	}
	p := filepath.Join(s.dir(kind, id), name)
	if _, err := os.Stat(p); err != nil {
		return "", err
	}
	return p, nil
}

// Remove deletes an item's files of a kind.
func (s *Store) Remove(kind string, id uuid.UUID) error {
	return os.RemoveAll(s.dir(kind, id))
}

func checkName(name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
		return fmt.Errorf("derived store: bad file name %q", name)
	}
	return nil
}
