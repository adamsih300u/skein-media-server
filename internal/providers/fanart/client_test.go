package fanart

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
)

type seen struct{ apiKey, clientKey, query string }

func fake(t *testing.T, clientKey string) (*Client, *[]seen) {
	t.Helper()
	var log []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log = append(log, seen{r.Header.Get("Api-Key"), r.Header.Get("Client-Key"), r.URL.RawQuery})
		file := map[string]string{"/movies/949": "movie_949.json", "/tv/79126": "tv_79126.json"}[r.URL.Path]
		if file == "" {
			http.NotFound(w, r)
			return
		}
		b, _ := os.ReadFile("testdata/" + file)
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return New(Options{Key: "project", ClientKey: clientKey, BaseURL: srv.URL}), &log
}

func byKind(c []providers.Candidate) map[media.ImageKind][]providers.Candidate {
	out := map[media.ImageKind][]providers.Candidate{}
	for _, x := range c {
		out[x.Kind] = append(out[x.Kind], x)
	}
	return out
}

func TestMovieWithoutClientKey(t *testing.T) {
	c, log := fake(t, "")
	got, err := c.Images(context.Background(), providers.Target{Kind: media.Movie, IDs: media.ProviderIDs{TMDB: "949"}}, "en")
	if err != nil {
		t.Fatal(err)
	}
	k := byKind(got)
	for _, want := range []media.ImageKind{media.ImageLogo, media.ImageArt, media.ImageBackdrop, media.ImageBanner, media.ImageThumb, media.ImageDisc} {
		if len(k[want]) == 0 {
			t.Errorf("no %s", want)
		}
	}
	// hdmovielogo outranks movielogo even with fewer likes.
	best := k[media.ImageLogo][0]
	for _, l := range k[media.ImageLogo] {
		if l.Score > best.Score {
			best = l
		}
	}
	if best.URL[len(best.URL)-10:] != "heat-1.png" {
		t.Errorf("best logo %s", best.URL)
	}
	if k[media.ImageBackdrop][0].Lang != "" {
		t.Errorf("backdrop lang %q", k[media.ImageBackdrop][0].Lang)
	}
	if (*log)[0].apiKey != "project" || (*log)[0].clientKey != "" || (*log)[0].query != "" {
		t.Errorf("request %+v", (*log)[0])
	}
}

func TestTVSeasonWithClientKey(t *testing.T) {
	c, log := fake(t, "personal")
	got, err := c.Images(context.Background(), providers.Target{Kind: media.Season, Season: 2, IDs: media.ProviderIDs{TVDB: "79126"}}, "en")
	if err != nil {
		t.Fatal(err)
	}
	k := byKind(got)
	if len(k[media.ImagePrimary]) != 1 || k[media.ImagePrimary][0].URL[len(k[media.ImagePrimary][0].URL)-11:] != "wire-14.jpg" {
		t.Fatalf("season 2 posters %+v", k[media.ImagePrimary])
	}
	if (*log)[0].clientKey != "personal" {
		t.Errorf("client key not sent: %+v", (*log)[0])
	}
	series, _ := c.Images(context.Background(), providers.Target{Kind: media.Series, IDs: media.ProviderIDs{TVDB: "79126"}}, "en")
	if len(byKind(series)[media.ImageLogo]) != 1 {
		t.Errorf("series logos %+v", series)
	}
}

func TestMissingIsEmpty(t *testing.T) {
	c, _ := fake(t, "")
	got, err := c.Images(context.Background(), providers.Target{Kind: media.Movie, IDs: media.ProviderIDs{TMDB: "1"}}, "en")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v err %v", got, err)
	}
	got, err = c.Images(context.Background(), providers.Target{Kind: media.Episode, IDs: media.ProviderIDs{TVDB: "79126"}}, "en")
	if err != nil || got != nil {
		t.Fatalf("episode: %v %v", got, err)
	}
}
