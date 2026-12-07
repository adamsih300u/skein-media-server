package catalog

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// TestSortByArtist orders albums by artist, then each artist's own releases
// oldest first.
func TestSortByArtist(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, abba, zz := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}')`, lib)
	for id, name := range map[uuid.UUID]string{abba: "abba", zz: "zz top"} {
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'artist', $3, $3, $3)`, id, lib, name)
	}
	for _, a := range []struct {
		artist uuid.UUID
		name   string
		year   int
	}{{zz, "a first", 1973}, {abba, "waterloo", 1974}, {abba, "arrival", 1976}} {
		exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, year) VALUES ($1, $2, $3, $3, 'album', $4, $4, $4, $5)`,
			uuid.New(), lib, a.artist, a.name, a.year)
	}
	user := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: user, Name: "u", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	scoped := db.WithScope(ctx, db.Scope{UserID: user, AllLibraries: true})
	for desc, want := range map[bool][]string{
		false: {"waterloo", "arrival", "a first"},
		true:  {"a first", "waterloo", "arrival"},
	} {
		page, err := s.Items(scoped, Query{Kinds: []media.ItemKind{media.Album}, Sort: SortArtist, Desc: desc, Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, it := range page.Items {
			got = append(got, it.Name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("desc=%v: %v, want %v", desc, got, want)
		}
	}
}
