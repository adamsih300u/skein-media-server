package artwork

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func asUser(all bool, libs ...uuid.UUID) context.Context {
	return db.WithScope(context.Background(), db.Scope{UserID: uuid.New(), AllLibraries: all, Libraries: libs})
}

// TestPostersPicksOnlyPostersOfTopLevelItems checks the pick skips items
// with no poster and episodes, caps the count, and tags each pick.
func TestPostersPicksOnlyPostersOfTopLevelItems(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := asUser(true)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, empty := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', '{/a}'), ($2, 'Bare', 'movies', '{/b}')`, lib, empty)

	withPoster := map[uuid.UUID]bool{}
	add := func(kind string, poster bool) uuid.UUID {
		id := uuid.New()
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, $3, $1::uuid::text, 'x', 'x')`, id, lib, kind)
		if poster {
			exec(`INSERT INTO item_images (item_id, kind, idx, source, location, path) VALUES ($1, 'primary', 0, 'local', 'local', '/p')`, id)
		}
		return id
	}
	for range 8 {
		withPoster[add("movie", true)] = true
	}
	add("movie", false)
	episode := add("episode", true)

	// Albums and books carry covers too, and so get tiles.
	musicLib := uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}')`, musicLib)
	album := uuid.New()
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'album', 'a', 'x', 'x')`, album, musicLib)
	exec(`INSERT INTO item_images (item_id, kind, idx, source, location, path) VALUES ($1, 'primary', 0, 'local', 'local', '/p')`, album)

	s := NewService(pool, t.TempDir())
	if m, err := s.Posters(ctx, []PosterSource{{ID: musicLib}}); err != nil || len(m[musicLib]) != 1 || m[musicLib][0].ItemID != album {
		t.Fatalf("music picks = %v, %v", m[musicLib], err)
	}
	got, err := s.Posters(ctx, []PosterSource{{ID: lib}, {ID: empty}})
	if err != nil {
		t.Fatal(err)
	}
	picks := got[lib]
	if len(picks) != posterPicks {
		t.Fatalf("picked %d posters, want %d", len(picks), posterPicks)
	}
	seen := map[uuid.UUID]bool{}
	for _, p := range picks {
		if !withPoster[p.ItemID] || p.ItemID == episode {
			t.Errorf("picked %s, which isn't a movie with a poster", p.ItemID)
		}
		if p.Tag == "" || seen[p.ItemID] {
			t.Errorf("pick %+v has no tag or repeats", p)
		}
		seen[p.ItemID] = true
	}
	if empties, ok := got[empty]; !ok || len(empties) != 0 {
		t.Errorf("library with no art = %v (present %v), want an empty entry", empties, ok)
	}

	again, err := s.Posters(ctx, []PosterSource{{ID: lib}})
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range again[lib] {
		if p != picks[i] {
			t.Fatalf("second call reshuffled within the TTL: %v vs %v", again[lib], picks)
		}
	}
}
