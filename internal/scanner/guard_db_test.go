package scanner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// TestScanKeepsTitlesOfAnEmptyFolder stands in for a share that did not mount:
// its titles, and so their watch history, must survive the scan.
func TestScanKeepsTitlesOfAnEmptyFolder(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	disk, share := t.TempDir(), t.TempDir()
	write := func(p string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	heat := filepath.Join(disk, "Heat (1995)", "Heat (1995).mkv")
	ronin := filepath.Join(share, "Ronin (1998)", "Ronin (1998).mkv")
	alien := filepath.Join(disk, "Alien (1979)", "Alien (1979).mkv")
	write(heat)
	write(ronin)
	write(alien)

	q := dbq.New(pool)
	id := uuid.New()
	if _, err := q.CreateLibrary(ctx, dbq.CreateLibraryParams{ID: id, Name: "Movies", Kind: media.Movies, Paths: []string{disk, share}}); err != nil {
		t.Fatal(err)
	}
	lib, err := q.GetLibrary(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	sc := New(scanstore.NewLocal(pool, ""), Options{FFprobe: "/nonexistent-ffprobe", Workers: 2})
	names := func() string {
		t.Helper()
		var s string
		if err := pool.QueryRow(ctx, `SELECT coalesce(string_agg(name, ',' ORDER BY name), '') FROM items WHERE kind = 'movie'`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if err := sc.Scan(ctx, scanstore.LibraryOf(lib), &Progress{}); err != nil {
		t.Fatal(err)
	}

	if err := os.RemoveAll(filepath.Dir(ronin)); err != nil { // the share "unmounts"
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Dir(alien)); err != nil { // a real deletion
		t.Fatal(err)
	}
	err = sc.Scan(ctx, scanstore.LibraryOf(lib), &Progress{})
	if err == nil || !strings.Contains(err.Error(), "its 1 titles were kept") {
		t.Errorf("want a warning about the empty folder, got %v", err)
	}
	if got := names(); got != "Heat,Ronin" {
		t.Errorf("titles = %q, want the empty folder's kept and the deleted one gone", got)
	}

	write(ronin) // the share comes back
	if err := sc.Scan(ctx, scanstore.LibraryOf(lib), &Progress{}); err != nil {
		t.Fatal(err)
	}
	if got := names(); got != "Heat,Ronin" {
		t.Errorf("titles = %q", got)
	}
}

// TestScanFollowsAReplacedFile upgrades a movie and an episode the way Radarr
// and Sonarr do: each stays the same title, so its watch history stays too.
func TestScanFollowsAReplacedFile(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	q := dbq.New(pool)
	sc := New(scanstore.NewLocal(pool, ""), Options{FFprobe: "/nonexistent-ffprobe", Workers: 2})
	for _, c := range []struct {
		kind     media.LibraryKind
		old, new string
	}{
		{media.Movies, "Heat (1995)/Heat (1995) HDTV-720p.mkv", "Heat (1995)/Heat (1995) Bluray-1080p.mkv"},
		{media.Shows, "Bluey/Season 1/Bluey - S01E02 - Hospital HDTV.mkv", "Bluey/Season 1/Bluey - S01E02 - Hospital WEBDL.mkv"},
		{media.Shows, "Wheel/Season 44/Wheel - 2026-12-21 - TBA HDTV.mkv", "Wheel/Season 44/Wheel - 2026-12-21 - Storybook WEBDL.mkv"},
	} {
		root := t.TempDir()
		oldPath, newPath := filepath.Join(root, c.old), filepath.Join(root, c.new)
		if err := os.MkdirAll(filepath.Dir(oldPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(oldPath, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		id := uuid.New()
		if _, err := q.CreateLibrary(ctx, dbq.CreateLibraryParams{ID: id, Name: string(c.kind), Kind: c.kind, Paths: []string{root}}); err != nil {
			t.Fatal(err)
		}
		lib, err := q.GetLibrary(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		title := func() (item uuid.UUID, path string) {
			t.Helper()
			if err := pool.QueryRow(ctx, `SELECT id, path FROM items WHERE library_id = $1 AND kind IN ('movie', 'episode')`, id).Scan(&item, &path); err != nil {
				t.Fatal(err)
			}
			return item, path
		}
		if err := sc.Scan(ctx, scanstore.LibraryOf(lib), &Progress{}); err != nil {
			t.Fatal(err)
		}
		before, _ := title()
		if err := os.Rename(oldPath, newPath); err != nil {
			t.Fatal(err)
		}
		if err := sc.Scan(ctx, scanstore.LibraryOf(lib), &Progress{}); err != nil {
			t.Fatal(err)
		}
		if after, path := title(); after != before || path != newPath {
			t.Errorf("%s: id %v -> %v at %s", c.kind, before, after, path)
		}
	}
}
