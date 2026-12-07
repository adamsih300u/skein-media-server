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
	sc := New(pool, Options{FFprobe: "/nonexistent-ffprobe", Workers: 2})
	names := func() string {
		t.Helper()
		var s string
		if err := pool.QueryRow(ctx, `SELECT coalesce(string_agg(name, ',' ORDER BY name), '') FROM items WHERE kind = 'movie'`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if err := sc.Scan(ctx, lib, &Progress{}); err != nil {
		t.Fatal(err)
	}

	if err := os.RemoveAll(filepath.Dir(ronin)); err != nil { // the share "unmounts"
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Dir(alien)); err != nil { // a real deletion
		t.Fatal(err)
	}
	err = sc.Scan(ctx, lib, &Progress{})
	if err == nil || !strings.Contains(err.Error(), "its 1 titles were kept") {
		t.Errorf("want a warning about the empty folder, got %v", err)
	}
	if got := names(); got != "Heat,Ronin" {
		t.Errorf("titles = %q, want the empty folder's kept and the deleted one gone", got)
	}

	write(ronin) // the share comes back
	if err := sc.Scan(ctx, lib, &Progress{}); err != nil {
		t.Fatal(err)
	}
	if got := names(); got != "Heat,Ronin" {
		t.Errorf("titles = %q", got)
	}
}
