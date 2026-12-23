package subtitles

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// version names one state of a video file. A changed file is a new version.
type version struct{ file, state string }

func versionOf(path string) (version, error) {
	st, err := os.Stat(path)
	if err != nil {
		return version{}, err
	}
	sum := sha256.Sum256([]byte(path))
	return version{
		file:  hex.EncodeToString(sum[:16]),
		state: fmt.Sprintf("%d-%d", st.Size(), st.ModTime().UnixNano()),
	}, nil
}

func (v version) key() string { return v.file + "/" + v.state }

// store keeps extracted tracks in the cache directory (ADR 0059), each some
// tens of kilobytes, at <file>/<state>/<track>.vtt. Clearing it is safe: the
// next request reads the video again.
type store struct{ root string }

func newStore(cacheDir string) store { return store{root: filepath.Join(cacheDir, "subtitles")} }

func trackFile(index int) string { return strconv.Itoa(index) + ".vtt" }

func (s store) temp() string { return filepath.Join(s.root, "tmp") }

// clearTemp drops what a stopped server left half written.
func (s store) clearTemp() { os.RemoveAll(s.temp()) }

func (s store) path(v version, index int) string {
	return filepath.Join(s.root, v.file, v.state, trackFile(index))
}

func (s store) load(v version, index int) ([]byte, error) { return os.ReadFile(s.path(v, index)) }

func (s store) has(v version, index int) bool {
	_, err := os.Stat(s.path(v, index))
	return err == nil
}

func (s store) save(v version, index int, vtt []byte) error {
	return s.fill(v, []int{index}, func(dir string) error {
		return os.WriteFile(filepath.Join(dir, trackFile(index)), vtt, 0o644)
	})
}

// fill lets write make the tracks in a scratch directory, then moves them into
// place, so a reader never sees part of a track. It drops older versions.
func (s store) fill(v version, tracks []int, write func(dir string) error) error {
	if err := os.MkdirAll(s.temp(), 0o755); err != nil {
		return fmt.Errorf("subtitle store: %w", err)
	}
	scratch, err := os.MkdirTemp(s.temp(), "")
	if err != nil {
		return fmt.Errorf("subtitle store: %w", err)
	}
	defer os.RemoveAll(scratch)
	if err := write(scratch); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(s.root, v.file, v.state), 0o755); err != nil {
		return fmt.Errorf("subtitle store: %w", err)
	}
	for _, n := range tracks {
		if err := os.Rename(filepath.Join(scratch, trackFile(n)), s.path(v, n)); err != nil {
			return fmt.Errorf("subtitle store: %w", err)
		}
	}
	s.dropOthers(v)
	return nil
}

// dropOthers removes tracks of the file as it was before it changed.
func (s store) dropOthers(v version) {
	dir := filepath.Join(s.root, v.file)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.Name() != v.state {
			os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}
