package scanner

import (
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

const movieNFO = `<?xml version="1.0" encoding="utf-8"?>
<movie>
  <title>Heat</title>
  <outline>Short outline.</outline>
  <plot>A group of professional thieves.</plot>
  <tagline>A Los Angeles crime saga</tagline>
  <genre>Crime</genre><genre>Drama</genre>
  <studio>Warner Bros.</studio><studio>Regency</studio>
  <rating>8.2</rating>
  <mpaa>Rated R</mpaa>
  <premiered>1995-12-15</premiered>
  <set><name>Heat Collection</name><genre>Ignored</genre></set>
  <actor><name>Al Pacino</name><role>Vincent Hanna</role></actor>
  <actor><name>Robert De Niro</name><role>Neil McCauley</role></actor>
</movie>`

func TestParseNFOMetadata(t *testing.T) {
	got := parseNFO(strings.NewReader(movieNFO)).Meta
	want := media.Metadata{
		Overview: "A group of professional thieves.", Tagline: "A Los Angeles crime saga",
		Genres: []string{"Crime", "Drama"}, Studio: "Warner Bros.", Rating: 8.2,
		ContentRating: "R", Premiered: "1995-12-15",
		Cast: []media.Person{{Name: "Al Pacino", Role: "Vincent Hanna"}, {Name: "Robert De Niro", Role: "Neil McCauley"}},
	}
	if got.Overview != want.Overview || got.Tagline != want.Tagline || got.Studio != want.Studio ||
		got.Rating != want.Rating || got.ContentRating != want.ContentRating || got.Premiered != want.Premiered ||
		!slices.Equal(got.Genres, want.Genres) || !slices.Equal(got.Cast, want.Cast) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestParseNFOOutlineFallbackAndBadValues(t *testing.T) {
	doc := parseNFO(strings.NewReader(`<episodedetails><outline>Only outline.</outline>` +
		`<rating>99</rating><aired>soon</aired></episodedetails>`))
	if doc.Meta.Overview != "Only outline." {
		t.Errorf("overview = %q, want the outline when there is no plot", doc.Meta.Overview)
	}
	if doc.Meta.Rating != 0 || doc.Meta.Premiered != "" {
		t.Errorf("out-of-range rating or non-date kept: %+v", doc.Meta)
	}
}

func TestParseNFOTags(t *testing.T) {
	doc := parseNFO(strings.NewReader(`<movie><tag> Kids </tag><tag>kids</tag><tag>Holiday</tag>` +
		`<set><tag>ignored</tag></set></movie>`))
	if want := []string{"kids", "holiday"}; !slices.Equal(doc.Meta.Tags, want) {
		t.Errorf("tags = %v, want %v (lowercase, de-duplicated, root children only)", doc.Meta.Tags, want)
	}
}

func TestParseNFOTruncatedKeepsWhatWasRead(t *testing.T) {
	doc := parseNFO(strings.NewReader(`<movie><plot>Kept.</plot><genre>Dra`))
	if doc.Meta.Overview != "Kept." {
		t.Errorf("overview = %q", doc.Meta.Overview)
	}
}
