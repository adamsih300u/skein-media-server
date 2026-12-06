package catalog

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// TestImportAudiobookshelf checks matching by folder, that books hidden from
// the caller are not touched, that nothing started here is overwritten, and
// that importing twice adds nothing.
func TestImportAudiobookshelf(t *testing.T) {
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
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Books', 'audiobooks', '{/mnt/books}'), ($2, 'Hidden', 'audiobooks', '{/mnt/hidden}')`, open, secret)
	started, fresh, done, hidden := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, path, duration_ms) VALUES
		($1, $5, 'book', 'a', 'Started', 'started', '/mnt/books/Ann/Started', 36000000),
		($2, $5, 'book', 'b', 'Fresh', 'fresh', '/mnt/books/Ann/Fresh', 36000000),
		($3, $5, 'book', 'c', 'Done', 'done', '/mnt/books/Ann/Done', 36000000),
		($4, $6, 'book', 'd', 'Hidden', 'hidden', '/mnt/hidden/Ann/Hidden', 36000000)`, started, fresh, done, hidden, open, secret)

	q := dbq.New(pool)
	alice, bob := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{alice, bob} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, Libraries: []uuid.UUID{open}})

	// Alice has already listened to one book here.
	if _, err := s.ReportProgress(aliceCtx, started, 5*hour); err != nil {
		t.Fatal(err)
	}

	in := ABSImport{
		Paths: map[string]string{"s": "Ann/Started", "f": "Ann/Fresh", "d": "Ann/Done", "h": "Ann/Hidden", "x": "Nobody/Nothing"},
		Progress: []ABSProgress{
			{ItemID: "s", CurrentSec: 3600},
			{ItemID: "f", CurrentSec: 7200, LastUpdated: time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)},
			{ItemID: "d", CurrentSec: 35000, Finished: true},
			{ItemID: "h", CurrentSec: 900},
			{ItemID: "f", CurrentSec: 1}, // too near the start to count
		},
		Bookmarks: []ABSBookmark{{ItemID: "f", TimeSec: 60, Title: " Nice bit "}, {ItemID: "h", TimeSec: 5}, {ItemID: "x", TimeSec: 5}},
	}
	res, err := s.ImportAudiobookshelf(aliceCtx, in)
	if err != nil {
		t.Fatal(err)
	}
	if want := (ABSResult{Matched: 3, Unmatched: 2, Positions: 2, Kept: 1, Bookmarks: 1}); res != want {
		t.Errorf("import = %+v, want %+v", res, want)
	}
	books := []Item{{ID: started, Kind: media.Book}, {ID: fresh, Kind: media.Book}, {ID: done, Kind: media.Book}}
	data, err := s.UserData(aliceCtx, books)
	if err != nil {
		t.Fatal(err)
	}
	if data[started].PositionMs != 5*hour {
		t.Errorf("a book started here was overwritten: %+v", data[started])
	}
	if d := data[fresh]; d.PositionMs != 2*hour || d.Played || d.LastPlayedAt == nil || !d.LastPlayedAt.Equal(time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Errorf("imported position = %+v, want 2h resume at the Audiobookshelf time", d)
	}
	if d := data[done]; !d.Played || d.PositionMs != 0 {
		t.Errorf("finished book = %+v, want played with no resume point", d)
	}
	if marks, _ := s.Bookmarks(aliceCtx, fresh); len(marks) != 1 || marks[0].Title != "Nice bit" || marks[0].PositionMs != 60_000 {
		t.Errorf("bookmarks = %+v", marks)
	}
	var strays int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM user_item_data WHERE item_id = $1`, hidden).Scan(&strays)
	if strays != 0 {
		t.Errorf("a hidden book got %d progress rows", strays)
	}

	again, err := s.ImportAudiobookshelf(aliceCtx, in)
	if err != nil {
		t.Fatal(err)
	}
	if want := (ABSResult{Matched: 3, Unmatched: 2, Positions: 0, Kept: 3, Bookmarks: 0}); again != want {
		t.Errorf("second import = %+v, want %+v", again, want)
	}
	if got, _ := s.UserData(bobCtx, books); got[fresh].PositionMs != 0 || got[done].Played {
		t.Errorf("bob inherited alice's progress: %+v", got)
	}
}
