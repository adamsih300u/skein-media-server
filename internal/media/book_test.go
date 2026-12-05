package media

import (
	"slices"
	"testing"
)

func TestParseSeriesRef(t *testing.T) {
	cases := []struct {
		in, name, seq string
		sort          float64
		hasSort       bool
	}{
		{"Miss Marple #2", "Miss Marple", "2", 2, true},
		{"Discworld #1.5", "Discworld", "1.5", 1.5, true},
		{"Boxed Set #1-3", "Boxed Set", "1-3", 1, true},
		{"Standalone Saga", "Standalone Saga", "", 0, false},
		{"Prequel #0", "Prequel", "0", 0, true},
	}
	for _, c := range cases {
		r := ParseSeriesRef(c.in)
		if r.Name != c.name || r.Sequence != c.seq {
			t.Errorf("%q: got %+v", c.in, r)
		}
		got := r.SortSeq()
		if (got != nil) != c.hasSort || (got != nil && *got != c.sort) {
			t.Errorf("%q: sort %v", c.in, got)
		}
	}
}

func TestParseBookFolder(t *testing.T) {
	cases := []struct {
		name, series string
		want         BookFolder
	}{
		{"The Count of Monte Cristo (1846)", "", BookFolder{Title: "The Count of Monte Cristo", Year: ptr(1846)}},
		{"Vol 2 - The Body in the Library", "", BookFolder{Title: "The Body in the Library", Sequence: "2"}},
		{"02 - The Body in the Library", "Miss Marple", BookFolder{Title: "The Body in the Library", Sequence: "02"}},
		{"05 - Dead Heat (2008)", "", BookFolder{Title: "Dead Heat", Sequence: "05", Year: ptr(2008)}},
		{"Nancy Drew Mystery Stories 1 - The Secret of the Old Clock", "Nancy Drew Mystery Stories",
			BookFolder{Title: "The Secret of the Old Clock", Sequence: "1"}},
		{"Book 3.5 - Interlude {Jane Reader} [B00ASIN]", "", BookFolder{Title: "Interlude", Sequence: "3.5", Narrator: "Jane Reader"}},
		{"Killing Reagan", "", BookFolder{Title: "Killing Reagan"}},
		{"1984", "", BookFolder{Title: "1984"}},
	}
	for _, c := range cases {
		got := ParseBookFolder(c.name, c.series)
		if got.Title != c.want.Title || got.Sequence != c.want.Sequence || got.Narrator != c.want.Narrator ||
			(got.Year == nil) != (c.want.Year == nil) || (got.Year != nil && *got.Year != *c.want.Year) {
			t.Errorf("%q: got %+v want %+v", c.name, got, c.want)
		}
	}
}

func TestParseBookMeta(t *testing.T) {
	m, err := ParseBookMeta([]byte(`{"title":"Dead Heat","authors":["Joel C. Rosenberg"],"narrators":["X"],
		"series":["The Last Jihad #5","Marcus Ryker #1.5"],"publishedYear":"2008","chapters":[{"id":0,"start":0,"end":12.5,"title":"One"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if m.Title != "Dead Heat" || len(m.Series) != 2 || m.Series[1].Sequence != "1.5" || *m.Year != 2008 || len(m.Chapters) != 1 {
		t.Fatalf("%+v", m)
	}
	if _, err := ParseBookMeta([]byte("not json")); err == nil {
		t.Fatal("want error")
	}
}

func TestParseBookTagsSeries(t *testing.T) {
	b := ParseBookTags(map[string]string{"Series": "Foo", "Series-Part": "3", "Narrator": "N", "album_artist": "A"})
	if b.Series.Name != "Foo" || b.Series.Sequence != "3" || b.Narrator != "N" || b.Author != "A" {
		t.Fatalf("%+v", b)
	}
	b = ParseBookTags(map[string]string{"series": "Foo #4"})
	if b.Series.Name != "Foo" || b.Series.Sequence != "4" {
		t.Fatalf("%+v", b)
	}
}

func TestCompareNatural(t *testing.T) {
	in := []string{"Part 10.mp3", "part 2.mp3", "Part 1.mp3", "CD2/01.mp3", "CD1/12.mp3", "CD1/2.mp3"}
	slices.SortFunc(in, CompareNatural)
	want := []string{"CD1/2.mp3", "CD1/12.mp3", "CD2/01.mp3", "Part 1.mp3", "part 2.mp3", "Part 10.mp3"}
	if !slices.Equal(in, want) {
		t.Fatalf("got %v", in)
	}
	if CompareNatural("a01", "a1") != 0 {
		t.Error("leading zeros are equal")
	}
}

func ptr(v int32) *int32 { return &v }
