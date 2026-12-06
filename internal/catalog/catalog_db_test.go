package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// TestCatalogScoped drives the Store the way the APIs do: a Movies-only
// user and an all-libraries user, each with their own watch state.
func TestCatalogScoped(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	movies, shows := uuid.New(), uuid.New()
	heat, wire, s1, e1, e2 := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	alice, bob := uuid.New(), uuid.New()
	q := dbq.New(pool)
	for _, u := range []uuid.UUID{alice, bob} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	exec := func(sql string, args ...any) {
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', '{/m}'), ($2, 'TV', 'shows', '{/s}')`, movies, shows)
	item := `INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, index_number)
		VALUES ($1, $2, $3, $4, $5, $1::uuid::text, $6, $6, $7)`
	exec(item, heat, movies, nil, nil, "movie", "Heat", nil)
	exec(item, wire, shows, nil, nil, "series", "Wire", nil)
	exec(item, s1, shows, wire, wire, "season", "Season 1", 1)
	exec(item, e1, shows, s1, wire, "episode", "Ep 1", 1)
	exec(item, e2, shows, s1, wire, "episode", "Ep 2", 2)
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{movies}})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, AllLibraries: true})

	if _, err := s.Items(ctx, Query{}); !errors.Is(err, db.ErrNoScope) {
		t.Errorf("unscoped Items: %v, want ErrNoScope", err)
	}
	libs, err := s.Libraries(aliceCtx)
	if err != nil || len(libs) != 1 || libs[0].ID != movies {
		t.Errorf("alice libraries: %+v %v", libs, err)
	}
	page, err := s.Items(aliceCtx, Query{Search: "e"})
	if err != nil || page.Total != 1 {
		t.Errorf("alice search: total %d %v, want 1 (Heat)", page.Total, err)
	}
	if _, err := s.Item(aliceCtx, e1); !errors.Is(err, ErrNotFound) {
		t.Errorf("alice item in hidden library: %v, want ErrNotFound", err)
	}
	if _, err := s.Library(aliceCtx, shows); !errors.Is(err, ErrNotFound) {
		t.Errorf("alice hidden library: %v", err)
	}
	if _, err := s.SetPlayed(aliceCtx, wire, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("alice marks hidden series: %v", err)
	}

	// Bob watches one episode: the season shows 1 unplayed and isn't played.
	if _, err := s.SetPlayed(bobCtx, e1, true); err != nil {
		t.Fatal(err)
	}
	d, err := s.SetFavorite(bobCtx, wire, true)
	if err != nil || !d.IsFavorite || d.UnplayedCount == nil || *d.UnplayedCount != 1 || d.Played {
		t.Errorf("bob series data: %+v %v", d, err)
	}
	played := true
	page, err = s.Items(bobCtx, Query{Kinds: []media.ItemKind{media.Episode}, Played: &played})
	if err != nil || page.Total != 1 || page.Items[0].ID != e1 || !page.UserData[e1].Played {
		t.Errorf("bob played episodes: %+v %v", page, err)
	}
	unplayed := false
	page, _ = s.Items(bobCtx, Query{Kinds: []media.ItemKind{media.Episode}, Played: &unplayed})
	if page.Total != 1 || page.Items[0].ID != e2 {
		t.Errorf("bob unplayed episodes: total %d", page.Total)
	}
	page, _ = s.Items(bobCtx, Query{Favorite: &played})
	if page.Total != 1 || page.Items[0].ID != wire {
		t.Errorf("bob favorites: total %d", page.Total)
	}
	// Ratings: Bob's own, range checked, and a hidden item is not found.
	if d, err := s.SetRating(bobCtx, wire, 4); err != nil || d.Rating != 4 {
		t.Errorf("bob rates: %+v %v", d, err)
	}
	if _, err := s.SetRating(bobCtx, wire, 6); !errors.Is(err, ErrInvalid) {
		t.Errorf("rating 6: %v", err)
	}
	if _, err := s.SetRating(aliceCtx, wire, 5); !errors.Is(err, ErrNotFound) {
		t.Errorf("alice rates hidden series: %v", err)
	}
	// Marking the season played fills it in; the series follows.
	if d, err = s.SetPlayed(bobCtx, s1, true); err != nil || !d.Played || *d.UnplayedCount != 0 {
		t.Errorf("bob season played: %+v %v", d, err)
	}
	ud, _ := s.UserData(bobCtx, []Item{{ID: wire, Kind: media.Series}})
	if !ud[wire].Played {
		t.Errorf("series not played after its only season: %+v", ud[wire])
	}
	// Alice (Movies only) sees none of Bob's state on Heat, and her own is separate.
	if _, err := s.SetPlayed(bobCtx, heat, true); err != nil {
		t.Fatal(err)
	}
	ud, _ = s.UserData(aliceCtx, []Item{{ID: heat, Kind: media.Movie}})
	if ud[heat].Played {
		t.Error("alice sees bob's watch state")
	}
	// Unplay resets the count.
	if d, _ = s.SetPlayed(bobCtx, heat, false); d.Played || d.PlayCount != 0 {
		t.Errorf("unplayed: %+v", d)
	}
}
