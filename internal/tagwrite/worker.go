package tagwrite

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"time"

	"github.com/google/uuid"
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
	rescan Rescanner
}

// Rescanner rereads folders whose files were just written.
type Rescanner interface {
	RescanFolders(ctx context.Context, libraryID uuid.UUID, dirs []string) error
}

// NewWorker returns a Worker that checks audio with ffmpeg.
func NewWorker(pool *pgxpool.Pool, ffmpeg string, rescan Rescanner) *Worker {
	return &Worker{pool: pool, q: dbq.New(pool), ffmpeg: ffmpeg, rescan: rescan}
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
		// What the files say, not a name an admin gave the artist in Skein.
		info, err := w.q.GetMusicInfoRow(ctx, item.ID)
		if err != nil {
			return err
		}
		oldArtist = info.AlbumArtist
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
		if err := w.reread(ctx, item.LibraryID, ids); err != nil {
			return err
		}
	}
	return errors.Join(failed...)
}

// reread rescans the written files' folders before the job counts as done, so
// the page shows the new tags. The library scan queued after it picks up what
// one folder cannot, such as folder art for an album that moved.
func (w *Worker) reread(ctx context.Context, libraryID uuid.UUID, written []dbq.TagTargetsRow) error {
	var dirs []string
	for _, t := range written {
		if dir := filepath.Dir(*t.Path); !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	if err := w.rescan.RescanFolders(ctx, libraryID, dirs); err != nil {
		slog.Warn("tags: folder rescan failed; the library scan will reread", "err", err)
	}
	return w.q.EnqueueScan(ctx, dbq.EnqueueScanParams{LibraryID: libraryID})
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
