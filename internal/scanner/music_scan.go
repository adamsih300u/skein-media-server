package scanner

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// musicChunk is how many changed files are probed and written together.
// Files are sorted by path first, so an album's tracks land in one chunk and
// the compilation check sees them together.
const musicChunk = 400

// scanMusic brings a music library in line with its folders: it probes
// changed files, groups them into artists and albums by tags, and matches
// folder art and NFO files. Unchanged files are not probed.
func (s *Scanner) scanMusic(ctx context.Context, lib dbq.Library, prog *Progress) error {
	start := time.Now()
	var files []file
	var sidecars []string
	var unreadable []string
	for _, root := range lib.Paths {
		found, err := walk(ctx, root, audioExts, false)
		if err != nil {
			return fmt.Errorf("walk %s: %w", root, err)
		}
		files = append(files, found.files...)
		sidecars = append(sidecars, found.sidecars...)
		unreadable = append(unreadable, found.unreadable...)
	}
	prog.Seen.Store(int64(len(files)))
	slices.SortFunc(files, func(a, b file) int { return compareStr(a.path, b.path) })

	states, err := s.q.ListItemStates(ctx, lib.ID)
	if err != nil {
		return err
	}
	known := make(map[string]existing, len(states))
	for _, st := range states {
		known[st.Key] = existing{id: st.ID, kind: st.Kind, size: st.SizeBytes, mtime: st.Mtime}
	}
	seen := make(map[string]bool, len(files))
	var changed []file
	for _, f := range files {
		seen[f.path] = true
		if old, ok := known[f.path]; !ok || !unchanged(old, f) {
			changed = append(changed, f)
		}
	}

	planner := newMusicPlanner()
	w := &musicWriter{q: s.q, pool: s.pool, lib: lib.ID, known: known, ids: map[*group]uuid.UUID{}}
	for len(changed) > 0 {
		n := min(musicChunk, len(changed))
		chunk := changed[:n]
		changed = changed[n:]
		results := s.probeAll(ctx, chunk, prog)
		tracks := planner.plan(chunk, results)
		if err := w.write(ctx, tracks); err != nil {
			return err
		}
		s.extractCovers(ctx, musicCovers(w, tracks))
	}
	g := newGuard(lib.Paths, files, unreadable, known)
	gone, err := (&writer{q: s.q, lib: lib.ID, known: known}).removeMissing(ctx, seen, g)
	if err != nil {
		return err
	}
	prog.Removed = gone
	if err := s.writeMusicSidecars(ctx, lib, sidecars); err != nil && ctx.Err() == nil {
		slog.Warn("scan: music sidecars", "library", lib.Name, "err", err)
	}
	if err := s.q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: lib.ID}); err != nil && ctx.Err() == nil {
		slog.Warn("scan: music tags", "library", lib.Name, "err", err)
	}
	if err := s.q.EnqueueArt(ctx, dbq.EnqueueArtParams{LibraryID: lib.ID}); err != nil && ctx.Err() == nil {
		slog.Warn("scan: queue art job", "library", lib.Name, "err", err)
	}
	slog.Info("music scan finished", "library", lib.Name, "files", len(files), "probed", prog.Probed.Load(),
		"removed", gone, "took", time.Since(start).Round(time.Millisecond))
	return g.empty
}

// probeAll probes files with a bounded pool, keeping result order. A file
// that fails to probe is still cataloged, from its path alone.
func (s *Scanner) probeAll(ctx context.Context, files []file, prog *Progress) []probeResult {
	out := make([]probeResult, len(files))
	sem := make(chan struct{}, s.opts.Workers)
	var wg sync.WaitGroup
	for i := range files {
		if ctx.Err() != nil {
			break
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			r, err := probe(ctx, s.opts.FFprobe, files[i].path)
			if err != nil && ctx.Err() == nil {
				slog.Warn("scan: probe failed", "path", files[i].path, "err", err)
			}
			out[i] = r
			prog.Probed.Add(1)
		})
	}
	wg.Wait()
	return out
}

func compareStr(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
