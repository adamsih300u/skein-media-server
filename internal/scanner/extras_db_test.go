package scanner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// TestScanAttachesExtras scans a movie folder with bonus videos and checks
// they land in extras (not items), attach to the right movie, and follow
// the files when they are removed.
func TestScanAttachesExtras(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	root := t.TempDir()
	touch := func(rel string) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	touch("Heat (1995)/Heat (1995).mkv")
	touch("Heat (1995)/Heat (1995)-trailer.mkv")
	touch("Heat (1995)/Featurettes/Making of.mkv")
	touch("Heat (1995)/Heat (1995)-sample.mkv") // never cataloged
	touch("Orphan-trailer.mkv")                 // no movie to attach to
	touch("Shorts/Some Film (2010)/Some Film (2010).mkv")

	q := dbq.New(pool)
	id := uuid.New()
	if _, err := q.CreateLibrary(ctx, dbq.CreateLibraryParams{ID: id, Name: "Movies", Kind: media.Movies, Paths: []string{root}}); err != nil {
		t.Fatal(err)
	}
	lib, err := q.GetLibrary(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	sc := New(scanstore.NewLocal(pool, ""), Options{FFprobe: "/nonexistent-ffprobe", Workers: 2}) // probe failures are not fatal
	scan := func() {
		t.Helper()
		if err := sc.Scan(ctx, scanstore.LibraryOf(lib), &Progress{}); err != nil {
			t.Fatal(err)
		}
	}
	extras := func() []string {
		t.Helper()
		rows, err := pool.Query(ctx, `SELECT e.kind || ':' || e.name || ' -> ' || i.name FROM extras e JOIN items i ON i.id = e.parent_id ORDER BY 1`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
		return out
	}
	var movies int
	count := func() {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM items WHERE kind = 'movie'`).Scan(&movies); err != nil {
			t.Fatal(err)
		}
	}

	scan()
	count()
	want := []string{"featurette:Making of -> Heat", "trailer:Trailer -> Heat"}
	if movies != 2 || !slices.Equal(extras(), want) {
		t.Fatalf("after scan: %d movies, extras %v; want 2 movies, %v", movies, extras(), want)
	}

	scan() // unchanged files change nothing
	if !slices.Equal(extras(), want) {
		t.Errorf("rescan changed extras: %v", extras())
	}

	if err := os.Remove(filepath.Join(root, "Heat (1995)/Heat (1995)-trailer.mkv")); err != nil {
		t.Fatal(err)
	}
	scan()
	if got := extras(); !slices.Equal(got, want[:1]) {
		t.Errorf("after removing the trailer: %v", got)
	}

	if err := os.RemoveAll(filepath.Join(root, "Heat (1995)")); err != nil {
		t.Fatal(err)
	}
	scan()
	count()
	if got := extras(); movies != 1 || len(got) != 0 {
		t.Errorf("after removing Heat: %d movies, extras %v", movies, got)
	}
}
