package catalog

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// A videos library's items are stored as movies, but "recently added" shows
// them only when that library is asked for.
func TestLatestLeavesOutVideos(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	movies, videos := uuid.New(), uuid.New()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', '{/m}'), ($2, 'Shorts', 'videos', '{/v}')`, movies, videos)
	for lib, name := range map[uuid.UUID]string{movies: "Heat", videos: "Sleigh ride"} {
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $3, $3, $3)`, uuid.New(), lib, name)
	}
	s := NewStore(pool)
	scoped := db.WithScope(ctx, db.Scope{UserID: uuid.New(), AllLibraries: true})
	for _, c := range []struct {
		library *uuid.UUID
		want    string
	}{{nil, "Heat"}, {&videos, "Sleigh ride"}, {&movies, "Heat"}} {
		page, err := s.Latest(scoped, Query{LibraryID: c.library})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || page.Items[0].Name != c.want {
			t.Errorf("library %v: %+v, want only %s", c.library, page.Items, c.want)
		}
	}
}
