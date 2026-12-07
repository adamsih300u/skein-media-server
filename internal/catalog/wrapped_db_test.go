package catalog

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestWrapped checks that every way of counting a play leaves one history row,
// that a user's Wrapped holds only their own plays and only items they can
// see, and that the rankings and day statistics come out right.
func TestWrapped(t *testing.T) {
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
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}'), ($2, 'Hidden', 'music', '{/h}')`, open, secret)
	artist, hiddenArtist, album, hiddenAlbum := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES
		($1, $3, 'artist', 'ar', 'Artist', 'artist'), ($2, $4, 'artist', 'har', 'Hidden Artist', 'hidden')`, artist, hiddenArtist, open, secret)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name) VALUES
		($1, $5, $3, $3, 'album', 'al', 'Album', 'album'), ($2, $6, $4, $4, 'album', 'hal', 'Hidden Album', 'hidden')`, album, hiddenAlbum, artist, hiddenArtist, open, secret)
	tracks := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	for i, id := range tracks {
		lib, parent, series := open, album, artist
		if i == 2 {
			lib, parent, series = secret, hiddenAlbum, hiddenArtist
		}
		exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, duration_ms)
			VALUES ($1, $2, $3, $4, 'track', $5, $5, $5, 180000)`, id, lib, parent, series, id.String())
		exec(`INSERT INTO music_info (item_id, library_id, artist, genres) VALUES ($1, $2, 'Artist', '{Rock}')`, id, lib)
	}

	q := dbq.New(pool)
	alice, bob := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{alice, bob} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, Libraries: []uuid.UUID{open}})
	adminOfHidden := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open, secret}})

	// Track 0 three times, track 1 once, and a hidden track once.
	for _, id := range []uuid.UUID{tracks[0], tracks[0], tracks[0], tracks[1]} {
		if _, err := s.Scrobble(aliceCtx, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Scrobble(adminOfHidden, tracks[2]); err != nil {
		t.Fatal(err)
	}

	year := time.Now().Year()
	w, err := s.Wrapped(aliceCtx, year, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	if w.Plays != 4 || w.Minutes != 12 || len(w.Tracks) != 2 || w.Tracks[0].ID != tracks[0] || w.Tracks[0].Plays != 3 {
		t.Errorf("alice: plays %d, minutes %d, tracks %+v", w.Plays, w.Minutes, w.Tracks)
	}
	if len(w.Artists) != 1 || w.Artists[0].ID != artist || w.Artists[0].Plays != 4 || len(w.Albums) != 1 {
		t.Errorf("alice's artists/albums: %+v / %+v", w.Artists, w.Albums)
	}
	if len(w.Genres) != 1 || w.Genres[0].Name != "Rock" || w.LongestStreak != 1 || w.ActiveDays != 1 || w.Busiest.Plays != 4 {
		t.Errorf("alice's genres %+v, streak %d, days %d, busiest %+v", w.Genres, w.LongestStreak, w.ActiveDays, w.Busiest)
	}
	if len(w.Years) != 1 || w.Years[0] != year {
		t.Errorf("years = %v", w.Years)
	}

	// Dated tracks give a listening age; the hidden track stays out of it.
	exec(`UPDATE items SET year = 1994 WHERE id = $1`, tracks[0])
	exec(`UPDATE items SET year = 1994 WHERE id = $1`, tracks[1])
	if _, err := s.Scrobble(aliceCtx, tracks[1]); err != nil {
		t.Fatal(err)
	}
	aged, err := s.Wrapped(aliceCtx, year, "UTC")
	if err != nil || len(aged.Insights) == 0 || aged.Insights[0].ID != "listening_age" {
		t.Errorf("alice's insights: %+v, %v", aged.Insights, err)
	}

	if b, err := s.Wrapped(bobCtx, year, "UTC"); err != nil || b.Plays != 0 || len(b.Tracks) != 0 {
		t.Errorf("bob sees alice's plays: %+v, %v", b, err)
	}
	if _, err := s.Wrapped(aliceCtx, year, "Nowhere/Land"); err == nil {
		t.Error("an unknown time zone was accepted")
	}
	if old, err := s.Wrapped(aliceCtx, year-5, "UTC"); err != nil || old.Plays != 0 {
		t.Errorf("an empty year: %+v, %v", old, err)
	}
}
