package artwork

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
)

func TestRankLanguageProviderScore(t *testing.T) {
	order := []media.ImageSource{media.SourceTMDB, media.SourceFanart}
	cands := []providers.Candidate{
		{Kind: media.ImagePrimary, Source: media.SourceFanart, URL: "fanart-en", Lang: "en", Score: 9},
		{Kind: media.ImagePrimary, Source: media.SourceTMDB, URL: "tmdb-de", Lang: "de", Score: 9},
		{Kind: media.ImagePrimary, Source: media.SourceTMDB, URL: "tmdb-en-low", Lang: "en", Score: 1},
		{Kind: media.ImagePrimary, Source: media.SourceTMDB, URL: "tmdb-en-high", Lang: "en", Score: 5},
		{Kind: media.ImagePrimary, Source: media.SourceTMDB, URL: "tmdb-none", Lang: "", Score: 9},
		{Kind: media.ImageLogo, Source: media.SourceTMDB, URL: "logo"},
	}
	got := Rank(cands, media.ImagePrimary, order, "en-US")
	want := []string{"tmdb-en-high", "tmdb-en-low", "fanart-en", "tmdb-none", "tmdb-de"}
	for i, w := range want {
		if got[i].URL != w {
			t.Fatalf("rank %d = %s, want %s (all %v)", i, got[i].URL, w, got)
		}
	}
	// Reversed provider order puts fanart first among English posters.
	if Rank(cands, media.ImagePrimary, []media.ImageSource{media.SourceFanart, media.SourceTMDB}, "en")[0].URL != "fanart-en" {
		t.Fatal("provider order ignored")
	}
	// A provider left out of the order is never used.
	if r := Rank(cands, media.ImagePrimary, []media.ImageSource{media.SourceFanart}, "en"); len(r) != 1 {
		t.Fatalf("disabled provider used: %v", r)
	}
}

func TestBackdropsPreferNoText(t *testing.T) {
	cands := []providers.Candidate{
		{Kind: media.ImageBackdrop, Source: media.SourceTMDB, URL: "en", Lang: "en", Score: 9},
		{Kind: media.ImageBackdrop, Source: media.SourceTMDB, URL: "clean", Lang: ""},
	}
	if Rank(cands, media.ImageBackdrop, []media.ImageSource{media.SourceTMDB}, "en")[0].URL != "clean" {
		t.Fatal("backdrop with text won")
	}
}

func TestNeedsFetch(t *testing.T) {
	on, off := media.DefaultLibraryOptions(), media.DefaultLibraryOptions()
	off.PreferLocalArt = false
	local := &dbq.ItemImage{Source: media.SourceLocal}
	remote := &dbq.ItemImage{Source: media.SourceTMDB}
	locked := &dbq.ItemImage{Source: media.SourceTMDB, Locked: true}
	cases := []struct {
		opts  media.LibraryOptions
		cur   *dbq.ItemImage
		force bool
		want  bool
	}{
		{on, nil, false, true},
		{on, local, true, false},
		{off, local, false, false},
		{off, local, true, true},
		{on, remote, false, false},
		{on, remote, true, true},
		{on, locked, true, false},
	}
	for i, c := range cases {
		if got := needsFetch(c.opts, c.cur, c.force); got != c.want {
			t.Errorf("case %d: got %v", i, got)
		}
	}
}

func TestMediaPaths(t *testing.T) {
	root := "/m"
	cases := []struct {
		p    placement
		kind media.ImageKind
		want string
	}{
		{placement{kind: media.Movie, path: "/m/Heat (1995)/Heat.mkv", roots: []string{root}}, media.ImagePrimary, "/m/Heat (1995)/poster.jpg"},
		{placement{kind: media.Movie, path: "/m/Matrix.mkv", roots: []string{root}}, media.ImageLogo, "/m/Matrix-clearlogo.jpg"},
		{placement{kind: media.Series, path: "/tv/Wire"}, media.ImageBackdrop, "/tv/Wire/fanart.jpg"},
		{placement{kind: media.Season, seriesDir: "/tv/Wire", season: 0}, media.ImagePrimary, "/tv/Wire/season-specials-poster.jpg"},
		{placement{kind: media.Episode, path: "/tv/Wire/S01/e1.mkv"}, media.ImagePrimary, "/tv/Wire/S01/e1-thumb.jpg"},
		{placement{kind: media.Season}, media.ImagePrimary, ""},
	}
	for _, c := range cases {
		if got := mediaPath(c.p, c.kind, ".jpg"); got != c.want {
			t.Errorf("%+v %s: %q, want %q", c.p, c.kind, got, c.want)
		}
	}
}

func TestResizeAndFit(t *testing.T) {
	if w, h := fit(2000, 3000, 300, 0); w != 300 || h != 450 {
		t.Fatalf("fit %dx%d", w, h)
	}
	if w, h := fit(200, 300, 300, 0); w != 200 || h != 300 {
		t.Fatalf("upscaled to %dx%d", w, h)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "poster.jpg")
	if err := os.WriteFile(src, jpegBytes(t, 600, 900), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "out", "small.jpg")
	ok, err := resize(src, dst, 300, 0, 85, false)
	if err != nil || !ok {
		t.Fatalf("resize: %v %v", ok, err)
	}
	if ok, _ := resize(src, dst, 900, 0, 85, false); ok {
		t.Fatal("resized when no downscale was needed")
	}
}
