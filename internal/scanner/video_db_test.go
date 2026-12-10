package scanner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// TestVideosLibrary walks a folder of videos through a scan, folder tags, and
// an edit that is written to an .nfo and then undone.
func TestVideosLibrary(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	// An admin sees everything.
	ctx := db.WithScope(context.Background(), db.Scope{UserID: uuid.New(), AllLibraries: true})
	root := t.TempDir()
	write := func(rel, body string) string {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("Shorts/Elf [HD] 2004-12-25.mp4", "x")
	write("Shorts/trailer.mp4", "x") // not an extra here: it is a video
	write("Specials/rudolph.mp4", "x")
	write("Specials/rudolph.nfo", "<movie><title>Rudolph</title><year>1964</year><tag>Claymation</tag><fileinfo/></movie>")

	q := dbq.New(pool)
	id := uuid.New()
	if _, err := q.CreateLibrary(ctx, dbq.CreateLibraryParams{ID: id, Name: "Christmas", Kind: media.Videos, Paths: []string{root}}); err != nil {
		t.Fatal(err)
	}
	lib, err := q.GetLibrary(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	sc := New(scanstore.NewLocal(pool, ""), Options{FFprobe: "/nonexistent-ffprobe", Workers: 2})
	scan := func() {
		t.Helper()
		if err := sc.Scan(ctx, scanstore.LibraryOf(lib), &Progress{}); err != nil {
			t.Fatal(err)
		}
	}
	list := func() []string {
		t.Helper()
		var out []string
		if err := pool.QueryRow(ctx, `SELECT array_agg(name || '|' || coalesce(year::text, '') || '|' || array_to_string(tags, ',') ORDER BY name COLLATE "C") FROM items`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	scan()
	want := []string{"Elf [HD] 2004-12-25|2004|", "Rudolph|1964|claymation", "trailer||"}
	if got := list(); !slices.Equal(got, want) {
		t.Fatalf("after scan: %q", got)
	}

	s := catalog.NewStore(pool)
	folders, err := s.Folders(ctx, id, "")
	if err != nil || len(folders) != 2 || folders[0].Name != "Shorts" || folders[0].Count != 2 {
		t.Fatalf("folders: %+v %v", folders, err)
	}
	dirs, err := s.FolderDirs(ctx, id, "Shorts")
	if err != nil {
		t.Fatal(err)
	}
	if page, err := s.Items(ctx, catalog.Query{LibraryID: &id, Dirs: dirs}); err != nil || page.Total != 2 {
		t.Fatalf("items in Shorts: %d %v", page.Total, err)
	}
	if _, err := s.FolderDirs(ctx, id, "../etc"); err == nil {
		t.Fatal("a folder outside the library must be refused")
	}
	if _, err := s.SetFolderTags(ctx, id, "Shorts", []string{"Kids"}); err != nil {
		t.Fatal(err)
	}
	write("Shorts/new.mp4", "x")
	scan()
	if got := list(); !slices.Contains(got, "new||kids") || !slices.Contains(got, "trailer||kids") {
		t.Fatalf("folder tags: %q", got)
	}

	// Someone who blocks the tag sees neither the videos nor their folder.
	blocked := db.WithScope(context.Background(), db.Scope{UserID: uuid.New(), AllLibraries: true, BlockTags: []string{"kids"}})
	if got, err := s.Folders(blocked, id, ""); err != nil || len(got) != 1 || got[0].Name != "Specials" {
		t.Fatalf("blocked folders: %+v %v", got, err)
	}

	var rudolph uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT id FROM items WHERE name = 'Rudolph'`).Scan(&rudolph); err != nil {
		t.Fatal(err)
	}
	nfoText := func() string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, "Specials/rudolph.nfo"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	name := "Rudolph the Red-Nosed Reindeer"
	ed, err := s.SetEdit(ctx, rudolph, media.ItemEdit{Name: &name})
	if err != nil || ed.NFOWarning != "" {
		t.Fatalf("edit: %q %v", ed.NFOWarning, err)
	}
	if got := nfoText(); !strings.Contains(got, "<title>"+name+"</title>") || !strings.Contains(got, "<fileinfo/>") {
		t.Fatalf("nfo after edit: %s", got)
	}
	// Removing a tag the file holds removes it from the file and the rules.
	if _, warning, err := s.SetAdminTags(ctx, rudolph, []string{"xmas"}); err != nil || warning != "" {
		t.Fatalf("tags: %q %v", warning, err)
	}
	scan()
	if got := list(); !slices.Contains(got, name+"|1964|xmas") {
		t.Fatalf("after tags: %q", got)
	}
	ed, err = s.SetEdit(ctx, rudolph, media.ItemEdit{})
	if err != nil || *ed.Current.Name != "Rudolph" || !strings.Contains(nfoText(), "<title>Rudolph</title>") {
		t.Fatalf("undo: %q %s %v", *ed.Current.Name, nfoText(), err)
	}
}
