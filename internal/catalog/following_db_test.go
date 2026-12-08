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

// TestFollowing walks a show across seasons, and checks that specials and
// hidden libraries are not walked into.
func TestFollowing(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	library, show := uuid.New(), uuid.New()
	special, one, two, three := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'TV', 'shows', '{/tv}')`, library); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'series', 's', 'Show', 'show')`, show, library); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO items (id, library_id, series_id, kind, key, name, sort_name, parent_index_number, index_number) VALUES
		($1, $5, $6, 'episode', 'sp', 'Special', 'special', 0, 1),
		($2, $5, $6, 'episode', 'a', 'One', 'one', 1, 1),
		($3, $5, $6, 'episode', 'b', 'Two', 'two', 1, 2),
		($4, $5, $6, 'episode', 'c', 'Three', 'three', 2, 1)`, special, one, two, three, library, show); err != nil {
		t.Fatal(err)
	}
	user := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: user, Name: "u", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	mine := db.WithScope(ctx, db.Scope{UserID: user, Libraries: []uuid.UUID{library}})

	for from, want := range map[uuid.UUID]uuid.UUID{one: two, two: three, three: uuid.Nil, special: uuid.Nil} {
		page, err := s.Following(mine, from)
		if err != nil {
			t.Fatal(err)
		}
		got := uuid.Nil
		if len(page.Items) == 1 {
			got = page.Items[0].ID
		}
		if got != want {
			t.Errorf("after %s: %s, want %s", from, got, want)
		}
	}
	none := db.WithScope(ctx, db.Scope{UserID: user})
	if _, err := s.Following(none, one); !errors.Is(err, ErrNotFound) {
		t.Errorf("hidden library: %v", err)
	}
}
