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

// TestMetadataResolveAndVisibility checks that a library's metadata source
// decides which layer shows, per field, and that a hidden library's
// metadata is never returned.
func TestMetadataResolveAndVisibility(t *testing.T) {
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
	q := dbq.New(pool)
	add := func(lib uuid.UUID, name string) Item {
		id := uuid.New()
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $1::uuid::text, $3, $3)`, id, lib, name)
		if err := execOne(q.UpsertNFOMetadata(ctx, []dbq.UpsertNFOMetadataParams{{
			ItemID: id, LibraryID: lib, Nfo: media.Metadata{Overview: "nfo plot"},
		}}).Exec); err != nil {
			t.Fatal(err)
		}
		if err := q.UpsertFetchedMetadata(ctx, dbq.UpsertFetchedMetadataParams{
			ItemID: id, LibraryID: lib, Fetched: media.Metadata{Overview: "tmdb plot", Tagline: "tmdb tagline"},
		}); err != nil {
			t.Fatal(err)
		}
		it, err := q.GetItem(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return it
	}
	heat, hidden := add(open, "Heat"), add(secret, "Hidden")

	alice := uuid.New()
	if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: alice, Name: "alice", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})

	got, err := s.Metadata(aliceCtx, []Item{heat, hidden})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got[hidden.ID]; ok {
		t.Error("metadata of a hidden library was returned")
	}
	if m := got[heat.ID]; m.Overview != "nfo plot" || m.Tagline != "tmdb tagline" {
		t.Errorf("nfo_first = %+v, want nfo plot with the fetched tagline filling the gap", m)
	}

	fetchFirst := media.MetaFetchFirst
	if _, err := s.UpdateLibraryOptions(ctx, open, media.OptionsPatch{MetadataSource: &fetchFirst}, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	got, err = s.Metadata(aliceCtx, []Item{heat})
	if err != nil || got[heat.ID].Overview != "tmdb plot" {
		t.Errorf("fetch_first = %+v, %v", got[heat.ID], err)
	}
}

// TestRescanMetadataMarksItemsDue checks the reset makes both layers due.
func TestRescanMetadataMarksItemsDue(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
	lib, id := uuid.New(), uuid.New()
	for _, sql := range []string{
		`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'L', 'movies', '{/a}')`,
	} {
		if _, err := pool.Exec(ctx, sql, lib); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', 'k', 'M', 'M')`, id, lib); err != nil {
		t.Fatal(err)
	}
	q := dbq.New(pool)
	if err := q.UpsertFetchedMetadata(ctx, dbq.UpsertFetchedMetadataParams{ItemID: id, LibraryID: lib}); err != nil {
		t.Fatal(err)
	}
	if err := s.RequestMetadataRescan(ctx, lib); err != nil {
		t.Fatal(err)
	}
	var fetchedAt, nfoAt *string
	if err := pool.QueryRow(ctx, `SELECT fetched_at::text, nfo_at::text FROM item_metadata WHERE item_id = $1`, id).Scan(&fetchedAt, &nfoAt); err != nil {
		t.Fatal(err)
	}
	if fetchedAt != nil || nfoAt != nil {
		t.Errorf("after rescan fetched_at=%v nfo_at=%v, want both NULL", fetchedAt, nfoAt)
	}
	if err := s.RequestMetadataRescan(ctx, uuid.New()); err != ErrNotFound {
		t.Errorf("unknown library: %v, want ErrNotFound", err)
	}
}

func execOne(exec func(func(int, error))) error {
	var first error
	exec(func(_ int, err error) {
		if err != nil && first == nil {
			first = err
		}
	})
	return first
}
