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

// TestPersonTitles checks that a person's page lists only the titles the
// caller can see, and that a person with no visible title does not exist.
func TestPersonTitles(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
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
	big := add(open, "Big", media.Person{Name: "Tom Hanks"}, media.Person{Name: "Elizabeth Perkins"})
	add(open, "Cast Away", media.Person{Name: "tom hanks "})
	add(open, "Unrelated", media.Person{Name: "Someone Else"})
	add(secret, "Hidden", media.Person{Name: "Tom Hanks"}, media.Person{Name: "Only Hidden"})

	alice := uuid.New()
	if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: alice, Name: "alice", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	ctx = db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})

	ids, err := s.PersonIDs(ctx, []string{" Tom Hanks", "Only Hidden", "Nobody"})
	if err != nil {
		t.Fatal(err)
	}
	hanks, ok := ids[PersonKey("Tom Hanks")]
	if !ok || len(ids) != 1 {
		t.Fatalf("PersonIDs = %v, want only Tom Hanks", ids)
	}

	page, err := s.Items(ctx, Query{PersonID: &hanks, Sort: SortName})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || page.Items[0].Name != "Big" || page.Items[1].Name != "Cast Away" {
		t.Errorf("Tom Hanks titles = %d %v, want Big and Cast Away (not Hidden)", page.Total, page.Items)
	}
	if page.Items[0].ID != big {
		t.Errorf("first title id = %v, want %v", page.Items[0].ID, big)
	}

	p, err := s.Person(ctx, hanks)
	if err != nil || p.Name != "Tom Hanks" {
		t.Errorf("Person = %+v, %v; want Tom Hanks", p, err)
	}

	var hiddenOnly uuid.UUID
	if err := pool.QueryRow(context.Background(), `SELECT id FROM people WHERE name = 'Only Hidden'`).Scan(&hiddenOnly); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Person(ctx, hiddenOnly); !errors.Is(err, ErrNotFound) {
		t.Errorf("hidden-only person: err = %v, want ErrNotFound", err)
	}
}
