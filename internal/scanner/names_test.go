package scanner

import "testing"

func TestTitleYear(t *testing.T) {
	cases := []struct {
		in    string
		title string
		year  int32
	}{
		{"Blade Runner 2049 (2017)", "Blade Runner 2049", 2017},
		{"The.Matrix.1999.1080p.BluRay.x264", "The Matrix", 1999},
		{"1917 (2019)", "1917", 2019},
		{"1917", "1917", 0},
		{"Arrival [2016] [2160p]", "Arrival", 2016},
		{"Some_Home_Movie", "Some Home Movie", 0},
		{"Heat (1995) - Director's Cut", "Heat", 1995},
	}
	for _, c := range cases {
		title, year := titleYear(c.in)
		var y int32
		if year != nil {
			y = *year
		}
		if title != c.title || y != c.year {
			t.Errorf("%q: got (%q, %d) want (%q, %d)", c.in, title, y, c.title, c.year)
		}
	}
}

func TestEpisodeNumbers(t *testing.T) {
	cases := []struct {
		in     string
		s, e   int32
		ok     bool
		suffix string
	}{
		{"The Wire - S01E02 - The Detail", 1, 2, true, " - The Detail"},
		{"show.s10e100.720p", 10, 100, true, ".720p"},
		{"Show 3x07 Title", 3, 7, true, "Title"},
		{"Show S01E01-E02 Double", 1, 1, true, " Double"},
		{"MythBusters - S2004E06 - Penny Drop", 2004, 6, true, " - Penny Drop"},
		{"Behind the scenes", 0, 0, false, ""},
	}
	for _, c := range cases {
		s, e, rest, ok := episodeNumbers(c.in)
		if s != c.s || e != c.e || ok != c.ok || rest != c.suffix {
			t.Errorf("%q: got (%d,%d,%q,%v)", c.in, s, e, rest, ok)
		}
	}
}

func TestSeasonFromDir(t *testing.T) {
	for in, want := range map[string]int32{"Season 1": 1, "season_02": 2, "S03": 3, "Specials": 0, "Season 1940": 1940} {
		got, ok := seasonFromDir(in)
		if !ok || got != want {
			t.Errorf("%q: got %d,%v", in, got, ok)
		}
	}
	if _, ok := seasonFromDir("Extras"); ok {
		t.Error("Extras parsed as a season")
	}
}

func TestSortName(t *testing.T) {
	if got := sortName("The Wire"); got != "wire" {
		t.Errorf("got %q", got)
	}
	if got := sortName("Theodore"); got != "theodore" {
		t.Errorf("got %q", got)
	}
}
