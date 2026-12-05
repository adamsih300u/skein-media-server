package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestBookTagsSeriesAndRLS checks that one shared audiobook library shows
// each user only what their tag rules allow, that a series is visible only
// while a book in it is, and that a book's length is its parts' together.
func TestBookTagsSeriesAndRLS(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib := uuid.New()
	authA, authB := uuid.New(), uuid.New()
	bookA, bookB := uuid.New(), uuid.New()
	partA1, partA2, partB := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Books', 'audiobooks', '{/b}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES
		($1, $3, 'author', 'author:a', 'A', 'a'), ($2, $3, 'author', 'author:b', 'B', 'b')`, authA, authB, lib)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name) VALUES
		($1, $5, $3, $3, 'book', 'book:/b/a', 'BA', 'ba'), ($2, $5, $4, $4, 'book', 'book:/b/b', 'BB', 'bb')`,
		bookA, bookB, authA, authB, lib)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, duration_ms) VALUES
		($1, $6, $4, $7, 'part', '/b/a/1.mp3', 'p1', 'p1', 60000),
		($2, $6, $4, $7, 'part', '/b/a/2.mp3', 'p2', 'p2', 30000),
		($3, $6, $5, $8, 'part', '/b/b/1.mp3', 'p1', 'p1', 10000)`,
		partA1, partA2, partB, bookA, bookB, lib, authA, authB)

	q := dbq.New(pool)
	only, err := q.UpsertBookSeries(ctx, dbq.UpsertBookSeriesParams{ID: uuid.New(), LibraryID: lib, Name: "Solo", SortName: "solo"})
	if err != nil {
		t.Fatal(err)
	}
	shared, err := q.UpsertBookSeries(ctx, dbq.UpsertBookSeriesParams{ID: uuid.New(), LibraryID: lib, Name: "Shared Saga", SortName: "shared saga"})
	if err != nil {
		t.Fatal(err)
	}
	again, err := q.UpsertBookSeries(ctx, dbq.UpsertBookSeriesParams{ID: uuid.New(), LibraryID: lib, Name: "shared saga", SortName: "shared saga"})
	if err != nil || again != shared {
		t.Fatalf("series names match ignoring case: %v %v %v", again, shared, err)
	}
	seq := 2.0
	exec(`INSERT INTO book_series_links (book_id, series_id, library_id, sequence, sort_seq) VALUES
		($1, $3, $5, '1', 1), ($1, $4, $5, '2', $6), ($2, $4, $5, '1-3', 1)`, bookA, bookB, only, shared, lib, seq)
	exec(`INSERT INTO book_info (item_id, library_id, author) VALUES ($1, $3, 'A'), ($2, $3, 'B')`, bookA, bookB, lib)
	exec(`INSERT INTO book_chapters (book_id, idx, library_id, part_id, title, start_ms, end_ms, book_start_ms)
		VALUES ($1, 0, $3, $2, 'c', 0, 60000, 0)`, bookA, partA1, lib)

	if err := q.RefreshBookDurations(ctx, lib); err != nil {
		t.Fatal(err)
	}
	var dur int64
	if err := pool.QueryRow(ctx, `SELECT duration_ms FROM items WHERE id = $1`, bookA).Scan(&dur); err != nil || dur != 90000 {
		t.Fatalf("book duration = %d, %v; want 90000", dur, err)
	}

	if err := q.SetAdminTags(ctx, dbq.SetAdminTagsParams{ItemID: authA, Tags: []string{"Mature"}}); err != nil {
		t.Fatal(err)
	}
	if err := q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: lib}); err != nil {
		t.Fatal(err)
	}
	user := uuid.New()
	exec(`INSERT INTO users (id, name, password_hash) VALUES ($1, 'u', 'x')`, user)
	count := func(s db.Scope, table string) int {
		t.Helper()
		s.UserID, s.AllLibraries = user, true
		var n int
		err := db.Read(db.WithScope(ctx, s), pool, func(_ *dbq.Queries, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n)
		})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	block := db.Scope{BlockTags: []string{"mature"}}
	for table, want := range map[string][2]int{
		// unrestricted, blocked "mature"
		"items":             {7, 3}, // 2 authors, 2 books, 3 parts; blocked keeps author B, book B, part B
		"book_info":         {2, 1},
		"book_chapters":     {1, 0},
		"book_series_links": {3, 1},
		"book_series":       {2, 1}, // Solo only holds the hidden book, so it disappears
	} {
		if got := count(db.Scope{}, table); got != want[0] {
			t.Errorf("%s unrestricted: %d, want %d", table, got, want[0])
		}
		if got := count(block, table); got != want[1] {
			t.Errorf("%s blocking mature: %d, want %d", table, got, want[1])
		}
	}
}
