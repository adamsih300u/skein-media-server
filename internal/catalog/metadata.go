package catalog

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// Metadata returns what to show for each item that has any, resolved by its
// library's metadata source. Items the caller can't see are left out.
func (s *Store) Metadata(ctx context.Context, items []Item) (map[uuid.UUID]media.Metadata, error) {
	ids := make([]uuid.UUID, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	out := make(map[uuid.UUID]media.Metadata, len(items))
	if len(ids) == 0 {
		return out, nil
	}
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.MetadataForItems(ctx, ids)
		if err != nil {
			return err
		}
		opts := map[uuid.UUID]media.LibraryOptions{}
		for _, r := range rows {
			o, ok := opts[r.LibraryID]
			if !ok {
				lib, err := q.GetLibrary(ctx, r.LibraryID)
				if err != nil {
					return err
				}
				o = lib.Options
				opts[r.LibraryID] = o
			}
			if m := r.Edited.Apply(o.ResolveMetadata(r.Nfo, r.Fetched)); !m.Empty() {
				out[r.ItemID] = m
			}
		}
		return nil
	})
	return out, err
}

// RequestMetadataRescan marks every item of a library as due for a fresh read
// of its .nfo files and a fresh provider fetch, then queues a scan, which
// reads the files and queues the fetch.
func (s *Store) RequestMetadataRescan(ctx context.Context, id uuid.UUID) error {
	if _, err := s.q.GetLibrary(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if err := s.q.ResetLibraryMetadata(ctx, id); err != nil {
		return err
	}
	return s.q.EnqueueScan(ctx, dbq.EnqueueScanParams{LibraryID: id})
}
