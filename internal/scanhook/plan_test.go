package scanhook

import (
	"slices"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func TestPlan(t *testing.T) {
	libs := []Library{
		{Name: "Movies", Kind: media.Movies, Paths: []string{"/mnt/movies"}},
		{Name: "TV", Kind: media.Shows, Paths: []string{"/mnt/tv"}},
		{Name: "Kids TV", Kind: media.Shows, Paths: []string{"/mnt/kids"}},
		{Name: "Music", Kind: media.Music, Paths: []string{"/mnt/music"}},
	}
	for _, c := range []struct {
		name  string
		event Event
		want  []string
	}{
		{"folder inside a library", Event{Type: "Download", Path: "/mnt/kids/Bluey", Kind: media.Shows}, []string{"Kids TV"}},
		{"sender's own mount", Event{Type: "Download", Path: "/tv/Bluey", Kind: media.Shows}, []string{"TV", "Kids TV"}},
		{"similar name is not inside", Event{Path: "/mnt/tv-old/x"}, []string{"Movies", "TV", "Kids TV", "Music"}},
		{"radarr rename", Event{Type: "Rename", Path: "/movies/Heat (1995)", Kind: media.Movies}, []string{"Movies"}},
		{"plain request", Event{}, []string{"Movies", "TV", "Kids TV", "Music"}},
		{"test button", Event{Type: "Test", Kind: media.Shows}, nil},
		{"grab downloads nothing yet", Event{Type: "Grab", Kind: media.Movies}, nil},
	} {
		var got []string
		for _, l := range Plan(c.event, libs) {
			got = append(got, l.Name)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
