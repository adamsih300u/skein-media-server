package artwork

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func TestSnapWidth(t *testing.T) {
	cases := map[int]int{
		0: 0, -5: 0, 1: 96, 96: 96, 97: 180, 180: 180, 260: 360, 360: 360,
		440: 480, 600: 640, 800: 960, 1280: 1280, 1920: 1920, 3000: 3000,
	}
	for in, want := range cases {
		if got := snapWidth(in); got != want {
			t.Errorf("snapWidth(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestWarmWidthsAreRungs(t *testing.T) {
	for _, kind := range []media.ItemKind{media.Movie, media.Series, media.Album, media.Book} {
		for _, w := range warmWidths(kind) {
			if snapWidth(w) != w {
				t.Errorf("%v warm width %d is not a rung", kind, w)
			}
		}
	}
}
