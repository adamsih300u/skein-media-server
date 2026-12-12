package tmdb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
)

const movieJSON = `{"overview":"Thieves.","tagline":"Saga","genres":[{"name":"Crime"},{"name":"Drama"}],
"production_companies":[{"name":"Regency"}],"vote_average":7.9,"vote_count":900,"release_date":"1995-12-15",
"credits":{"cast":[{"id":1158,"name":"Al Pacino","character":"Hanna"}]},
"release_dates":{"results":[{"iso_3166_1":"GB","release_dates":[{"certification":"18"}]},
{"iso_3166_1":"US","release_dates":[{"certification":""},{"certification":"R"}]}]}}`

const seasonJSON = `{"episodes":[{"episode_number":1,"overview":"Pilot.","vote_average":8.1,"vote_count":40,"air_date":"2002-06-02",
"guest_stars":[{"id":77,"name":"Ann Guest","character":"Nurse"}]},
{"episode_number":2,"overview":"Two.","vote_average":3,"vote_count":1,"air_date":"2002-06-09"}]}`

func metaClient(t *testing.T) (*Client, *atomic.Int32) {
	t.Helper()
	var seasonCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/949":
			if r.URL.Query().Get("append_to_response") != "credits,release_dates" {
				t.Errorf("append_to_response = %q", r.URL.Query().Get("append_to_response"))
			}
			_, _ = w.Write([]byte(movieJSON))
		case "/tv/1438/season/1":
			seasonCalls.Add(1)
			_, _ = w.Write([]byte(seasonJSON))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return New(Options{Key: token, BaseURL: srv.URL}), &seasonCalls
}

func TestMovieMetadata(t *testing.T) {
	c, _ := metaClient(t)
	m, err := c.Metadata(context.Background(), providers.Target{Kind: media.Movie, IDs: media.ProviderIDs{TMDB: "949"}}, "en")
	if err != nil {
		t.Fatal(err)
	}
	if m.Overview != "Thieves." || m.Studio != "Regency" || m.ContentRating != "R" || m.Premiered != "1995-12-15" ||
		m.Rating != 7.9 || len(m.Genres) != 2 || len(m.Cast) != 1 || m.Cast[0].Role != "Hanna" || m.Cast[0].TMDBID != "1158" {
		t.Errorf("got %+v", m)
	}
}

func TestEpisodeMetadataSharesOneSeasonRequest(t *testing.T) {
	c, calls := metaClient(t)
	ctx := context.Background()
	tgt := providers.Target{Kind: media.Episode, IDs: media.ProviderIDs{TMDB: "1438"}, Season: 1, Episode: 1}
	m, err := c.Metadata(ctx, tgt, "en")
	if err != nil || m.Overview != "Pilot." || m.Rating != 8.1 || m.Premiered != "2002-06-02" ||
		len(m.Cast) != 1 || m.Cast[0].Name != "Ann Guest" || m.Cast[0].TMDBID != "77" {
		t.Fatalf("episode 1: %+v %v", m, err)
	}
	tgt.Episode = 2
	m, err = c.Metadata(ctx, tgt, "en")
	if err != nil || m.Overview != "Two." || m.Rating != 0 {
		t.Fatalf("episode 2: %+v %v (a single vote is not a score)", m, err)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("season fetched %d times, want 1", n)
	}
}

func TestMetadataWithoutIDIsEmpty(t *testing.T) {
	c, _ := metaClient(t)
	m, err := c.Metadata(context.Background(), providers.Target{Kind: media.Movie}, "en")
	if err != nil || !m.Empty() {
		t.Errorf("got %+v %v", m, err)
	}
}
