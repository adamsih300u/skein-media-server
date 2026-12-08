package scanner

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// batchSize is the most items committed in one transaction. Small enough
// that new items show up in clients within seconds during a long scan.
const batchSize = 200

// writer persists one scan's changes.
type writer struct {
	q     *dbq.Queries
	pool  *pgxpool.Pool
	lib   uuid.UUID
	// videos dates a file from its own tags when its name has no date.
	videos bool
	known map[string]existing
	ids   map[*folder]uuid.UUID
}

// write commits one batch in a single transaction with pipelined upserts.
// Only drain calls it, from one goroutine, so w.ids needs no lock.
func (w *writer) write(ctx context.Context, batch []probed) error {
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		params := make([]dbq.UpsertMediaParams, 0, len(batch))
		for _, b := range batch {
			p, err := w.params(ctx, q, b.e, b.r)
			if err != nil {
				return err
			}
			params = append(params, p)
		}
		var batchErr error
		q.UpsertMedia(ctx, params).Exec(func(_ int, err error) {
			if err != nil && batchErr == nil {
				batchErr = err
			}
		})
		return batchErr
	})
}

func (w *writer) params(ctx context.Context, q *dbq.Queries, e entry, pr probeResult) (dbq.UpsertMediaParams, error) {
	id := uuid.Must(uuid.NewV7())
	if old, ok := w.known[e.path]; ok {
		id = old.id
	}
	p := dbq.UpsertMediaParams{
		ID: id, LibraryID: w.lib, Kind: e.kind, Key: e.path, Path: &e.path,
		Name: e.name, SortName: sortName(e.name), Year: e.year,
		IndexNumber: e.episode, ParentIndexNumber: e.season,
		SizeBytes: &e.size, Mtime: &e.mtime, DurationMs: pr.durationMs,
		Container: container(e.path), Width: pr.width, Height: pr.height, Streams: pr.streams,
	}
	if w.videos && p.Year == nil {
		p.Year = createdYear(pr.tags)
	}
	if p.Streams == nil {
		p.Streams = media.Streams{}
	}
	if e.kind == media.Episode {
		season, err := w.folderID(ctx, q, e.seasonOf)
		if err != nil {
			return p, err
		}
		series := w.ids[e.series]
		p.ParentID, p.SeriesID = &season, &series
	}
	return p, nil
}

// folderID returns the id of a series or season, creating it on first use.
func (w *writer) folderID(ctx context.Context, q *dbq.Queries, f *folder) (uuid.UUID, error) {
	if id, ok := w.ids[f]; ok {
		return id, nil
	}
	var parent *uuid.UUID
	if f.parent != nil {
		pid, err := w.folderID(ctx, q, f.parent)
		if err != nil {
			return uuid.Nil, err
		}
		parent = &pid
	}
	id := uuid.Must(uuid.NewV7())
	if old, ok := w.known[f.key]; ok {
		id = old.id
	}
	id, err := q.UpsertFolder(ctx, dbq.UpsertFolderParams{
		ID: id, LibraryID: w.lib, ParentID: parent, SeriesID: parent, Kind: f.kind, Key: f.key,
		Path: f.path, Name: f.name, SortName: sortName(f.name), Year: f.year, IndexNumber: f.index,
	})
	if err != nil {
		return uuid.Nil, err
	}
	w.ids[f] = id
	return id, nil
}

// removeMissing deletes items whose files are gone, then empty seasons, series, albums and artists.
func (w *writer) removeMissing(ctx context.Context, seen map[string]bool, g guard) (int64, error) {
	var gone []uuid.UUID
	for key, old := range w.known {
		if old.kind.Playable() && !seen[key] && !g.protects(key) {
			gone = append(gone, old.id)
		}
	}
	var removed int64
	if len(gone) > 0 {
		n, err := w.q.DeleteItems(ctx, gone)
		if err != nil {
			return 0, err
		}
		removed = n
	}
	for _, k := range []media.ItemKind{media.Season, media.Series, media.Album, media.Artist, media.Book, media.Author} {
		if _, err := w.q.DeleteEmptyFolders(ctx, dbq.DeleteEmptyFoldersParams{LibraryID: w.lib, Kind: k}); err != nil {
			return removed, err
		}
	}
	return removed, nil
}

func container(path string) *string {
	c := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	return &c
}
