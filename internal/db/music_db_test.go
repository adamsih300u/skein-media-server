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

// TestMusicTagsCascadeAndRLS checks that one shared music library shows each
// user only what their tag rules allow: a tag an admin sets on an artist
// reaches its albums and tracks, and music_info follows the item.
func TestMusicTagsCascadeAndRLS(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib := uuid.New()
	adults, kids := uuid.New(), uuid.New()
	adultAlbum, kidAlbum := uuid.New(), uuid.New()
	adultTrack, kidTrack := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES
		($1, $3, 'artist', 'artist:a', 'A', 'A'), ($2, $3, 'artist', 'artist:k', 'K', 'K')`, adults, kids, lib)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name) VALUES
		($1, $5, $3, $3, 'album', 'album:a', 'AA', 'AA'), ($2, $5, $4, $4, 'album', 'album:k', 'KA', 'KA')`,
		adultAlbum, kidAlbum, adults, kids, lib)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name) VALUES
		($1, $5, $3, $6, 'track', '/m/a.flac', 'T1', 'T1'), ($2, $5, $4, $7, 'track', '/m/k.flac', 'T2', 'T2')`,
		adultTrack, kidTrack, adultAlbum, kidAlbum, lib, adults, kids)
	exec(`INSERT INTO music_info (item_id, library_id, artist) VALUES ($1, $3, 'A'), ($2, $3, 'K')`, adultTrack, kidTrack, lib)

	q := dbq.New(pool)
	if err := q.SetAdminTags(ctx, dbq.SetAdminTagsParams{ItemID: adults, Tags: []string{"Explicit"}}); err != nil {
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
	// Six items: two artists, two albums, two tracks.
	if got := count(db.Scope{}, "items"); got != 6 {
		t.Errorf("unrestricted user sees %d items, want 6", got)
	}
	if got := count(db.Scope{BlockTags: []string{"explicit"}}, "items"); got != 3 {
		t.Errorf("block explicit: %d items, want 3 (the artist's albums and tracks hidden with it)", got)
	}
	if got := count(db.Scope{BlockTags: []string{"explicit"}}, "music_info"); got != 1 {
		t.Errorf("block explicit: %d music_info rows, want 1", got)
	}
	if got := count(db.Scope{AllowTags: []string{"explicit"}}, "items"); got != 3 {
		t.Errorf("allow explicit only: %d items, want 3", got)
	}
	if err := q.ClearAdminTags(ctx, adults); err != nil {
		t.Fatal(err)
	}
	if err := q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: lib}); err != nil {
		t.Fatal(err)
	}
	if got := count(db.Scope{BlockTags: []string{"explicit"}}, "items"); got != 6 {
		t.Errorf("after clearing the tag: %d items, want 6", got)
	}
}
