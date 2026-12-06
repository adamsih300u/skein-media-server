package media

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSidecar(t *testing.T) {
	for _, c := range []struct {
		name string
		want Stream
		ok   bool
	}{
		{"Movie.srt", Stream{Codec: "subrip"}, true},
		{"Movie.en.srt", Stream{Codec: "subrip", Language: "en"}, true},
		{"movie.EN.forced.srt", Stream{Codec: "subrip", Language: "en", Forced: true}, true},
		{"Movie.eng.sdh.vtt", Stream{Codec: "webvtt", Language: "eng", Title: "sdh"}, true},
		{"Movie.English.ass", Stream{Codec: "ass", Title: "English"}, true},
		{"Movie.nfo", Stream{}, false},
		{"Movie 2.srt", Stream{}, false},
		{"Movies.srt", Stream{}, false},
		{"Other.srt", Stream{}, false},
	} {
		got, ok := parseSidecar("/m/Movie.mkv", c.name)
		c.want.Type = Subtitle
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("%s: got %+v, %v; want %+v, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

func TestFindSidecars(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"Movie.mkv", "Movie.en.srt", "Movie.fr.srt", "Movie.nfo", "Other.en.srt"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	video := filepath.Join(dir, "Movie.mkv")
	found := FindSidecars(video)
	if len(found) != 2 || found[0].Stream.Language != "en" || found[0].Stream.Index != ExternalBase || found[1].Stream.Index != ExternalBase+1 {
		t.Fatalf("found %+v", found)
	}
	all := WithSidecars(Streams{{Index: 0, Type: Video}, {Index: 3, Type: Subtitle, Codec: "subrip"}}, video)
	if len(all) != 4 || len(all.Text()) != 3 {
		t.Errorf("with sidecars: %+v", all)
	}
	if got := FindSidecars("/no/such/dir/Movie.mkv"); got != nil {
		t.Errorf("unreadable folder: %+v", got)
	}
}
