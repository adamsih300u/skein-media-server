package scanner

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func TestRenumbered(t *testing.T) {
	n := func(v int32) *int32 { return &v }
	cases := []struct {
		name string
		old  existing
		e    entry
		want bool
	}{
		{"same", existing{season: n(2), index: n(5)}, entry{kind: media.Episode, season: n(2), episode: n(5)}, false},
		{"year season now parsed", existing{season: n(1)}, entry{kind: media.Episode, season: n(1940), episode: n(1)}, true},
		{"episode number now parsed", existing{season: n(3)}, entry{kind: media.Episode, season: n(3), episode: n(7)}, true},
		{"both unnumbered", existing{season: n(1)}, entry{kind: media.Episode, season: n(1)}, false},
		{"older server sends no season", existing{}, entry{kind: media.Episode, season: n(2004), episode: n(6)}, false},
		{"movie", existing{season: n(1)}, entry{kind: media.Movie}, false},
	}
	for _, c := range cases {
		if got := renumbered(c.old, c.e); got != c.want {
			t.Errorf("%s: renumbered = %v, want %v", c.name, got, c.want)
		}
	}
}
