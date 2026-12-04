package scanner

import (
	"context"
	"log/slog"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// extraJob is an extra that is new or changed, with the movie it joins.
type extraJob struct {
	extraFile
	id     uuid.UUID
	parent uuid.UUID
}

// syncExtras brings a movie library's extras in line with what the walk
// found. It runs after the movies are written, so every owner has an id.
// Unchanged files are not probed again, like movies.
func (s *Scanner) syncExtras(ctx context.Context, lib dbq.Library, found []extraFile, movies []entry) error {
	states, err := s.q.ListItemStates(ctx, lib.ID)
	if err != nil {
		return err
	}
	movieIDs := make(map[string]uuid.UUID, len(movies))
	for _, st := range states {
		if st.Kind == media.Movie {
			movieIDs[st.Key] = st.ID
		}
	}
	oldRows, err := s.q.ListExtraStates(ctx, lib.ID)
	if err != nil {
		return err
	}
	old := make(map[string]dbq.ListExtraStatesRow, len(oldRows))
	for _, r := range oldRows {
		old[r.Key] = r
	}

	idx := newMovieIndex(movies)
	seen := make(map[string]bool, len(found))
	var todo []extraJob
	for _, x := range found {
		key, ok := idx.owner(x.ref)
		if !ok {
			continue // no movie to attach to
		}
		parent, ok := movieIDs[key]
		if !ok {
			continue
		}
		seen[x.path] = true
		job := extraJob{extraFile: x, id: uuid.Must(uuid.NewV7()), parent: parent}
		if o, ok := old[x.path]; ok {
			if o.ParentID == parent && o.SizeBytes != nil && o.Mtime != nil && *o.SizeBytes == x.size && o.Mtime.Equal(x.mtime) {
				continue
			}
			job.id = o.ID
		}
		todo = append(todo, job)
	}

	if err := s.writeExtras(ctx, lib.ID, todo); err != nil {
		return err
	}
	var gone []uuid.UUID
	for key, o := range old {
		if !seen[key] {
			gone = append(gone, o.ID)
		}
	}
	if len(gone) > 0 {
		if _, err := s.q.DeleteExtras(ctx, gone); err != nil {
			return err
		}
	}
	slog.Info("scan: extras", "library", lib.Name, "found", len(found), "written", len(todo), "removed", len(gone))
	return nil
}

// writeExtras probes jobs with a bounded pool, then upserts them in batches.
func (s *Scanner) writeExtras(ctx context.Context, lib uuid.UUID, jobs []extraJob) error {
	results := make([]probeResult, len(jobs))
	sem := make(chan struct{}, s.opts.Workers)
	var wg sync.WaitGroup
	for i := range jobs {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			r, err := probe(ctx, s.opts.FFprobe, jobs[i].path)
			if err != nil && ctx.Err() == nil {
				slog.Warn("scan: probe failed", "path", jobs[i].path, "err", err)
			}
			results[i] = r
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	for start := 0; start < len(jobs); start += batchSize {
		end := min(start+batchSize, len(jobs))
		params := make([]dbq.UpsertExtraParams, 0, end-start)
		for i := start; i < end; i++ {
			params = append(params, extraParams(lib, jobs[i], results[i]))
		}
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			var batchErr error
			s.q.WithTx(tx).UpsertExtra(ctx, params).Exec(func(_ int, err error) {
				if err != nil && batchErr == nil {
					batchErr = err
				}
			})
			return batchErr
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func extraParams(lib uuid.UUID, j extraJob, r probeResult) dbq.UpsertExtraParams {
	p := dbq.UpsertExtraParams{
		ID: j.id, LibraryID: lib, ParentID: j.parent, Kind: j.ref.kind, Key: j.path, Path: j.path,
		Name: j.name(), SizeBytes: &j.size, Mtime: &j.mtime, DurationMs: r.durationMs,
		Container: container(j.path), Width: r.width, Height: r.height, Streams: r.streams,
	}
	if p.Streams == nil {
		p.Streams = media.Streams{}
	}
	return p
}
