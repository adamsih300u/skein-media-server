package tagwrite

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// Worker runs queued tag jobs.
type Worker struct {
	pool   *pgxpool.Pool
	q      *dbq.Queries
	ffmpeg string
}

// NewWorker returns a Worker that checks audio with ffmpeg.
func NewWorker(pool *pgxpool.Pool, ffmpeg string) *Worker {
	return &Worker{pool: pool, q: dbq.New(pool), ffmpeg: ffmpeg}
}

// Run claims jobs until ctx ends.
func (w *Worker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		job, err := w.q.ClaimTagJob(ctx)
		if err == nil {
			w.run(ctx, job)
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			slog.Warn("tags: claim failed", "err", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

func (w *Worker) run(ctx context.Context, job dbq.TagJob) {
	err := w.apply(ctx, job)
	if ctx.Err() != nil {
		return // shutting down; the job is claimed again later
	}
	state, msg := "done", ""
	if err != nil {
		state, msg = "failed", err.Error()
		slog.Error("tags: job failed", "item", job.ItemID, "err", err)
	}
	if err := w.q.FinishTagJob(ctx, dbq.FinishTagJobParams{ID: job.ID, State: state, Error: msg}); err != nil {
		slog.Warn("tags: finish failed", "job", job.ID, "err", err)
	}
}

// apply writes every target file, then brings the catalog in step. One bad
// file does not stop the others.
func (w *Worker) apply(ctx context.Context, job dbq.TagJob) error {
	item, err := w.q.GetItem(ctx, job.ItemID)
	if err != nil {
		return err
	}
	targets, err := w.q.TagTargets(ctx, job.ItemID)
	if err != nil {
		return err
	}
	album := item.Kind == media.Album
	oldArtist := ""
	if album {
		parent, err := w.q.GetItem(ctx, *item.ParentID)
		if err != nil {
			return err
		}
		oldArtist = parent.Name
	}
	var failed []error
	ids := []dbq.TagTargetsRow{}
	for i, t := range targets {
		if err := w.q.TagJobProgress(ctx, dbq.TagJobProgressParams{ID: job.ID, FilesTotal: int32(len(targets)), FilesDone: int32(i)}); err != nil {
			return err
		}
		before, err := File(ctx, w.ffmpeg, *t.Path, fileTags(job.Changes, t, oldArtist))
		if err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", *t.Path, err))
			continue
		}
		ids = append(ids, t)
		entry, err := json.Marshal([]map[string]any{{"path": *t.Path, "tags": before}})
		if err != nil {
			return err
		}
		if err := w.q.AppendTagBefore(ctx, dbq.AppendTagBeforeParams{ID: job.ID, Entry: entry}); err != nil {
			return err
		}
	}
	if err := w.q.TagJobProgress(ctx, dbq.TagJobProgressParams{ID: job.ID, FilesTotal: int32(len(targets)), FilesDone: int32(len(ids))}); err != nil {
		return err
	}
	if len(ids) > 0 {
		if err := w.catalog(ctx, item, job.Changes, ids, album && len(failed) == 0, oldArtist); err != nil {
			return err
		}
	}
	return errors.Join(failed...)
}

// fileTags is the change for one file. The album artist is always written, so
// rereading a single file cannot regroup it away from its album.
func fileTags(e media.MusicEdit, t dbq.TagTargetsRow, oldArtist string) map[string][]string {
	tags := e.Tags()
	if _, set := tags["ALBUMARTIST"]; !set && t.AlbumArtist == "" && oldArtist != "" {
		tags["ALBUMARTIST"] = []string{oldArtist}
	}
	// Renaming an album's artist renames the tracks that carried that name.
	if e.AlbumArtist != nil && oldArtist != "" && media.NormName(t.Artist) == media.NormName(oldArtist) {
		tags["ARTIST"] = tags["ALBUMARTIST"]
	}
	return tags
}
