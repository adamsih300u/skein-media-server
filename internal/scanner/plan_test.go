package scanner

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func TestPlanEpisode(t *testing.T) {
	p := newPlanner(media.Shows)
	a := p.entry(file{root: "/tv", path: "/tv/The Wire (2002)/Season 01/The Wire - S01E02 - The Detail.mkv"})
	b := p.entry(file{root: "/tv", path: "/tv/The Wire (2002)/Season 01/The.Wire.S01E03.720p.mkv"})
	c := p.entry(file{root: "/tv", path: "/tv/The Wire (2002)/Specials/Making Of.mkv"})

	if a.series != b.series || a.seasonOf != b.seasonOf {
		t.Fatal("episodes of one season should share folders")
	}
	if a.series.name != "The Wire" || *a.series.year != 2002 {
		t.Fatalf("series = %+v", a.series)
	}
	if a.name != "The Detail" || *a.episode != 2 || *a.season != 1 {
		t.Fatalf("a = %q s%d e%d", a.name, *a.season, *a.episode)
	}
	if b.name != "Episode 3" {
		t.Fatalf("b name = %q", b.name)
	}
	if *c.season != 0 || c.seasonOf.name != "Specials" || c.episode != nil || c.name != "Making Of" {
		t.Fatalf("c = %+v", c)
	}
}

func TestPlanMovie(t *testing.T) {
	p := newPlanner(media.Movies)
	a := p.entry(file{root: "/m", path: "/m/Heat (1995)/heat.mkv"})
	b := p.entry(file{root: "/m", path: "/m/The.Matrix.1999.1080p.mkv"})
	if a.name != "Heat" || *a.year != 1995 {
		t.Fatalf("a = %q", a.name)
	}
	if b.name != "The Matrix" || *b.year != 1999 {
		t.Fatalf("b = %q", b.name)
	}
}
