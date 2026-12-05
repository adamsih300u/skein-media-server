package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// execOne runs a batch and returns its first error.
func execOne(exec func(func(int, error))) error {
	var first error
	exec(func(_ int, err error) {
		if err != nil && first == nil {
			first = err
		}
	})
	return first
}

// TestTagRulesFollowRLS checks the whole tag path against a real database:
// NFO tags on a show reach its episodes, block beats allow, an empty allow
// list restricts nothing, and a blocked item's metadata is hidden too.
func TestTagRulesFollowRLS(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, show, ep, movie, plain := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'L', 'shows', '{/a}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES
		($1, $4, 'series', 'show', 'Show', 'Show'), ($2, $4, 'movie', 'm', 'Movie', 'Movie'), ($3, $4, 'movie', 'p', 'Plain', 'Plain')`,
		show, movie, plain, lib)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name)
		VALUES ($1, $2, $3, $3, 'episode', 'ep', 'Ep', 'Ep')`, ep, lib, show)

	q := dbq.New(pool)
	put := func(id uuid.UUID, tags ...string) {
		t.Helper()
		if err := execOne(q.UpsertNFOMetadata(ctx, []dbq.UpsertNFOMetadataParams{{
			ItemID: id, LibraryID: lib, Nfo: media.Metadata{Overview: "text", Tags: tags},
		}}).Exec); err != nil {
			t.Fatal(err)
		}
	}
	put(show, "Mature", "kids-ok")
	put(movie, "kids-ok")
	put(plain)
	put(ep)
	if err := q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: lib}); err != nil {
		t.Fatal(err)
	}

	user := uuid.New()
	exec(`INSERT INTO users (id, name, password_hash) VALUES ($1, 'u', 'x')`, user)
	count := func(s db.Scope, table string) int {
		t.Helper()
		s.UserID = user
		s.AllLibraries = true
		var n int
		err := db.Read(db.WithScope(ctx, s), pool, func(_ *dbq.Queries, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n)
		})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Four items: show, its episode (inherits "mature"), a kids-ok movie, a plain movie.
	cases := []struct {
		name  string
		scope db.Scope
		want  int
	}{
		{"no rules", db.Scope{}, 4},
		{"block mature hides show and episode", db.Scope{BlockTags: []string{"mature"}}, 2},
		{"allow kids-ok", db.Scope{AllowTags: []string{"kids-ok"}}, 3},
		{"block beats allow", db.Scope{AllowTags: []string{"kids-ok"}, BlockTags: []string{"mature"}}, 1},
		{"unknown allow shows nothing", db.Scope{AllowTags: []string{"nope"}}, 0},
	}
	for _, c := range cases {
		if got := count(c.scope, "items"); got != c.want {
			t.Errorf("%s: %d items visible, want %d", c.name, got, c.want)
		}
	}
	if got := count(db.Scope{BlockTags: []string{"mature"}}, "item_metadata"); got != 2 {
		t.Errorf("metadata rows visible with mature blocked = %d, want 2", got)
	}
}
