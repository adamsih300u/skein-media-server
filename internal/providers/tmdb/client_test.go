package tmdb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
)

const token = "eyJfake.v4.token"

// fake serves testdata fixtures by path and checks auth on every call.
func fake(t *testing.T) (*Client, *atomic.Int32) {
	t.Helper()
	routes := map[string]string{
		"/find/tt0113277":                    "find_imdb.json",
		"/find/79126":                        "find_tvdb.json",
		"/search/movie":                      "search_movie.json",
		"/search/tv":                         "search_tv.json",
		"/movie/949/images":                  "movie_images.json",
		"/tv/1438/images":                    "tv_images.json",
		"/tv/1438/season/1/images":           "season_images.json",
		"/tv/1438/season/1/episode/1/images": "episode_images.json",
		"/tv/1438/external_ids":              "tv_external_ids.json",
	}
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer "+token || r.URL.Query().Has("api_key") {
			t.Errorf("bad auth on %s", r.URL)
		}
		name, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return New(Options{Key: token, BaseURL: srv.URL, ImageBaseURL: "https://img/"}), &calls
}

func TestFindByExternalIDs(t *testing.T) {
	c, _ := fake(t)
	ctx := context.Background()
	ids, err := c.ResolveIDs(ctx, providers.Target{Kind: media.Movie, Name: "Heat", IDs: media.ProviderIDs{IMDB: "tt0113277"}})
	if err != nil || ids.TMDB != "949" {
		t.Fatalf("movie by imdb: %+v %v", ids, err)
	}
	ids, err = c.ResolveIDs(ctx, providers.Target{Kind: media.Series, Name: "The Wire", IDs: media.ProviderIDs{TVDB: "79126"}})
	if err != nil || ids.TMDB != "1438" || ids.IMDB != "tt0306414" {
		t.Fatalf("series by tvdb: %+v %v", ids, err)
	}
}

func TestSearchByTitleYear(t *testing.T) {
	c, _ := fake(t)
	ids, err := c.ResolveIDs(context.Background(), providers.Target{Kind: media.Movie, Name: "Heat", Year: 1995})
	if err != nil || ids.TMDB != "949" {
		t.Fatalf("search picked %+v %v", ids, err)
	}
	ids, err = c.ResolveIDs(context.Background(), providers.Target{Kind: media.Series, Name: "The Wire", Year: 2002})
	if err != nil || ids.TMDB != "1438" || ids.TVDB != "79126" {
		t.Fatalf("tv search %+v %v", ids, err)
	}
}

func TestImageLists(t *testing.T) {
	c, _ := fake(t)
	ctx := context.Background()
	wire := media.ProviderIDs{TMDB: "1438"}
	cases := []struct {
		target providers.Target
		kinds  map[media.ImageKind]int
	}{
		{providers.Target{Kind: media.Movie, IDs: media.ProviderIDs{TMDB: "949"}}, map[media.ImageKind]int{media.ImagePrimary: 2, media.ImageBackdrop: 1, media.ImageLogo: 1}},
		{providers.Target{Kind: media.Series, IDs: wire}, map[media.ImageKind]int{media.ImagePrimary: 1, media.ImageBackdrop: 1}},
		{providers.Target{Kind: media.Season, IDs: wire, Season: 1}, map[media.ImageKind]int{media.ImagePrimary: 1}},
		{providers.Target{Kind: media.Episode, IDs: wire, Season: 1, Episode: 1}, map[media.ImageKind]int{media.ImagePrimary: 1}},
	}
	for _, tc := range cases {
		got, err := c.Images(ctx, tc.target, "en")
		if err != nil {
			t.Fatalf("%s: %v", tc.target.Kind, err)
		}
		count := map[media.ImageKind]int{}
		for _, cand := range got {
			count[cand.Kind]++
			if !strings.HasPrefix(cand.URL, "https://img/original/") || cand.Source != media.SourceTMDB {
				t.Errorf("candidate %+v", cand)
			}
		}
		for k, n := range tc.kinds {
			if count[k] != n {
				t.Errorf("%s %s: %d, want %d", tc.target.Kind, k, count[k], n)
			}
		}
	}
}

func TestNoIDNoCall(t *testing.T) {
	c, calls := fake(t)
	got, err := c.Images(context.Background(), providers.Target{Kind: media.Movie}, "en")
	if err != nil || got != nil || calls.Load() != 0 {
		t.Fatalf("got %v err %v calls %d", got, err, calls.Load())
	}
}
