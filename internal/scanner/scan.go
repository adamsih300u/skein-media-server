// Package scanner turns folders of media files into catalog items. Rescans
// are incremental: files whose size and mtime are unchanged are not probed
// or rewritten, so a rescan of a large, quiet library is just a disk walk.
package scanner

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// Options configures a Scanner.
type Options struct {
	FFprobe string // ffprobe binary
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
	return &Scanner{pool: pool, q: dbq.New(pool), opts: opts}
}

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
	start := time.Now()
	var files []file
	for _, root := range lib.Paths {
		found, err := walk(ctx, root)
		if err != nil {
			return fmt.Errorf("walk %s: %w", root, err)
		}
		files = append(files, found...)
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
	var changed []entry
	for _, f := range files {
		seen[f.path] = true
		e := plan.entry(f)
		if old, ok := known[f.path]; ok && unchanged(old, f) {
			continue
		}
		changed = append(changed, e)
	}

	probed := s.probeAll(ctx, changed, prog)
	w := writer{q: s.q, pool: s.pool, lib: lib.ID, known: known, ids: map[*folder]uuid.UUID{}}
	if err := w.write(ctx, changed, probed); err != nil {
		return err
	}
	removed, err := w.removeMissing(ctx, seen)
	if err != nil {
		return err
	}
	prog.Removed = removed
	slog.Info("scan finished", "library", lib.Name, "files", len(files), "probed", prog.Probed.Load(),
		"written", len(changed), "removed", removed, "took", time.Since(start).Round(time.Millisecond))
	return nil
}

func unchanged(old existing, f file) bool {
	return old.size != nil && old.mtime != nil && *old.size == f.size && old.mtime.Equal(f.mtime)
}

// probeAll runs ffprobe over entries with a bounded worker pool. A file that
// fails to probe is still cataloged, without stream details.
func (s *Scanner) probeAll(ctx context.Context, entries []entry, prog *Progress) []probeResult {
	out := make([]probeResult, len(entries))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(s.opts.Workers, max(len(entries), 1)) {
		wg.Go(func() {
			for i := range jobs {
				r, err := probe(ctx, s.opts.FFprobe, entries[i].path)
				if err != nil {
					slog.Warn("scan: probe failed", "path", entries[i].path, "err", err)
				}
				out[i] = r
				prog.Probed.Add(1)
			}
		})
	}
	for i := range entries {
		if ctx.Err() != nil {
			break
		}
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out
}
