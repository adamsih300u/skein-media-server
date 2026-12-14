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

// TestVersions covers ADR 0080: three files of one episode become one title
// with one lead, user data from a demoted lead merges onto the lead, lists
// show one entry, and a deleted lead hands its data to the next version.
func TestVersions(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	library, show := uuid.New(), uuid.New()
	a, b, c, other := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'TV', 'shows', '{/tv}')`, library)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'series', 's', 'Show', 'show')`, show, library)
	at := time.Now().Add(-3 * time.Hour)
	for i, id := range []uuid.UUID{a, b, c} {
		exec(`INSERT INTO items (id, library_id, series_id, kind, key, name, sort_name, parent_index_number, index_number, path, container, date_added)
			VALUES ($1, $2, $3, 'episode', $4, 'One', 'one', 1, 1, $4, 'mkv', $5)`,
			id, library, show, "/tv/one."+string(rune('a'+i))+".mkv", at.Add(time.Duration(i)*time.Hour))
	}
	exec(`INSERT INTO items (id, library_id, series_id, kind, key, name, sort_name, parent_index_number, index_number, path, container)
		VALUES ($1, $2, $3, 'episode', '/tv/two.mkv', 'Two', 'two', 1, 2, '/tv/two.mkv', 'mkv')`, other, library, show)

	alice := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: alice, Name: "alice", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	// Watched the second file before any grouping existed.
	exec(`INSERT INTO user_item_data (user_id, item_id, played, play_count, is_favorite) VALUES ($1, $2, true, 2, true)`, alice, b)

	var n int
	if err := pool.QueryRow(ctx, `SELECT skein_group_versions($1)`, library).Scan(&n); err != nil {
		t.Fatal(err)
	}
	leadOf := func(id uuid.UUID) *uuid.UUID {
		t.Helper()
		var lead *uuid.UUID
		if err := pool.QueryRow(ctx, `SELECT version_of FROM items WHERE id = $1`, id).Scan(&lead); err != nil {
			t.Fatal(err)
		}
		return lead
	}
	if leadOf(a) != nil || leadOf(b) == nil || *leadOf(b) != a || leadOf(c) == nil || *leadOf(c) != a || leadOf(other) != nil {
		t.Fatalf("groups wrong after first run (changed %d)", n)
	}
	if err := pool.QueryRow(ctx, `SELECT skein_group_versions($1)`, library).Scan(&n); err != nil || n != 0 {
		t.Fatalf("second run changed %d rows, err %v", n, err)
	}

	var played, fav bool
	var rows int
	row := pool.QueryRow(ctx, `SELECT played, is_favorite, (SELECT count(*) FROM user_item_data) FROM user_item_data WHERE item_id = $1`, a)
	if err := row.Scan(&played, &fav, &rows); err != nil || !played || !fav || rows != 1 {
		t.Fatalf("data on lead: played %v fav %v rows %d err %v", played, fav, rows, err)
	}

	mine := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{library}})
	page, err := s.Items(mine, Query{SeriesID: &show, Sort: SortIndex})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Items) != 2 || page.Items[0].ID != a {
		t.Fatalf("list shows %d items, want 2 with %v first", page.Total, a)
	}

	exec(`DELETE FROM items WHERE id = $1`, a)
	if leadOf(b) != nil || leadOf(c) == nil || *leadOf(c) != b {
		t.Fatal("deleting the lead did not promote the next version")
	}
	row = pool.QueryRow(ctx, `SELECT is_favorite FROM user_item_data WHERE item_id = $1 AND user_id = $2`, b, alice)
	if err := row.Scan(&fav); err != nil || !fav {
		t.Fatalf("data did not follow the new lead: fav %v err %v", fav, err)
	}
}
