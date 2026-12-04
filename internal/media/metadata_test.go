package media

import (
	"slices"
	"testing"
)

func TestMetadataResolvePerField(t *testing.T) {
	nfo := Metadata{Overview: "from nfo", Genres: []string{"Drama"}}
	fetched := Metadata{Overview: "from tmdb", Tagline: "from tmdb", Cast: []Person{{Name: "A"}}}
	cases := []struct {
		src  MetadataSource
		want Metadata
	}{
		{MetaNFOFirst, Metadata{Overview: "from nfo", Tagline: "from tmdb", Genres: []string{"Drama"}, Cast: []Person{{Name: "A"}}}},
		{MetaFetchFirst, Metadata{Overview: "from tmdb", Tagline: "from tmdb", Genres: []string{"Drama"}, Cast: []Person{{Name: "A"}}}},
		{MetaNFOOnly, nfo},
		{MetaFetchOnly, fetched},
	}
	for _, c := range cases {
		got := c.src.Resolve(nfo, fetched)
		if got.Overview != c.want.Overview || got.Tagline != c.want.Tagline ||
			!slices.Equal(got.Genres, c.want.Genres) || !slices.Equal(got.Cast, c.want.Cast) {
			t.Errorf("%s: got %+v, want %+v", c.src, got, c.want)
		}
	}
}

func TestMetadataSourceUse(t *testing.T) {
	if MetaNFOOnly.UsesFetch() || !MetaNFOOnly.UsesNFO() {
		t.Error("nfo_only must never fetch")
	}
	if MetaFetchOnly.UsesNFO() || !MetaFetchOnly.UsesFetch() {
		t.Error("fetch_only must ignore the nfo")
	}
	if MetadataSource("bogus").Valid() {
		t.Error("unknown source accepted")
	}
}

func TestResolveIgnoresNFOWhenReadingIsOff(t *testing.T) {
	o := DefaultLibraryOptions()
	o.ReadNFO = false
	got := o.ResolveMetadata(Metadata{Overview: "nfo"}, Metadata{Overview: "tmdb"})
	if got.Overview != "tmdb" {
		t.Errorf("overview = %q, want the fetched text when read_nfo is off", got.Overview)
	}
}
