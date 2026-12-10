package tagwrite_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanner"
	"github.com/adamsih300u/skein/internal/scanstore"
	"github.com/adamsih300u/skein/internal/tagwrite"
)

// TestSaveRereadsFolder writes an album's tags and checks the catalog shows
// them as soon as the job is done, keeping edits to fields not written.
func TestSaveRereadsFolder(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	pool := dbtest.Fresh(t, 4)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	root := t.TempDir()
	for _, n := range []string{"1", "2"} {
		if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "sine=d=1", "-metadata", "title=Song "+n,
			"-metadata", "album=The Wall", "-metadata", "artist=Band", "-metadata", "genre=Rock", "-metadata", "date=1980",
			filepath.Join(root, n+".mp3")).CombinedOutput(); err != nil {
			t.Fatalf("%s", out)
		}
	}
	id := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', ARRAY[$2])`, id, root); err != nil {
		t.Fatal(err)
	}
	q := dbq.New(pool)
	lib, err := q.GetLibrary(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	sc := scanner.New(scanstore.NewLocal(pool, ""), scanner.Options{})
	if err := sc.Scan(ctx, scanstore.LibraryOf(lib), &scanner.Progress{}); err != nil {
		t.Fatal(err)
	}
	one := func(sql string) (out string) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	album := uuid.MustParse(one(`SELECT id::text FROM items WHERE kind = 'album'`))

	s := catalog.NewStore(pool)
	ed, err := s.Editor(ctx, album)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ed.FromFiles, []string{"genres", "name", "sortName", "year"}) {
		t.Fatalf("fromFiles = %v", ed.FromFiles)
	}
	name := "Masked"
	if _, err := s.SetEdit(ctx, album, media.ItemEdit{Name: &name}); err == nil {
		t.Fatal("a name that lives in the files was accepted")
	}
	// A title edit made before the folder was writable must outlast an
	// unrelated tag save.
	if _, err := pool.Exec(ctx, `INSERT INTO item_edits (item_id, library_id, name, scanned_name, scanned_sort)
		SELECT id, library_id, 'Kept', name, sort_name FROM items WHERE id = $1`, album); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE items SET name = 'Kept' WHERE id = $1`, album); err != nil {
		t.Fatal(err)
	}

	go tagwrite.NewWorker(pool, ffmpeg, sc).Run(ctx)
	genres, sortAs, year := []string{"Jazz"}, "Wall, The", int32(1979)
	if _, err := s.WriteMusicTags(ctx, album, media.MusicEdit{Genres: &genres, AlbumSort: &sortAs, Year: &year}); err != nil {
		t.Fatal(err)
	}
	for {
		st, err := s.MusicTags(ctx, album)
		if err != nil {
			t.Fatal(err)
		}
		if st.Job.State == "done" {
			if *st.Current.Album != "The Wall" {
				t.Errorf("album tag shown = %q", *st.Current.Album)
			}
			break
		}
		if st.Job.State == "failed" {
			t.Fatal(st.Job.Error)
		}
		time.Sleep(200 * time.Millisecond)
	}
	got := one(`SELECT i.name || '|' || i.sort_name || '|' || i.year || '|' || array_to_string(m.genres, ',')
		FROM items i JOIN music_info m ON m.item_id = i.id WHERE i.kind = 'album'`)
	if got != "Kept|wall, the|1979|Jazz" {
		t.Errorf("album = %q", got)
	}
	if g := one(`SELECT string_agg(DISTINCT g, ',') FROM music_info, unnest(genres) g`); g != "Jazz" {
		t.Errorf("genres anywhere = %q", g)
	}
	if n := one(`SELECT count(*)::text FROM items WHERE kind = 'album'`); n != "1" {
		t.Errorf("albums = %s", n)
	}
}
