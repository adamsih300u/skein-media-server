// Package scanner turns folders of media files into catalog items. Rescans
// are incremental: files whose size and mtime are unchanged are not probed
// or rewritten, so a rescan of a large, quiet library is just a disk walk.
package scanner

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/probe"
)

// Options configures a Scanner.
type Options struct {
	FFprobe string       // ffprobe binary, for the local engine
	Prober  probe.Engine // reads files; nil runs ffprobe here (ADR 0055)
	FFmpeg  string // ffmpeg binary, for embedded cover art
	DataDir string // where extracted cover art is stored
	Workers int    // concurrent ffprobe processes; <=0 means NumCPU
}

// Scanner scans libraries into the catalog.
type Scanner struct {
	pool *pgxpool.Pool
	q    *dbq.Queries
	opts Options
}

// New returns a Scanner.
func New(pool *pgxpool.Pool, opts Options) *Scanner {
	if opts.Workers <= 0 {
		opts.Workers = runtime.NumCPU()
	}
	if opts.FFprobe == "" {
		opts.FFprobe = "ffprobe"
	}
	if opts.Prober == nil {
		opts.Prober = probe.Local{Bin: opts.FFprobe}
	}
	if opts.FFmpeg == "" {
		opts.FFmpeg = "ffmpeg"
	}
	return &Scanner{pool: pool, q: dbq.New(pool), opts: opts}
}

// UseProber replaces the engine that reads files. Call it before Run.
func (s *Scanner) UseProber(p probe.Engine) { s.opts.Prober = p }

// Progress is reported while a scan runs and returned when it ends.
type Progress struct {
	Seen    atomic.Int64
	Probed  atomic.Int64
	Removed int64
}

type existing struct {
	id    uuid.UUID
	kind  media.ItemKind
	size  *int64
	mtime *time.Time
}

// Scan brings one library's items in line with its folders.
func (s *Scanner) Scan(ctx context.Context, lib dbq.Library, prog *Progress) error {
	switch lib.Kind {
	case media.Music:
		return s.scanMusic(ctx, lib, prog)
	case media.Audiobooks:
		return s.scanBooks(ctx, lib, prog)
	}
	start := time.Now()
	var files []file
	var sidecars []string
	var extras []extraFile
	var unreadable []string
	for _, root := range lib.Paths {
		found, err := walk(ctx, root, videoExts, lib.Kind != media.Videos)
		if err != nil {
			return fmt.Errorf("walk %s: %w", root, err)
		}
		files = append(files, found.files...)
		sidecars = append(sidecars, found.sidecars...)
		extras = append(extras, found.extras...)
		unreadable = append(unreadable, found.unreadable...)
	}
	prog.Seen.Store(int64(len(files)))

	states, err := s.q.ListItemStates(ctx, lib.ID)
	if err != nil {
		return err
	}
	known := make(map[string]existing, len(states))
	for _, st := range states {
		known[st.Key] = existing{id: st.ID, kind: st.Kind, size: st.SizeBytes, mtime: st.Mtime}
	}

	plan := newPlanner(lib.Kind)
	seen := make(map[string]bool, len(files))
	var changed, movies []entry
	for _, f := range files {
		seen[f.path] = true
		e := plan.entry(f)
		if e.kind == media.Movie {
			movies = append(movies, e)
		}
		if old, ok := known[f.path]; ok && unchanged(old, f) {
			continue
		}
		changed = append(changed, e)
	}

	g := newGuard(lib.Paths, files, unreadable, known)
	if err := s.follow(ctx, replacements(plan, lib.Paths, known, changed, seen, g), known); err != nil {
		return err
	}
	w := writer{q: s.q, pool: s.pool, lib: lib.ID, known: known, ids: map[*folder]uuid.UUID{}}
	if err := s.probeAndWrite(ctx, changed, prog, &w); err != nil {
		return err
	}
	removed, err := w.removeMissing(ctx, seen, g)
	if err != nil {
		return err
	}
	prog.Removed = removed
	// Extras and art problems never fail a scan; the catalog is already up to date.
	if lib.Kind == media.Movies {
		if err := s.syncExtras(ctx, lib, extras, movies); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.Warn("scan: extras", "library", lib.Name, "err", err)
		}
	}
	if err := s.writeArt(ctx, lib, files, sidecars); err != nil && ctx.Err() == nil {
		slog.Warn("scan: sidecar art", "library", lib.Name, "err", err)
	}
	if lib.Kind == media.Videos {
		if err := s.finishVideos(ctx, lib); err != nil && ctx.Err() == nil {
			slog.Warn("scan: videos", "library", lib.Name, "err", err)
		}
	}
	if err := s.q.EnqueueArt(ctx, dbq.EnqueueArtParams{LibraryID: lib.ID}); err != nil && ctx.Err() == nil {
		slog.Warn("scan: queue art job", "library", lib.Name, "err", err)
	}
	slog.Info("scan finished", "library", lib.Name, "files", len(files), "sidecars", len(sidecars), "probed", prog.Probed.Load(),
		"written", len(changed), "removed", removed, "took", time.Since(start).Round(time.Millisecond))
	return g.empty
}

func unchanged(old existing, f file) bool {
	return old.size != nil && old.mtime != nil && *old.size == f.size && old.mtime.Equal(f.mtime)
}
