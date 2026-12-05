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

// TestBookmarks checks that bookmarks are private to their owner, come back
// in book order, and that a hidden book takes no bookmarks.
func TestBookmarks(t *testing.T) {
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
	book, hidden, track := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES
		($1, $4, 'book', 'b', 'Book', 'book'), ($2, $5, 'book', 'h', 'Hidden', 'hidden'), ($3, $4, 'author', 'a', 'A', 'a')`,
		book, hidden, track, open, secret)

	q := dbq.New(pool)
	alice, bob := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{alice, bob} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, Libraries: []uuid.UUID{open}})

	late, err := s.AddBookmark(aliceCtx, book, 5*hour, " Late ")
	if err != nil || late.Title != "Late" {
		t.Fatalf("add = %+v, %v", late, err)
	}
	if _, err := s.AddBookmark(aliceCtx, book, hour, ""); err != nil {
		t.Fatal(err)
	}
	got, err := s.Bookmarks(aliceCtx, book)
	if err != nil || len(got) != 2 || got[0].PositionMs != hour || got[1].PositionMs != 5*hour {
		t.Fatalf("alice's bookmarks = %+v, %v", got, err)
	}
	if got, err := s.Bookmarks(bobCtx, book); err != nil || len(got) != 0 {
		t.Errorf("bob sees alice's bookmarks: %+v, %v", got, err)
	}
	if err := s.RemoveBookmark(bobCtx, late.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob removing alice's bookmark: %v, want ErrNotFound", err)
	}
	if _, err := s.AddBookmark(aliceCtx, hidden, hour, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("bookmark in hidden book: %v, want ErrNotFound", err)
	}
	if _, err := s.AddBookmark(aliceCtx, track, hour, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("bookmark on a non-book: %v, want ErrNotFound", err)
	}
	if _, err := s.AddBookmark(aliceCtx, book, -1, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("negative position: %v, want ErrInvalid", err)
	}
	if err := s.RemoveBookmark(aliceCtx, late.ID); err != nil {
		t.Errorf("remove own: %v", err)
	}
	if got, _ := s.Bookmarks(aliceCtx, book); len(got) != 1 {
		t.Errorf("after remove: %d bookmarks, want 1", len(got))
	}
}
