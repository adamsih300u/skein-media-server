package scanner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// RescanFolders rereads every audio file directly in dirs of a music library,
// for changes Skein made itself. Vanished files and folder art are left to a
// full scan, which alone sees enough to remove anything safely.
func (s *Scanner) RescanFolders(ctx context.Context, libraryID uuid.UUID, dirs []string) error {
	lib, err := s.q.GetLibrary(ctx, libraryID)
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

	states, err := s.q.ListItemStates(ctx, lib.ID)
	if err != nil {
		return err
	}
	known := make(map[string]existing, len(states))
	for _, st := range states {
		known[st.Key] = existing{id: st.ID, kind: st.Kind, size: st.SizeBytes, mtime: st.Mtime}
	}
	var old []uuid.UUID
	for _, f := range files {
		if e, ok := known[f.path]; ok {
			old = append(old, e.id)
		}
	}
	before, err := s.q.TrackGroups(ctx, old)
	if err != nil {
		return err
	}

	w := &musicWriter{q: s.q, pool: s.pool, lib: lib.ID, known: known, ids: map[*group]uuid.UUID{}}
	tracks := newMusicPlanner().plan(files, s.probeAll(ctx, files, &Progress{}))
	if err := w.write(ctx, tracks); err != nil {
		return err
	}
	s.extractCovers(ctx, musicCovers(w, tracks))
	return s.settleGroups(ctx, lib, before, w, tracks)
}

// settleGroups drops albums and artists left empty and recomputes the rest.
func (s *Scanner) settleGroups(ctx context.Context, lib dbq.Library, before []uuid.UUID, w *musicWriter, tracks []musicTrack) error {
	for _, k := range []media.ItemKind{media.Album, media.Artist} {
		if _, err := s.q.DeleteEmptyFolders(ctx, dbq.DeleteEmptyFoldersParams{LibraryID: lib.ID, Kind: k}); err != nil {
			return err
		}
	}
	ids := before
	for _, t := range tracks {
		ids = append(ids, w.ids[t.album], w.ids[t.artist])
	}
	if err := s.q.RefreshGroupGenres(ctx, ids); err != nil {
		return err
	}
	return s.q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: lib.ID})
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
