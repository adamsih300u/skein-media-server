package catalog

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// Bounds on a bookmark.
const (
	maxBookmarkTitle = 200
	maxBookmarks     = 500 // per user per book
)

// Bookmark is a named place in a book, private to its owner.
type Bookmark = dbq.BookBookmark

// Bookmarks lists the caller's bookmarks in a book, in book order. A book the
// caller can't see is ErrNotFound.
func (s *Store) Bookmarks(ctx context.Context, book uuid.UUID) ([]Bookmark, error) {
	var out []Bookmark
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustBook(ctx, q, book); err != nil {
			return err
		}
		var err error
		out, err = q.ListBookmarks(ctx, book)
		return err
	})
	return out, notFound(err)
}

// AddBookmark saves a place in a book for the caller.
func (s *Store) AddBookmark(ctx context.Context, book uuid.UUID, positionMs int64, title string) (Bookmark, error) {
	title = strings.TrimSpace(title)
	if positionMs < 0 || len(title) > maxBookmarkTitle {
		return Bookmark{}, fmt.Errorf("%w: a position of 0 or more and a title up to %d characters", ErrInvalid, maxBookmarkTitle)
	}
	var out Bookmark
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustBook(ctx, q, book); err != nil {
			return err
		}
		if n, err := q.CountBookmarks(ctx, book); err != nil {
			return err
		} else if n >= maxBookmarks {
			return fmt.Errorf("%w: a book holds at most %d bookmarks", ErrInvalid, maxBookmarks)
		}
		var err error
		out, err = q.InsertBookmark(ctx, dbq.InsertBookmarkParams{BookID: book, PositionMs: positionMs, Title: title})
		return err
	})
	return out, notFound(err)
}

// RemoveBookmark deletes one of the caller's bookmarks.
func (s *Store) RemoveBookmark(ctx context.Context, id uuid.UUID) error {
	return s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		n, err := q.DeleteBookmark(ctx, id)
		if err == nil && n == 0 {
			err = ErrNotFound
		}
		return err
	})
}

// mustBook is nil for a book the caller can see, else ErrNotFound.
func mustBook(ctx context.Context, q *dbq.Queries, id uuid.UUID) error {
	it, err := q.GetItem(ctx, id)
	if err != nil {
		return err
	}
	if it.Kind != media.Book {
		return ErrNotFound
	}
	return nil
}
