package catalog

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// BookChapter is one chapter of a book. StartMs counts from the start of the
// whole book, whichever file the chapter is in.
type BookChapter struct {
	Title   string
	StartMs int64
}

// BookChapters lists a book's chapters in order. Anything that isn't a book
// the caller can see is ErrNotFound.
func (s *Store) BookChapters(ctx context.Context, id uuid.UUID) ([]BookChapter, error) {
	var out []BookChapter
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		it, err := q.GetItem(ctx, id)
		if err != nil {
			return err
		}
		if it.Kind != media.Book {
			return ErrNotFound
		}
		rows, err := q.ListBookChapters(ctx, id)
		out = make([]BookChapter, len(rows))
		for i, r := range rows {
			out[i] = BookChapter{Title: r.Title, StartMs: r.BookStartMs}
		}
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return out, err
}
