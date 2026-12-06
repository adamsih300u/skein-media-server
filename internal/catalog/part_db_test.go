package catalog

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// TestPartProgress checks that a position reported inside a part lands on its
// book's one resume point, and that each part reads back relative to it.
func TestPartProgress(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, author, book, p1, p2 := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Books', 'audiobooks', '{/b}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'author', 'a', 'A', 'a')`, author, lib)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, duration_ms)
		VALUES ($1, $2, $3, $3, 'book', 'b', 'Book', 'book', $4)`, book, lib, author, int64(2*hour))
	for i, p := range []uuid.UUID{p1, p2} {
		exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, path, container, duration_ms, index_number)
			VALUES ($1, $2, $3, $4, 'part', $5, $5, $5, $5, 'mp3', $6, $7)`, p, lib, book, author, "/b/"+p.String()+".mp3", int64(hour), i+1)
	}
	alice := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: alice, Name: "alice", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	ctx = db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{lib}})
	parts := []Item{{ID: p1, Kind: media.Part}, {ID: p2, Kind: media.Part}}

	if d, err := s.ReportProgress(ctx, p2, hour/2); err != nil || d.PositionMs != hour/2 {
		t.Fatalf("report in part 2 = %+v, %v", d, err)
	}
	if got, err := s.UserData(ctx, []Item{{ID: book, Kind: media.Book}}); err != nil || got[book].PositionMs != hour+hour/2 {
		t.Errorf("book resume = %+v, %v; want %d", got[book], err, hour+hour/2)
	}
	got, err := s.UserData(ctx, parts)
	if err != nil {
		t.Fatal(err)
	}
	if !got[p1].Played || got[p2].Played || got[p2].PositionMs != hour/2 {
		t.Errorf("parts = %+v / %+v, want part 1 played and part 2 half way", got[p1], got[p2])
	}

	// Continue listening for a single-file client: the book shows as the part
	// being played, at its own position.
	page, err := s.ResumePlayable(ctx, 10)
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != p2 || page.UserData[p2].PositionMs != hour/2 {
		t.Errorf("resume = %+v, %v; want part 2 half way", page, err)
	}
	if _, err := s.ReportProgress(ctx, p1, hour/4); err != nil {
		t.Fatal(err)
	}
	if page, err = s.ResumePlayable(ctx, 10); err != nil || len(page.Items) != 1 || page.Items[0].ID != p1 {
		t.Errorf("after moving back: %+v, %v; want part 1", page.Items, err)
	}
}
