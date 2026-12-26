package catalog

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// filterFixture is two libraries: Movies with four titles and Shows with one
// tagged show, whose season carries the show's tag too.
type filterFixture struct {
	store         *Store
	movies, shows uuid.UUID
	scope         func(db.Scope) context.Context
	exec          func(sql string, args ...any)
}

func newFilterFixture(t *testing.T) filterFixture {
	t.Helper()
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	f := filterFixture{store: NewStore(pool), movies: uuid.New(), shows: uuid.New()}
	f.exec = func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	f.exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', '{/m}'), ($2, 'Shows', 'shows', '{/s}')`, f.movies, f.shows)
	add := func(lib uuid.UUID, kind media.ItemKind, name string, tags []string, nfo, fetched string) {
		id := uuid.New()
		f.exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, tags) VALUES ($1, $2, $3, $1::uuid::text, $4, $5, $6)`,
			id, lib, string(kind), name, media.SortName(name), tags)
		f.exec(`INSERT INTO item_metadata (item_id, library_id, nfo, fetched) VALUES ($1, $2, $3::jsonb, $4::jsonb)
			ON CONFLICT (item_id) DO UPDATE SET nfo = EXCLUDED.nfo, fetched = EXCLUDED.fetched`, id, lib, nfo, fetched)
	}
	add(f.movies, media.Movie, "Elf", []string{"christmas"}, `{"genres":["Comedy"," Kids "]}`, `{"genres":["Drama"]}`)
	add(f.movies, media.Movie, "Scrooged", []string{"christmas", "nfh"}, `{"genres":[]}`, `{"genres":["Comedy"]}`)
	add(f.movies, media.Movie, "Tombstone", []string{}, `{"genres":["Western"]}`, `{}`)
	add(f.movies, media.Movie, "Zulu", []string{"nfh"}, `{"genres":["Action & Adventure","Action"]}`, `{}`)
	add(f.shows, media.Series, "Holiday Baking", []string{"christmas"}, `{"genres":["Food"]}`, `{}`)
	add(f.shows, media.Season, "Season 1", []string{"christmas"}, `{}`, `{}`)

	user := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: user, Name: user.String(), PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	f.scope = func(s db.Scope) context.Context {
		s.UserID = user
		return db.WithScope(ctx, s)
	}
	return f
}

func titlesOf(p Page) []string {
	out := make([]string, len(p.Items))
	for i, it := range p.Items {
		out[i] = it.Name
	}
	return out
}

// TestGenresFoldCountAndNarrow checks layer order, spelling folds and that
// the letters fit the narrowed list.
func TestGenresFoldCountAndNarrow(t *testing.T) {
	f := newFilterFixture(t)
	all := f.scope(db.Scope{AllLibraries: true})
	got, err := f.store.Filters(all, Query{LibraryID: &f.movies})
	if err != nil {
		t.Fatal(err)
	}
	want := []GenreCount{{"Action", 1}, {"Adventure", 1}, {"Children", 1}, {"Comedy", 2}, {"Western", 1}}
	if !slices.Equal(got.Genres, want) {
		t.Errorf("genres %v, want %v", got.Genres, want)
	}
	q := Query{LibraryID: &f.movies, TitleGenre: "Comedy", Sort: SortName}
	page, err := f.store.Items(all, q)
	if err != nil || !slices.Equal(titlesOf(page), []string{"Elf", "Scrooged"}) || page.Total != 2 {
		t.Fatalf("Comedy: %v, total %d, %v", titlesOf(page), page.Total, err)
	}
	letters, err := f.store.Letters(all, q)
	if err != nil || !slices.Equal(letters, []Letter{{"E", 0}, {"S", 1}}) {
		t.Errorf("letters %v, %v", letters, err)
	}

	// An edit replaces the other layers.
	f.exec(`UPDATE item_metadata SET edited = '{"genres":["Holiday"]}' WHERE item_id = (SELECT id FROM items WHERE name = 'Elf')`)
	if page, err = f.store.Items(all, q); err != nil || !slices.Equal(titlesOf(page), []string{"Scrooged"}) {
		t.Errorf("after the edit: %v, %v", titlesOf(page), err)
	}

	// A blocked tag leaves its titles out of the counts.
	narrow, err := f.store.Filters(f.scope(db.Scope{AllLibraries: true, BlockTags: []string{"nfh"}}), Query{LibraryID: &f.movies})
	if err != nil || !slices.Equal(narrow.Genres, []GenreCount{{"Holiday", 1}, {"Western", 1}}) {
		t.Errorf("blocked: %v, %v", narrow.Genres, err)
	}
}

// TestCollectionsFollowTagsAndAccess checks that a collection crosses
// libraries, holds no seasons, and disappears for someone who sees none of it.
func TestCollectionsFollowTagsAndAccess(t *testing.T) {
	f := newFilterFixture(t)
	all := f.scope(db.Scope{AllLibraries: true})
	if libs, err := f.store.WithCollections(all, nil); err != nil || len(libs) != 0 {
		t.Fatalf("a Collections library with no collections: %v, %v", libs, err)
	}
	c, err := f.store.SaveCollection(all, nil, " Christmas ", "Christmas")
	if err != nil || c.Name != "Christmas" || c.Tag != "christmas" || c.ItemCount != 3 {
		t.Fatalf("saved %+v, %v", c, err)
	}
	if _, err := f.store.SaveCollection(all, nil, "Holidays", "christmas"); !errors.Is(err, ErrInvalid) {
		t.Errorf("a second collection for the tag: %v", err)
	}
	libs, err := f.store.WithCollections(all, nil)
	if err != nil || len(libs) != 1 || libs[0].ID != CollectionsLibraryID || libs[0].ItemCount != 1 {
		t.Errorf("library %+v, %v", libs, err)
	}

	q := Query{CollectionID: &c.ID, Kinds: titleKinds, Sort: SortName}
	page, err := f.store.Items(all, q)
	if err != nil || !slices.Equal(titlesOf(page), []string{"Elf", "Holiday Baking", "Scrooged"}) {
		t.Errorf("titles %v, %v", titlesOf(page), err)
	}
	in, err := f.store.Filters(all, Query{LibraryID: &f.movies})
	if err != nil || !slices.Equal(in.Collections, []CollectionCount{{c.ID, "Christmas", 2}}) {
		t.Errorf("in Movies: %v, %v", in.Collections, err)
	}

	blocked := f.scope(db.Scope{AllLibraries: true, BlockTags: []string{"christmas"}})
	if list, err := f.store.Collections(blocked); err != nil || len(list) != 0 {
		t.Errorf("a blocked tag still shows %v, %v", list, err)
	}
	if page, err := f.store.Items(blocked, q); err != nil || page.Total != 0 {
		t.Errorf("a blocked collection lists %v, %v", titlesOf(page), err)
	}
	one := f.scope(db.Scope{Libraries: []uuid.UUID{f.shows}})
	if list, err := f.store.Collections(one); err != nil || len(list) != 1 || list[0].ItemCount != 1 {
		t.Errorf("Shows only: %+v, %v", list, err)
	}

	if err := f.store.DeleteCollection(all, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.store.DeleteCollection(all, c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete: %v", err)
	}
}
