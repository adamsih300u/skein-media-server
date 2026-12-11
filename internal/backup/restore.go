package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Marker files in the backup directory (ADR 0060).
const (
	pendingFile = ".restore-pending"
	failedFile  = ".restore-failed"
	stageNew    = ".restore-new"
	stageOld    = ".restore-old"
)

// pending is the content of the pending marker.
type pending struct {
	Name string    `json:"name"`
	By   string    `json:"by"`
	At   time.Time `json:"at"`
}

// SkipDirs lists the folders of dataDir a backup leaves out: scratch, the
// cache and derived stores when they sit under dataDir, and restore staging.
func SkipDirs(dataDir string, stores ...string) []string {
	out := []string{"language", stageNew, stageOld}
	for _, p := range stores {
		if rel, err := filepath.Rel(dataDir, p); err == nil && rel != "." && !strings.HasPrefix(rel, "..") && !strings.Contains(rel, string(filepath.Separator)) {
			out = append(out, rel)
		}
	}
	return out
}

// Stage checks the archive, makes a before-restore backup and writes the
// marker. The caller then ends the process; Apply runs at the next start.
func (s *Service) Stage(ctx context.Context, name, by string) error {
	in, err := s.Store.Get(name)
	if err != nil {
		return err
	}
	if !s.Restorable(in) {
		return ErrTooNew
	}
	if _, err := s.Create(ctx, BeforeRestore); err != nil {
		return fmt.Errorf("safety backup: %w", err)
	}
	raw, _ := json.Marshal(pending{Name: name, By: by, At: time.Now().UTC()})
	os.Remove(filepath.Join(s.Store.dir, failedFile))
	return os.WriteFile(filepath.Join(s.Store.dir, pendingFile), raw, 0o644)
}

// LastFailure is why the last restore failed, or "".
func (s *Store) LastFailure() string {
	raw, err := os.ReadFile(filepath.Join(s.dir, failedFile))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

// Apply runs a staged restore. Call it before the database pool opens. It
// returns false when nothing was staged. On failure it records the reason,
// removes the marker and returns the error; the server then starts on what
// state exists.
func Apply(ctx context.Context, store *Store, db Database, dataDir string, skip []string) (bool, error) {
	marker := filepath.Join(store.dir, pendingFile)
	raw, err := os.ReadFile(marker)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var p pending
	err = json.Unmarshal(raw, &p)
	if err == nil {
		err = apply(ctx, store, db, p.Name, dataDir, skip)
	}
	os.Remove(marker)
	if err != nil {
		msg := fmt.Sprintf("restore of %s failed: %v", p.Name, err)
		os.WriteFile(filepath.Join(store.dir, failedFile), []byte(msg), 0o644)
		return true, errors.New(msg)
	}
	os.Remove(filepath.Join(store.dir, failedFile))
	return true, nil
}

// Restore applies an archive now, for `skein restore` on a stopped server.
func Restore(ctx context.Context, store *Store, db Database, name, dataDir string, skip []string) error {
	return apply(ctx, store, db, name, dataDir, skip)
}

func apply(ctx context.Context, store *Store, db Database, name, dataDir string, skip []string) error {
	path, err := store.Path(name)
	if err != nil {
		return err
	}
	if err := verifyFile(path); err != nil {
		return err
	}
	work, err := os.MkdirTemp(store.dir, ".work-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	dump := filepath.Join(work, dumpEntry)
	staged := filepath.Join(dataDir, stageNew)
	os.RemoveAll(staged)
	defer os.RemoveAll(staged)
	if err := extractFile(path, dump, staged); err != nil {
		return err
	}
	if err := db.Restore(ctx, dump); err != nil {
		return err
	}
	return swapConfig(dataDir, staged, skip)
}

// swapConfig moves the staged files in place of the current ones. A failure
// puts the old files back.
func swapConfig(dataDir, staged string, skip []string) error {
	old := filepath.Join(dataDir, stageOld)
	os.RemoveAll(old)
	if err := os.MkdirAll(old, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(old)
	keep := append(append([]string{}, skip...), stageNew, stageOld)
	current, err := os.ReadDir(dataDir)
	if err != nil {
		return err
	}
	var moved []string
	undo := func() {
		for _, n := range moved {
			os.RemoveAll(filepath.Join(dataDir, n))
			os.Rename(filepath.Join(old, n), filepath.Join(dataDir, n))
		}
	}
	for _, e := range current {
		if skipped(e.Name(), keep) {
			continue
		}
		if err := os.Rename(filepath.Join(dataDir, e.Name()), filepath.Join(old, e.Name())); err != nil {
			undo()
			return err
		}
		moved = append(moved, e.Name())
	}
	fresh, err := os.ReadDir(staged)
	if err != nil {
		undo()
		return err
	}
	for _, e := range fresh {
		if err := os.Rename(filepath.Join(staged, e.Name()), filepath.Join(dataDir, e.Name())); err != nil {
			undo()
			return err
		}
		moved = append(moved, e.Name())
	}
	return nil
}

func verifyFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = Verify(f)
	return err
}

func extractFile(path, dumpTo, configTo string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return extract(f, dumpTo, configTo)
}
