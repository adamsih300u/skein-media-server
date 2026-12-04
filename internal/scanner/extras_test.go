package scanner

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func TestClassifyExtra(t *testing.T) {
	const root = "/m"
	cases := []struct {
		path  string
		kind  media.ExtraKind
		owner string
		stem  string
		ok    bool
	}{
		{"/m/Heat (1995)/Heat (1995)-trailer.mkv", media.ExtraTrailer, "/m/Heat (1995)", "Heat (1995)", true},
		{"/m/Heat (1995)/Heat-Behindthescenes.mkv", media.ExtraBehindTheScenes, "/m/Heat (1995)", "Heat", true},
		{"/m/Heat (1995)/Heat-deleted.mkv", media.ExtraDeletedScene, "/m/Heat (1995)", "Heat", true},
		{"/m/Heat (1995)/Heat (1995)-bloopers.mkv", media.ExtraOther, "/m/Heat (1995)", "Heat (1995)", true},
		{"/m/Heat (1995)/trailers/Heat (1995)-trailer.mp4", media.ExtraTrailer, "/m/Heat (1995)", "Heat (1995)", true},
		{"/m/Heat (1995)/Trailers/Teaser.mkv", media.ExtraTrailer, "/m/Heat (1995)", "", true},
		{"/m/Heat (1995)/Behind The Scenes/Making of.mkv", media.ExtraBehindTheScenes, "/m/Heat (1995)", "", true},
		{"/m/Heat (1995)/Extras/Disc 2/Cast.mkv", media.ExtraOther, "/m/Heat (1995)", "", true},
		{"/m/Heat (1995)/Heat (1995).mkv", "", "", "", false},
		{"/m/The.Big.Short.2015.mkv", "", "", "", false},
		{"/m/Trailer Park Boys (2001)/Trailer Park Boys (2001).mkv", "", "", "", false},
		{"/m/Shorts/Some Film (2010)/Some Film (2010).mkv", "", "", "", false}, // a folder at the root is a category
	}
	for _, c := range cases {
		got, ok := classifyExtra(root, c.path)
		if ok != c.ok || got.kind != c.kind || got.owner != c.owner || got.stem != c.stem {
			t.Errorf("classifyExtra(%q) = %+v, %v", c.path, got, ok)
		}
	}
}

func TestIsSample(t *testing.T) {
	if !isSample("movie-sample") || isSample("Heat (1995)") {
		t.Error("isSample misjudged a name")
	}
}

func TestMovieIndexOwner(t *testing.T) {
	mk := func(p string) entry { return entry{file: file{path: p}} }
	idx := newMovieIndex([]entry{
		mk("/m/Heat (1995)/Heat (1995) CD2.mkv"), mk("/m/Heat (1995)/Heat (1995) CD1.mkv"),
		mk("/m/Loose A (2001).mkv"), mk("/m/Loose B (2002).mkv"),
	})
	cases := []struct {
		ref  extraRef
		want string
		ok   bool
	}{
		{extraRef{owner: "/m/Heat (1995)"}, "/m/Heat (1995)/Heat (1995) CD1.mkv", true},
		{extraRef{owner: "/m/Heat (1995)", stem: "Heat (1995) CD2"}, "/m/Heat (1995)/Heat (1995) CD2.mkv", true},
		{extraRef{owner: "/m", stem: "loose b (2002)"}, "/m/Loose B (2002).mkv", true},
		{extraRef{owner: "/m/Nobody"}, "", false},
	}
	for _, c := range cases {
		if got, ok := idx.owner(c.ref); got != c.want || ok != c.ok {
			t.Errorf("owner(%+v) = %q, %v; want %q, %v", c.ref, got, ok, c.want, c.ok)
		}
	}
}
