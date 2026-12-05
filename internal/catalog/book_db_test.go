package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestBookProgressAndChapters checks that a book's resume point is per user
// and counted across its files, that finishing marks it played, and that a
// hidden library's books are not found.
func TestBookProgressAndChapters(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	open, secret := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Books', 'audiobooks', '{/b}'), ($2, 'Hidden', 'audiobooks', '{/h}')`, open, secret)
	author, hiddenAuthor, book, hiddenBook, part := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES
		($1, $3, 'author', 'a', 'A', 'a'), ($2, $4, 'author', 'h', 'H', 'h')`, author, hiddenAuthor, open, secret)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, duration_ms) VALUES
		($1, $5, $3, $3, 'book', 'b', 'Book', 'book', $7), ($2, $6, $4, $4, 'book', 'hb', 'Hidden', 'hidden', $7)`,
		book, hiddenBook, author, hiddenAuthor, open, secret, int64(2*hour))
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, path, container, duration_ms)
		VALUES ($1, $2, $3, $4, 'part', '/b/1.mp3', 'p1', 'p1', '/b/1.mp3', 'mp3', $5)`, part, open, book, author, int64(2*hour))
	exec(`INSERT INTO book_chapters (book_id, idx, library_id, part_id, title, start_ms, end_ms, book_start_ms) VALUES
		($1, 0, $2, $3, 'One', 0, 3600000, 0), ($1, 1, $2, $3, 'Two', 3600000, 7200000, 3600000)`, book, open, part)

	q := dbq.New(pool)
	alice, bob := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{alice, bob} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, Libraries: []uuid.UUID{open}})

	chapters, err := s.BookChapters(aliceCtx, book)
	if err != nil || len(chapters) != 2 || chapters[1].Title != "Two" || chapters[1].StartMs != hour {
		t.Fatalf("chapters = %+v, %v", chapters, err)
	}
	if _, err := s.BookChapters(aliceCtx, hiddenBook); !errors.Is(err, ErrNotFound) {
		t.Errorf("hidden book chapters: %v, want ErrNotFound", err)
	}
	if _, err := s.BookChapters(aliceCtx, part); !errors.Is(err, ErrNotFound) {
		t.Errorf("a part has no book chapters: %v, want ErrNotFound", err)
	}

	d, err := s.ReportProgress(aliceCtx, book, hour/2)
	if err != nil || d.PositionMs != hour/2 || d.Played {
		t.Fatalf("alice progress = %+v, %v", d, err)
	}
	// A second device sees the same resume point; another user sees none.
	if got, err := s.UserData(aliceCtx, []Item{{ID: book}}); err != nil || got[book].PositionMs != hour/2 {
		t.Errorf("alice resume = %+v, %v", got[book], err)
	}
	if got, err := s.UserData(bobCtx, []Item{{ID: book}}); err != nil || got[book].PositionMs != 0 {
		t.Errorf("bob resume = %+v, %v", got[book], err)
	}
	if d, err := s.ReportProgress(aliceCtx, book, 19*hour/10); err != nil || !d.Played || d.PositionMs != 0 {
		t.Errorf("finished book = %+v, %v", d, err)
	}
	if _, err := s.ReportProgress(aliceCtx, hiddenBook, hour/2); !errors.Is(err, ErrNotFound) {
		t.Errorf("hidden book progress: %v, want ErrNotFound", err)
	}
}
