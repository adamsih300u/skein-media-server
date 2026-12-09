package native

import (
	"testing"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

func TestContinueCaption(t *testing.T) {
	season, number, dur := int32(2), int32(4), int64(3_600_000)
	episode := catalog.Item{Kind: media.Episode, ParentIndexNumber: &season, IndexNumber: &number, DurationMs: &dur}
	movie := catalog.Item{Kind: media.Movie, DurationMs: &dur}
	cases := []struct {
		name string
		it   catalog.Item
		pos  int64
		want string
	}{
		{"unfinished episode", episode, 2_220_000, "S2E4 · 23 min left"},
		{"partial minute rounds up", episode, 3_599_000, "S2E4 · 1 min left"},
		{"next episode", episode, 0, "Next: S2E4"},
		{"unfinished movie", movie, 1_200_000, "40 min left"},
		{"unknown length", catalog.Item{Kind: media.Episode, ParentIndexNumber: &season, IndexNumber: &number}, 60_000, "S2E4"},
	}
	for _, c := range cases {
		if got := continueCaption(c.it, catalog.UserData{PositionMs: c.pos}); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
