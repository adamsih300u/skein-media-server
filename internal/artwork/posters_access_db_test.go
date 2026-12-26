package artwork

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestPostersFollowAccess checks picks never cross an access boundary, are
// shared between users who see the same things, and change the moment a
// user's access does.
func TestPostersFollowAccess(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	bg := context.Background()
	libA, libB := uuid.New(), uuid.New()
	for _, l := range []uuid.UUID{libA, libB} {
		if _, err := pool.Exec(bg, `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'lib', 'movies', ARRAY['/p'])`, l); err != nil {
			t.Fatal(err)
		}
		for range 3 {
			id := uuid.New()
			if _, err := pool.Exec(bg, `INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $1::uuid::text, 'x', 'x')`, id, l); err != nil {
				t.Fatal(err)
			}
			if _, err := pool.Exec(bg, `INSERT INTO item_images (item_id, kind, idx, source, location, path) VALUES ($1, 'primary', 0, 'local', 'local', '/p')`, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	s := NewService(pool, t.TempDir())

	// An admin warms the cache for libB first.
	if got, err := s.Posters(asUser(true), []PosterSource{{ID: libB}}); err != nil || len(got[libB]) == 0 {
		t.Fatalf("admin picks = %v, %v", got, err)
	}

	// A user limited to libA, asking about libB, must get nothing.
	narrow := asUser(false, libA)
	got, err := s.Posters(narrow, []PosterSource{{ID: libA}, {ID: libB}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got[libB]) != 0 {
		t.Errorf("narrow user got %d posters from a library they can't see", len(got[libB]))
	}
	if len(got[libA]) == 0 {
		t.Error("narrow user got no posters from their own library")
	}

	// Access widens: a different key, so libB fills in without waiting out the TTL.
	wide := asUser(false, libA, libB)
	got, err = s.Posters(wide, []PosterSource{{ID: libB}})
	if err != nil || len(got[libB]) == 0 {
		t.Errorf("after access grew, libB picks = %v, %v", got[libB], err)
	}

	// Access shrinks back: libB's picks must disappear at once.
	got, err = s.Posters(narrow, []PosterSource{{ID: libB}})
	if err != nil || len(got[libB]) != 0 {
		t.Errorf("after access shrank, libB picks = %v, %v", got[libB], err)
	}

	if _, err := s.Posters(bg, []PosterSource{{ID: libA}}); !errors.Is(err, db.ErrNoScope) {
		t.Errorf("no scope: err = %v, want ErrNoScope", err)
	}
}

func TestScopeKey(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	same := func(x, y db.Scope) bool { return x.Key() == y.Key() }
	if !same(db.Scope{Libraries: []uuid.UUID{a, b}}, db.Scope{UserID: uuid.New(), Libraries: []uuid.UUID{b, a}}) {
		t.Error("same libraries in another order or for another user should share a key")
	}
	if same(db.Scope{Libraries: []uuid.UUID{a}}, db.Scope{Libraries: []uuid.UUID{a, b}}) {
		t.Error("different libraries must not share a key")
	}
	if same(db.Scope{AllLibraries: true}, db.Scope{Libraries: []uuid.UUID{a}}) {
		t.Error("all libraries must not share a key with a subset")
	}
}
