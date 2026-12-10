package scanner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// RescanFolders rereads every audio file directly in dirs of a music library,
// for changes Skein made itself. Vanished files and folder art are left to a
// full scan, which alone sees enough to remove anything safely.
func (s *Scanner) RescanFolders(ctx context.Context, libraryID uuid.UUID, dirs []string) error {
	lib, err := s.st.Library(ctx, libraryID)
	if err != nil {
		return err
	}
	var files []file
	for _, dir := range dirs {
		found, err := listAudio(lib.Paths, dir)
		if err != nil {
			return err
		}
		files = append(files, found...)
	}
	slices.SortFunc(files, func(a, b file) int { return compareStr(a.path, b.path) })

	known, err := s.known(ctx, lib.Id)
	if err != nil {
		return err
	}
	var old []uuid.UUID
	for _, f := range files {
		if e, ok := known[f.path]; ok {
			old = append(old, e.id)
		}
	}
	before, err := s.st.TrackGroups(ctx, lib.Id, old)
	if err != nil {
		return err
	}

	w := &musicWriter{st: s.st, lib: lib.Id, known: known, ids: map[*group]uuid.UUID{}}
	tracks := newMusicPlanner().plan(files, s.probeAll(ctx, files, &Progress{}))
	if err := w.write(ctx, tracks); err != nil {
		return err
	}
	s.extractCovers(ctx, lib.Id, musicCovers(w, tracks))
	return s.settleGroups(ctx, lib, before, w, tracks)
}

// settleGroups drops albums and artists left empty and recomputes the rest.
func (s *Scanner) settleGroups(ctx context.Context, lib Library, before []uuid.UUID, w *musicWriter, tracks []musicTrack) error {
	kinds := []apitypes.ItemKind{apitypes.ItemKind(media.Album), apitypes.ItemKind(media.Artist)}
	if _, err := s.st.Remove(ctx, lib.Id, apitypes.ScannerRemove{ItemIds: []uuid.UUID{}, EmptyKinds: kinds}); err != nil {
		return err
	}
	ids := before
	for _, t := range tracks {
		ids = append(ids, w.ids[t.album], w.ids[t.artist])
	}
	return s.refresh(ctx, lib.Id, ids, scanstore.StepGroupGenres, scanstore.StepTags)
}

// listAudio is one folder's audio files, described as a walk would.
func listAudio(roots []string, dir string) ([]file, error) {
	root := ""
	for _, r := range roots {
		if c := filepath.Clean(r); dir == c || strings.HasPrefix(dir, c+string(filepath.Separator)) {
			root = r
		}
	}
	if root == "" {
		return nil, nil // no longer part of the library
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []file
	for _, d := range entries {
		name := d.Name()
		if d.IsDir() || strings.HasPrefix(name, ".") || !audioExts[strings.ToLower(filepath.Ext(name))] {
			continue
		}
		info, err := d.Info()
		if err != nil {
			return nil, err
		}
		out = append(out, file{root: root, path: filepath.Join(dir, name), size: info.Size(), mtime: info.ModTime().UTC().Truncate(time.Microsecond)})
	}
	return out, nil
}
