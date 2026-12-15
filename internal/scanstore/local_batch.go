package scanstore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

// ErrBatch means the batch breaks the contract: too many items, an empty key
// or a reference to a folder that does not exist.
var ErrBatch = errors.New("scan batch is not valid")

// batch holds the IDs known while one batch is saved.
type batch struct {
	ctx context.Context
	q   *dbq.Queries
	lib uuid.UUID
	ids map[string]uuid.UUID
}

// WriteBatch saves folders, items and details in one transaction.
func (s *Local) WriteBatch(ctx context.Context, lib uuid.UUID, b apitypes.ScannerBatch) (map[string]uuid.UUID, error) {
	if err := checkBatch(b); err != nil {
		return nil, err
	}
	folders := map[string]uuid.UUID{}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		w := &batch{ctx: ctx, q: s.q.WithTx(tx), lib: lib, ids: map[string]uuid.UUID{}}
		clear(folders)
		for _, f := range b.Folders {
			id, err := w.folder(f)
			if err != nil {
				return err
			}
			folders[f.Key] = id
		}
		bookIDs, err := w.bookIDs(b.Books)
		if err != nil {
			return err
		}
		if err := w.q.DeleteBookChapters(ctx, bookIDs); err != nil {
			return err
		}
		if err := w.q.DeleteBookSeriesLinks(ctx, bookIDs); err != nil {
			return err
		}
		if err := w.items(b.Items); err != nil {
			return err
		}
		if err := w.details(b); err != nil {
			return err
		}
		return w.books(b.Books)
	})
	if err != nil {
		return nil, err
	}
	return folders, nil
}

func checkBatch(b apitypes.ScannerBatch) error {
	if len(b.Items) > MaxBatchItems || len(b.Folders) > MaxBatchItems {
		return fmt.Errorf("%w: at most %d items", ErrBatch, MaxBatchItems)
	}
	for _, f := range b.Folders {
		if f.Key == "" {
			return fmt.Errorf("%w: a folder has no key", ErrBatch)
		}
	}
	for _, m := range b.Items {
		if m.Key == "" {
			return fmt.Errorf("%w: an item has no key", ErrBatch)
		}
	}
	return nil
}

// ref resolves a folder key from this batch, else from an earlier one.
func (w *batch) ref(key *string) (*uuid.UUID, error) {
	if key == nil {
		return nil, nil
	}
	if id, ok := w.ids[*key]; ok {
		return &id, nil
	}
	rows, err := w.q.ItemIDsByKeys(w.ctx, dbq.ItemIDsByKeysParams{LibraryID: w.lib, Column2: []string{*key}})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%w: no folder %q", ErrBatch, *key)
	}
	w.ids[*key] = rows[0].ID
	return &rows[0].ID, nil
}

func (w *batch) folder(f apitypes.ScannerFolder) (uuid.UUID, error) {
	parent, err := w.ref(f.ParentKey)
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	if f.KeepEarliestYear {
		id, err = w.q.UpsertMusicFolder(w.ctx, dbq.UpsertMusicFolderParams{
			ID: f.Id, LibraryID: w.lib, ParentID: parent, SeriesID: parent, Kind: kindOf(f.Kind), Key: f.Key,
			Path: f.Path, Name: f.Name, SortName: f.SortName, Year: f.Year,
		})
	} else {
		id, err = w.q.UpsertFolder(w.ctx, dbq.UpsertFolderParams{
			ID: f.Id, LibraryID: w.lib, ParentID: parent, SeriesID: parent, Kind: kindOf(f.Kind), Key: f.Key,
			Path: f.Path, Name: f.Name, SortName: f.SortName, Year: f.Year, IndexNumber: f.IndexNumber,
		})
	}
	if err == nil {
		w.ids[f.Key] = id
	}
	return id, err
}

func (w *batch) items(items []apitypes.ScannerMedia) error {
	params := make([]dbq.UpsertMediaParams, 0, len(items))
	for _, m := range items {
		parent, err := w.ref(m.ParentKey)
		if err != nil {
			return err
		}
		series, err := w.ref(m.SeriesKey)
		if err != nil {
			return err
		}
		w.ids[m.Key] = m.Id
		params = append(params, dbq.UpsertMediaParams{
			ID: m.Id, LibraryID: w.lib, ParentID: parent, SeriesID: series, Kind: kindOf(m.Kind), Key: m.Key,
			Path: m.Path, Name: m.Name, SortName: m.SortName, Year: m.Year, IndexNumber: m.IndexNumber,
			ParentIndexNumber: m.ParentIndexNumber, SizeBytes: m.SizeBytes, Mtime: m.Mtime, DurationMs: m.DurationMs,
			Container: m.Container, Width: m.Width, Height: m.Height, Streams: m.Streams, AirDate: airTime(m.AirDate),
		})
	}
	return execBatch(w.q.UpsertMedia(w.ctx, params).Exec)
}

func execBatch(exec func(func(int, error))) error {
	var first error
	exec(func(_ int, err error) {
		if err != nil && first == nil {
			first = err
		}
	})
	return first
}

func airTime(d *openapi_types.Date) *time.Time {
	if d == nil {
		return nil
	}
	t := d.Time
	return &t
}
