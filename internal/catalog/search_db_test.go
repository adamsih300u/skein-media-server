package catalog

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// TestSearchFindsWhatItemsSay checks that search reads plot, genres and cast,
// falls back to any-word for sentences, ranks name hits first, and never
// returns an item the caller can't see.
func TestSearchFindsWhatItemsSay(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
	q := dbq.New(pool)
	open, secret := uuid.New(), uuid.New()
	for _, l := range []struct {
		id   uuid.UUID
		name string
	}{{open, "Open"}, {secret, "Secret"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, $2, 'shows', ARRAY['/'||$2])`, l.id, l.name); err != nil {
			t.Fatal(err)
		}
	}
	add := func(lib uuid.UUID, name string, m media.Metadata) uuid.UUID {
		t.Helper()
		id := uuid.New()
		if _, err := pool.Exec(ctx, `INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'series', $4, $3, $3)`, id, lib, name, id.String()); err != nil {
			t.Fatal(err)
		}
		if err := q.UpsertFetchedMetadata(ctx, dbq.UpsertFetchedMetadataParams{ItemID: id, LibraryID: lib, Fetched: m}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	bake := add(open, "Holiday Baking Championship", media.Metadata{
		Overview: "Bakers compete to cook festive Christmas desserts.", Genres: []string{"Reality"},
		Cast: []media.Person{{Name: "Duff Goldman"}},
	})
	carol := add(open, "A Christmas Carol", media.Metadata{Overview: "A miser meets three ghosts."})
	add(open, "Gardening Hour", media.Metadata{Overview: "Spring planting."})
	hidden := add(secret, "Secret Christmas Cooking", media.Metadata{Overview: "Cooking for Christmas."})

	alice := uuid.New()
	if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: alice, Name: "alice", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	ctx = db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})

	ids := func(search string) []uuid.UUID {
		t.Helper()
		page, err := s.Items(ctx, Query{Search: search})
		if err != nil {
			t.Fatal(err)
		}
		out := make([]uuid.UUID, len(page.Items))
		for i, it := range page.Items {
			out[i] = it.ID
		}
		return out
	}
	only := func(got []uuid.UUID, want uuid.UUID) bool { return len(got) == 1 && got[0] == want }

	if got := ids("festive desserts"); !only(got, bake) {
		t.Errorf("plot words: %v, want only the baking show", got)
	}
	if got := ids("duff goldman"); !only(got, bake) {
		t.Errorf("cast name: %v", got)
	}
	if got := ids("reality"); !only(got, bake) {
		t.Errorf("genre: %v", got)
	}
	if got := ids("christmas"); len(got) != 2 || got[0] != carol {
		t.Errorf("christmas: %v, want the title match first, then the plot match", got)
	}
	// Not every word is in one record, so the any-word fallback answers.
	got := ids("cooking show about christmas")
	if len(got) == 0 || got[0] != bake {
		t.Errorf("sentence search: %v, want the baking show first", got)
	}
	for _, text := range []string{"christmas", "cooking show about christmas", "secret"} {
		for _, id := range ids(text) {
			if id == hidden {
				t.Errorf("%q returned an item from a library the caller can't see", text)
			}
		}
	}
	if got := ids("bak"); !only(got, bake) {
		t.Errorf("name fragment: %v", got)
	}
}
