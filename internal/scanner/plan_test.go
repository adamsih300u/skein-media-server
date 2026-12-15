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

func TestDateCodedEpisodePlan(t *testing.T) {
	p := newPlanner(media.Shows)
	f := file{root: "/tv", path: "/tv/Wheel of Fortune/Season 34/Wheel of Fortune - 2017-03-06 - Bella Italia 1.mkv"}
	e := p.episode(f)
	if e.episode != nil || e.season == nil || *e.season != 34 {
		t.Fatalf("season folder wins, no episode number: %+v", e)
	}
	if e.airDate == nil || e.airDate.Format("2006-01-02") != "2017-03-06" || e.name != "Bella Italia 1" {
		t.Fatalf("date and title: %v %q", e.airDate, e.name)
	}
	bare := p.episode(file{root: "/tv", path: "/tv/Late Show/Late Show 2019.09.10.mkv"})
	if *bare.season != 2019 || bare.name != "2019-09-10" {
		t.Fatalf("no season folder: the air year, and the date as the name: %d %q", *bare.season, bare.name)
	}
}
