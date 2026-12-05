package catalog

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// SeriesSummary is a book series as the caller sees it: the count and the
// cover count only books they can see.
type SeriesSummary struct {
	ID          uuid.UUID
	Name        string
	BookCount   int64
	CoverBookID uuid.UUID
}

// BookSeriesList returns the library's series that have a visible book.
func (s *Store) BookSeriesList(ctx context.Context, library uuid.UUID) ([]SeriesSummary, error) {
	var out []SeriesSummary
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.ListBookSeries(ctx, library)
		out = make([]SeriesSummary, len(rows))
		for i, r := range rows {
			out[i] = SeriesSummary{ID: r.ID, Name: r.Name, BookCount: r.BookCount, CoverBookID: r.CoverBookID}
		}
		return err
	})
	return out, err
}

// BookSeries returns one series, or ErrNotFound when none of its books is
// visible to the caller.
func (s *Store) BookSeries(ctx context.Context, id uuid.UUID) (SeriesSummary, error) {
	var out SeriesSummary
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		r, err := q.GetBookSeries(ctx, id)
		out = SeriesSummary{ID: r.ID, Name: r.Name, BookCount: r.BookCount, CoverBookID: r.CoverBookID}
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return SeriesSummary{}, ErrNotFound
	}
	return out, err
}
