package scanner

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func bookFiles(root string, rels ...string) []file {
	out := make([]file, len(rels))
	for i, r := range rels {
		out[i] = file{root: root, path: root + "/" + r}
	}
	return out
}

func results(n int, durMs int64) []probeResult {
	out := make([]probeResult, n)
	for i := range out {
		d := durMs
		out[i] = probeResult{durationMs: &d, tags: map[string]string{}}
	}
	return out
}

func TestGroupBooksFoldsDiscFoldersAndSortsNaturally(t *testing.T) {
	files := bookFiles("/lib",
		"A/Book One/CD2/01.mp3", "A/Book One/CD1/10.mp3", "A/Book One/CD1/2.mp3",
		"A/Book Two/b.m4b", "loose.m4b")
	units := groupBooks(files)
	if len(units) != 3 {
		t.Fatalf("units = %d", len(units))
	}
	var one bookUnit
	for _, u := range units {
		if u.dir == "/lib/A/Book One" {
			one = u
		}
	}
	got := []string{}
	for _, f := range one.files {
		got = append(got, f.path)
	}
	want := []string{"/lib/A/Book One/CD1/2.mp3", "/lib/A/Book One/CD1/10.mp3", "/lib/A/Book One/CD2/01.mp3"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order %v", got)
		}
	}
	if units[2].dir != "/lib/loose.m4b" && units[0].dir != "/lib/loose.m4b" && units[1].dir != "/lib/loose.m4b" {
		t.Fatal("a loose file is its own book")
	}
}

func TestPlanBookSeriesFromFolders(t *testing.T) {
	u := bookUnit{root: "/lib", dir: "/lib/Agatha Christie/Miss Marple/02 - The Body in the Library",
		files: bookFiles("/lib", "Agatha Christie/Miss Marple/02 - The Body in the Library/a.mp3")}
	b := planBook(u, results(1, 1000), nil)
	if b.author != "Agatha Christie" || b.title != "The Body in the Library" {
		t.Fatalf("%+v", b)
	}
	if len(b.series) != 1 || b.series[0].Name != "Miss Marple" || b.series[0].Sequence != "02" {
		t.Fatalf("series %+v", b.series)
	}
	if b.index == nil || *b.index != 2 {
		t.Fatalf("index %v", b.index)
	}
}

func TestPlanBookMetadataOutranksFolder(t *testing.T) {
	u := bookUnit{root: "/lib", dir: "/lib/Joel/The Last Jihad/05 - Dead Heat (2008)",
		files: bookFiles("/lib", "Joel/The Last Jihad/05 - Dead Heat (2008)/1.mp3")}
	meta := &media.BookMeta{Title: "Dead Heat", Series: []media.SeriesRef{{Name: "The Last Jihad", Sequence: "5"}, {Name: "Marcus Ryker", Sequence: "0.5"}},
		Narrators: []string{"Ann", "Bob"}}
	b := planBook(u, results(1, 1000), meta)
	if len(b.series) != 2 || b.series[1].Name != "Marcus Ryker" || b.narrator != "Ann, Bob" {
		t.Fatalf("%+v", b)
	}
	if b.year == nil || *b.year != 2008 {
		t.Fatalf("year %v", b.year)
	}
}

func TestPlanBookStripsSeriesPrefixFromTagSeries(t *testing.T) {
	dir := "/lib/Carolyn Keene/Nancy Drew Mystery Stories - 30 - The Clue of the Velvet Mask"
	u := bookUnit{root: "/lib", dir: dir, files: bookFiles("/lib", "Carolyn Keene/Nancy Drew Mystery Stories - 30 - The Clue of the Velvet Mask/a.mp3")}
	r := results(1, 1000)
	r[0].tags = map[string]string{"series": "Nancy Drew Mystery Stories"}
	b := planBook(u, r, nil)
	if b.title != "The Clue of the Velvet Mask" || len(b.series) != 1 || b.series[0].Sequence != "30" {
		t.Fatalf("%q %+v", b.title, b.series)
	}
}

func TestPlanBookMetadataTitleLosesSeriesPrefix(t *testing.T) {
	u := bookUnit{root: "/lib", dir: "/lib/C/Nancy Drew/Nancy Drew 2 - The Hidden Staircase (1959)",
		files: bookFiles("/lib", "C/Nancy Drew/Nancy Drew 2 - The Hidden Staircase (1959)/a.mp3")}
	meta := &media.BookMeta{Title: "Nancy Drew 2 - The Hidden Staircase (1959)"}
	if b := planBook(u, results(1, 1000), meta); b.title != "The Hidden Staircase" {
		t.Fatalf("%q", b.title)
	}
}

func TestPlanChaptersMultiFile(t *testing.T) {
	files := bookFiles("/lib", "A/B/Part 1.mp3", "A/B/Part 2.mp3", "A/B/Part 10.mp3")
	u := bookUnit{root: "/lib", dir: "/lib/A/B", files: files}
	b := planBook(u, results(3, 60_000), nil)
	if len(b.chapters) != 3 || b.chapters[2].bookStartMs != 120_000 || b.chapters[2].part != 2 || b.chapters[1].endMs != 60_000 {
		t.Fatalf("%+v", b.chapters)
	}
}

func TestPlanChaptersEmbeddedAndFallbacks(t *testing.T) {
	u := bookUnit{root: "/lib", dir: "/lib/A/B", files: bookFiles("/lib", "A/B/b.m4b")}
	r := results(1, 100_000)
	r[0].chapters = []probeChapter{{title: "One", startMs: 0, end: 40_000}, {startMs: 40_000, end: 100_000}}
	b := planBook(u, r, nil)
	if len(b.chapters) != 2 || b.chapters[1].title != "Chapter 2" || b.chapters[1].bookStartMs != 40_000 {
		t.Fatalf("embedded %+v", b.chapters)
	}
	meta := &media.BookMeta{Chapters: []media.MetaChapter{{Start: 0, End: 10, Title: "M1"}}}
	b = planBook(u, results(1, 100_000), meta)
	if len(b.chapters) != 1 || b.chapters[0].title != "M1" || b.chapters[0].endMs != 10_000 {
		t.Fatalf("meta %+v", b.chapters)
	}
	b = planBook(u, results(1, 100_000), nil)
	if len(b.chapters) != 1 || b.chapters[0].title != "B" || b.chapters[0].endMs != 100_000 {
		t.Fatalf("single %+v", b.chapters)
	}
}

func TestChangedBooksDetectsRemovedPart(t *testing.T) {
	f := bookFiles("/lib", "A/B/1.mp3")
	size := int64(0)
	f[0].size = size
	units := groupBooks(f)
	known := map[string]existing{
		"/lib/A/B/1.mp3": {kind: media.Part, size: &size, mtime: &f[0].mtime},
		"/lib/A/B/2.mp3": {kind: media.Part},
	}
	seen := map[string]bool{"/lib/A/B/1.mp3": true}
	if got := changedBooks(units, known, seen); len(got) != 1 {
		t.Fatalf("a removed part must re-plan its book, got %d", len(got))
	}
	delete(known, "/lib/A/B/2.mp3")
	if got := changedBooks(units, known, seen); len(got) != 0 {
		t.Fatalf("an untouched book is skipped, got %d", len(got))
	}
}
