package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestExtrasVisibility checks that extras follow their library's access:
// a user without the library gets "not found" for the movie, its extras and
// each extra by id, and counts nothing for it.
func TestExtrasVisibility(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	open, secret := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Open', 'movies', '{/a}'), ($2, 'Secret', 'movies', '{/b}')`, open, secret)
	movie := func(lib uuid.UUID, name string) (id, extra uuid.UUID) {
		id, extra = uuid.New(), uuid.New()
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $1::uuid::text, $3, $3)`, id, lib, name)
		exec(`INSERT INTO extras (id, library_id, parent_id, kind, key, path, name) VALUES ($1, $2, $3, 'trailer', $1::uuid::text, '/x', 'Trailer')`, extra, lib, id)
		exec(`INSERT INTO extras (id, library_id, parent_id, kind, key, path, name) VALUES ($1, $2, $3, 'featurette', $1::uuid::text, '/y', 'Making of')`, uuid.New(), lib, id)
		return id, extra
	}
	heat, heatTrailer := movie(open, "Heat")
	hidden, hiddenTrailer := movie(secret, "Hidden")

	q := dbq.New(pool)
	bob, alice := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{bob, alice} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, AllLibraries: true})
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})

	if _, err := s.Extras(ctx, heat); err == nil {
		t.Error("unscoped Extras should fail")
	}
	list, err := s.Extras(aliceCtx, heat)
	if err != nil || len(list) != 2 || list[0].Name != "Trailer" {
		t.Fatalf("alice extras of Heat = %v, %v", list, err)
	}
	if _, err := s.Extras(aliceCtx, hidden); !errors.Is(err, ErrNotFound) {
		t.Errorf("alice extras of a hidden movie: %v, want ErrNotFound", err)
	}
	if _, err := s.Extra(aliceCtx, hiddenTrailer); !errors.Is(err, ErrNotFound) {
		t.Errorf("alice hidden extra by id: %v, want ErrNotFound", err)
	}
	if x, err := s.Extra(aliceCtx, heatTrailer); err != nil || x.ParentID != heat {
		t.Errorf("alice Heat trailer by id: %v, %v", x, err)
	}
	counts, err := s.ExtraCounts(aliceCtx, []uuid.UUID{heat, hidden})
	if err != nil || len(counts) != 1 || counts[heat] != (ExtraCount{Trailers: 1, Specials: 1}) {
		t.Errorf("alice counts = %v, %v", counts, err)
	}
	if list, err := s.Extras(bobCtx, hidden); err != nil || len(list) != 2 {
		t.Errorf("bob extras of Hidden = %v, %v", list, err)
	}
}
