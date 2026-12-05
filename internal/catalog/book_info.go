package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// BookSeries is one series a book sits in, with its place in it.
type BookSeries struct {
	ID       uuid.UUID
	Name     string
	Sequence string
}

// BookDetail is what metadata says about a book, with its series.
type BookDetail struct {
	dbq.BookInfo
	Series []BookSeries
}

// BookDetails returns the details of each book the caller can see. A hidden
// book has no row, so it is absent from the result.
func (s *Store) BookDetails(ctx context.Context, items []Item) (map[uuid.UUID]BookDetail, error) {
	var ids []uuid.UUID
	for _, it := range items {
		if it.Kind == media.Book {
			ids = append(ids, it.ID)
		}
	}
	out := make(map[uuid.UUID]BookDetail, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		infos, err := q.BookInfoForItems(ctx, ids)
		if err != nil {
			return err
		}
		for _, r := range infos {
			out[r.ItemID] = BookDetail{BookInfo: r}
		}
		links, err := q.BookSeriesForBooks(ctx, ids)
		for _, l := range links {
			if d, ok := out[l.BookID]; ok {
				d.Series = append(d.Series, BookSeries{ID: l.SeriesID, Name: l.Name, Sequence: l.Sequence})
				out[l.BookID] = d
			}
		}
		return err
	})
	return out, err
}
