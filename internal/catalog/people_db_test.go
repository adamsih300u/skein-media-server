package catalog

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

// TestCreditsFollowCastAndVisibility checks that cast becomes one person row
// per name across items, keeps billing order, rebuilds when the cast changes,
// and that a person whose only credits are hidden is hidden too.
func TestCreditsFollowCastAndVisibility(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	q := dbq.New(pool)
	open, secret := uuid.New(), uuid.New()
	for _, l := range []struct {
		id   uuid.UUID
		name string
	}{{open, "Open"}, {secret, "Secret"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, $2, 'movies', ARRAY['/'||$2])`, l.id, l.name); err != nil {
			t.Fatal(err)
		}
	}
	add := func(lib uuid.UUID, name string, cast ...media.Person) uuid.UUID {
		t.Helper()
		id := uuid.New()
		if _, err := pool.Exec(ctx, `INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $3, $4, $4)`, id, lib, id.String(), name); err != nil {
			t.Fatal(err)
		}
		if err := q.UpsertFetchedMetadata(ctx, dbq.UpsertFetchedMetadataParams{ItemID: id, LibraryID: lib, Fetched: media.Metadata{Cast: cast}}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	a := add(open, "Big", media.Person{Name: "Tom Hanks", Role: "Josh"}, media.Person{Name: "Elizabeth Perkins"})
	add(open, "Cast Away", media.Person{Name: "tom hanks ", Role: "Chuck"})
	add(secret, "Hidden", media.Person{Name: "Only Hidden"}, media.Person{Name: "Tom Hanks"})

	n := func(sql string, args ...any) int {
		t.Helper()
		var c int
		if err := pool.QueryRow(ctx, sql, args...).Scan(&c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	if got := n(`SELECT count(*) FROM people`); got != 3 {
		t.Errorf("people = %d, want 3 (Tom Hanks merged across items)", got)
	}
	var ord int
	if err := pool.QueryRow(ctx, `SELECT c.ord FROM item_credits c JOIN people p ON p.id = c.person_id WHERE c.item_id = $1 AND p.name = 'Elizabeth Perkins'`, a).Scan(&ord); err != nil || ord != 1 {
		t.Errorf("billing order = %d (%v), want 1", ord, err)
	}

	// A changed cast replaces the old credits.
	if err := q.UpsertFetchedMetadata(ctx, dbq.UpsertFetchedMetadataParams{ItemID: a, LibraryID: open, Fetched: media.Metadata{Cast: []media.Person{{Name: "Robert Loggia"}}}}); err != nil {
		t.Fatal(err)
	}
	if got := n(`SELECT count(*) FROM item_credits WHERE item_id = $1`, a); got != 1 {
		t.Errorf("credits after recast = %d, want 1", got)
	}

	alice := uuid.New()
	if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: alice, Name: "alice", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	sctx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})
	err := db.Read(sctx, pool, func(_ *dbq.Queries, tx pgx.Tx) error {
		var names []string
		rows, err := tx.Query(sctx, `SELECT name FROM people ORDER BY name`)
		if err != nil {
			return err
		}
		names, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, name := range names {
			if name == "Only Hidden" {
				t.Errorf("a person with only hidden credits is visible: %v", names)
			}
		}
		if len(names) != 2 { // Tom Hanks (open credit) and Robert Loggia
			t.Errorf("visible people = %v, want 2", names)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
