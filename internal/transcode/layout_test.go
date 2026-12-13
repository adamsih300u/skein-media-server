package transcode

import (
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/playback"
)

func TestKeyLayoutCutsOnKeyframes(t *testing.T) {
	l := keyLayout([]float64{0, 2.5, 7, 13, 14, 21, 22, 30.5}, 31)
	if want := []float64{0, 7, 13, 21, 31}; !slices.Equal(l.cuts, want) {
		t.Fatalf("cuts = %v, want %v (a sliver joins the last segment)", l.cuts, want)
	}
	for at, want := range map[float64]int{0: 0, 6.9: 1, 7: 1, 12: 1, 13: 2, 500: 3} {
		if got := l.at(at); got != want {
			t.Errorf("at(%v) = %d, want %d", at, got, want)
		}
	}
}

func TestPlaylistListsTheWholeFilm(t *testing.T) {
	p := gridLayout(20).playlist(playback.Plan{})
	for _, want := range []string{"#EXT-X-PLAYLIST-TYPE:VOD", `#EXT-X-MAP:URI="init.mp4"`, "seg00003.m4s", "#EXTINF:2.000000,", "#EXT-X-ENDLIST"} {
		if !strings.Contains(p, want) {
			t.Errorf("missing %q in\n%s", want, p)
		}
	}
}

func TestPlaylistForMPEGTSHasNoInitSegment(t *testing.T) {
	p := gridLayout(20).playlist(playback.Plan{Segments: playback.MPEGTS})
	for _, want := range []string{"#EXT-X-VERSION:3", "seg00003.ts", "#EXT-X-ENDLIST"} {
		if !strings.Contains(p, want) {
			t.Errorf("missing %q in\n%s", want, p)
		}
	}
	for _, bad := range []string{"EXT-X-MAP", ".m4s"} {
		if strings.Contains(p, bad) {
			t.Errorf("unexpected %q in\n%s", bad, p)
		}
	}
}
