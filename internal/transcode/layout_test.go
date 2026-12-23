package transcode

import (
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/playback"
)

func TestKeyLayoutCutsOnKeyframes(t *testing.T) {
	l := keyLayout([]float64{0, 2.5, 7, 13, 14, 21, 22, 30.5}, 31)
	if want := []float64{0, 2.5, 7, 13, 21, 31}; !slices.Equal(l.cuts, want) {
		t.Fatalf("cuts = %v, want %v (a sliver joins the last segment)", l.cuts, want)
	}
	for at, want := range map[float64]int{0: 0, 6.9: 2, 7: 2, 12: 2, 13: 3, 500: 4} {
		if got := l.at(at); got != want {
			t.Errorf("at(%v) = %d, want %d", at, got, want)
		}
	}
}

// Keyframes of It's a Wonderful Life around 1:39:14. The 10.4 s shot stands
// alone instead of taking the 1.8 s shot before it.
func TestKeyLayoutKeepsALongShotAlone(t *testing.T) {
	l := keyLayout([]float64{0, 10.4, 12.2, 22.6, 33}, 40)
	if want := []float64{0, 10.4, 12.2, 22.6, 33, 40}; !slices.Equal(l.cuts, want) {
		t.Fatalf("cuts = %v, want %v", l.cuts, want)
	}
}

func TestKeyLayoutJoinsCloseKeyframes(t *testing.T) {
	var keys []float64
	for k := range 20 {
		keys = append(keys, float64(k))
	}
	if l, want := keyLayout(keys, 20), []float64{0, 6, 12, 18, 20}; !slices.Equal(l.cuts, want) {
		t.Fatalf("cuts = %v, want %v", l.cuts, want)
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
