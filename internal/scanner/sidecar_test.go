package scanner

import (
	"os"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/nfo"
)

func TestNFOProviderIDs(t *testing.T) {
	cases := map[string]media.ProviderIDs{
		"testdata/radarr-movie.nfo":  {TMDB: "949", IMDB: "tt0113277"},
		"testdata/sonarr-tvshow.nfo": {TVDB: "79126", IMDB: "tt0306414"},
	}
	for path, want := range cases {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		got := nfo.Parse(f).IDs
		f.Close()
		if got != want {
			t.Errorf("%s: got %+v, want %+v", path, got, want)
		}
	}
}

func TestMovieSidecars(t *testing.T) {
	files := []file{
		{root: "/m", path: "/m/Heat (1995)/Heat (1995).mkv"},
		{root: "/m", path: "/m/The.Matrix.1999.mkv"},
	}
	m := newMatcher(media.Movies, files)
	heat := "/m/Heat (1995)/Heat (1995).mkv"
	cases := map[string]media.ImageKind{
		"/m/Heat (1995)/poster.jpg":    media.ImagePrimary,
		"/m/Heat (1995)/fanart.jpg":    media.ImageBackdrop,
		"/m/Heat (1995)/clearlogo.png": media.ImageLogo,
		"/m/Heat (1995)/landscape.jpg": media.ImageThumb,
		"/m/Heat (1995)/banner.jpg":    media.ImageBanner,
		"/m/Heat (1995)/disc.png":      media.ImageDisc,
	}
	for path, kind := range cases {
		arts, _ := m.match(path)
		if len(arts) != 1 || arts[0].key != heat || arts[0].kind != kind {
			t.Errorf("%s: %+v", path, arts)
		}
	}
	if arts, _ := m.match("/m/The.Matrix.1999-poster.jpg"); len(arts) != 1 || arts[0].key != "/m/The.Matrix.1999.mkv" {
		t.Errorf("root movie poster: %+v", arts)
	}
	if arts, _ := m.match("/m/poster.jpg"); len(arts) != 0 {
		t.Errorf("loose root art matched %+v", arts)
	}
	if _, nfos := m.match("/m/Heat (1995)/movie.nfo"); len(nfos) != 1 || nfos[0].key != heat {
		t.Errorf("movie.nfo: %+v", nfos)
	}
}

func TestShowSidecars(t *testing.T) {
	ep := "/tv/The Wire (2002)/Season 01/The Wire - S01E01 - The Target.mkv"
	m := newMatcher(media.Shows, []file{{root: "/tv", path: ep}})
	series := "/tv/The Wire (2002)"
	cases := []struct {
		path string
		key  string
		kind media.ImageKind
	}{
		{series + "/poster.jpg", series, media.ImagePrimary},
		{series + "/fanart.jpg", series, media.ImageBackdrop},
		{series + "/clearlogo.png", series, media.ImageLogo},
		{series + "/banner.jpg", series, media.ImageBanner},
		{series + "/season01-poster.jpg", series + "|season:1", media.ImagePrimary},
		{series + "/season-specials-poster.jpg", series + "|season:0", media.ImagePrimary},
		{series + "/season02-banner.jpg", series + "|season:2", media.ImageBanner},
		{series + "/Season 01/poster.jpg", series + "|season:1", media.ImagePrimary},
		{series + "/Season 01/The Wire - S01E01 - The Target-thumb.jpg", ep, media.ImagePrimary},
	}
	for _, c := range cases {
		arts, _ := m.match(c.path)
		if len(arts) != 1 || arts[0].key != c.key || arts[0].kind != c.kind {
			t.Errorf("%s: got %+v, want %s %s", c.path, arts, c.key, c.kind)
		}
	}
	if _, nfos := m.match(series + "/tvshow.nfo"); len(nfos) != 1 || nfos[0].key != series {
		t.Errorf("tvshow.nfo: %+v", nfos)
	}
	if _, nfos := m.match(series + "/Season 01/The Wire - S01E01 - The Target.nfo"); len(nfos) != 1 || nfos[0].key != ep {
		t.Errorf("episode .nfo: %+v", nfos)
	}
}

func TestRankPrefersCanonicalNames(t *testing.T) {
	if rank("/a/poster.jpg") >= rank("/a/folder.jpg") || rank("/a/x-poster.jpg") >= rank("/a/cover.jpg") {
		t.Fatal("rank order wrong")
	}
}
