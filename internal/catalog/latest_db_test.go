package catalog

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestLatestGroups checks the grouping rule: one new episode stands alone,
// several in one season fold into the season, several across seasons into
// the series, and hidden libraries and watched episodes drop out.
func TestLatestGroups(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	movies, shows := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', '{/m}'), ($2, 'TV', 'shows', '{/s}')`, movies, shows)
	add := func(lib uuid.UUID, parent, series *uuid.UUID, kind, name string, ago int) uuid.UUID {
		id := uuid.New()
		exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, date_added)
			VALUES ($1, $2, $3, $4, $5, $1::uuid::text, $6, $6, now() - $7 * interval '1 minute')`,
			id, lib, parent, series, kind, name, ago)
		return id
	}
	heat := add(movies, nil, nil, "movie", "Heat", 50)
	wire := add(shows, nil, nil, "series", "Wire", 90)
	wire1 := add(shows, &wire, &wire, "season", "S1", 90)
	wireE1 := add(shows, &wire1, &wire, "episode", "W1", 40)
	wireE2 := add(shows, &wire1, &wire, "episode", "W2", 10)
	fargo := add(shows, nil, nil, "series", "Fargo", 90)
	fargo1 := add(shows, &fargo, &fargo, "season", "S1", 90)
	fargoE1 := add(shows, &fargo1, &fargo, "episode", "F1", 20)
	lost := add(shows, nil, nil, "series", "Lost", 90)
	lost1 := add(shows, &lost, &lost, "season", "S1", 90)
	lost2 := add(shows, &lost, &lost, "season", "S2", 90)
	add(shows, &lost1, &lost, "episode", "L1", 30)
	add(shows, &lost2, &lost, "episode", "L2", 5)

	q := dbq.New(pool)
	bob, alice := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{bob, alice} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, AllLibraries: true})
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{movies}})
	unplayed := false
	check := func(c context.Context, want []uuid.UUID, counts []int) {
		t.Helper()
		page, err := s.Latest(c, Query{Played: &unplayed})
		if err != nil || len(page.Items) != len(want) {
			t.Fatalf("latest: %d items, %v; want %d", len(page.Items), err, len(want))
		}
		for i, id := range want {
			if page.Items[i].ID != id || page.NewCount[id] != counts[i] {
				t.Errorf("tile %d: %s x%d, want %s x%d", i, page.Items[i].Name, page.NewCount[page.Items[i].ID], id, counts[i])
			}
		}
	}

	if _, err := s.Latest(ctx, Query{}); err == nil {
		t.Error("unscoped Latest should fail")
	}
	// Newest first: Lost (series, two seasons), Wire (season), Fargo (episode), Heat.
	check(bobCtx, []uuid.UUID{lost, wire1, fargoE1, heat}, []int{2, 2, 1, 1})
	check(aliceCtx, []uuid.UUID{heat}, []int{1})

	// Watching one Wire episode leaves a single new one, shown as that episode.
	if _, err := s.SetPlayed(bobCtx, wireE1, true); err != nil {
		t.Fatal(err)
	}
	check(bobCtx, []uuid.UUID{lost, wireE2, fargoE1, heat}, []int{2, 1, 1, 1})
	// Watching the rest drops the tile; Alice's row never changed.
	if _, err := s.SetPlayed(bobCtx, fargo, true); err != nil {
		t.Fatal(err)
	}
	check(bobCtx, []uuid.UUID{lost, wireE2, heat}, []int{2, 1, 1})
	check(aliceCtx, []uuid.UUID{heat}, []int{1})
}
