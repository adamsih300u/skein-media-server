// Package tmdb is a client for The Movie Database API v3. It authenticates
// with the v4 read access token as a Bearer header so the key never appears
// in a URL; a v3 api_key is accepted as a fallback.
package tmdb

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/providers/httpx"
)

const (
	defaultBase  = "https://api.themoviedb.org/3"
	defaultImage = "https://image.tmdb.org/t/p/"
)

// Options configures a Client.
type Options struct {
	Key          string
	BaseURL      string // tests
	ImageBaseURL string // tests
	HTTP         *http.Client
	Sleep        func(context.Context, time.Duration) error
}

// Client calls TMDB.
type Client struct {
	h       *httpx.Client
	key     string
	bearer  bool
	base    string
	imgBase string
	seasons seasonCache
}

// New returns a client limited to 35 requests per second, under TMDB's ~50.
func New(o Options) *Client {
	c := &Client{
		key: o.Key, bearer: strings.HasPrefix(o.Key, "eyJ"),
		base: strings.TrimRight(or(o.BaseURL, defaultBase), "/"), imgBase: or(o.ImageBaseURL, defaultImage),
	}
	c.h = httpx.New(httpx.Options{Name: "tmdb", Rate: 35, Burst: 10, Secrets: []string{o.Key}, HTTP: o.HTTP, Sleep: o.Sleep})
	return c
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	u, err := url.Parse(c.base + path)
	if err != nil {
		return err
	}
	if q == nil {
		q = url.Values{}
	}
	hdr := http.Header{"Accept": {"application/json"}}
	if c.bearer {
		hdr.Set("Authorization", "Bearer "+c.key)
	} else {
		q.Set("api_key", c.key)
	}
	u.RawQuery = q.Encode()
	return c.h.GetJSON(ctx, u, hdr, out)
}

// ImageURL turns a file_path into a full-size image URL.
func (c *Client) ImageURL(filePath string) string { return c.imgBase + "original" + filePath }

// PhotoURL turns a person's profile_path into a 500 px photo URL.
func (c *Client) PhotoURL(filePath string) string { return c.imgBase + "w500" + filePath }

// Find looks a movie or series up by an external id. source is imdb_id or tvdb_id.
func (c *Client) Find(ctx context.Context, id, source string) (FindResult, error) {
	var out FindResult
	err := c.get(ctx, "/find/"+url.PathEscape(id), url.Values{"external_source": {source}}, &out)
	return out, err
}

// SearchMovie searches by title and, when year > 0, release year.
func (c *Client) SearchMovie(ctx context.Context, title string, year int) ([]SearchResult, error) {
	q := url.Values{"query": {title}}
	if year > 0 {
		q.Set("year", strconv.Itoa(year))
	}
	var out searchPage
	err := c.get(ctx, "/search/movie", q, &out)
	return out.results(), err
}

// SearchTV searches series by name and, when year > 0, first air year.
func (c *Client) SearchTV(ctx context.Context, name string, year int) ([]SearchResult, error) {
	q := url.Values{"query": {name}}
	if year > 0 {
		q.Set("first_air_date_year", strconv.Itoa(year))
	}
	var out searchPage
	err := c.get(ctx, "/search/tv", q, &out)
	return out.results(), err
}

// MovieImages lists a movie's posters, backdrops and logos in lang and
// without text.
func (c *Client) MovieImages(ctx context.Context, id, lang string) (Images, error) {
	var out Images
	err := c.get(ctx, "/movie/"+url.PathEscape(id)+"/images", langQuery(lang), &out)
	return out, err
}

// TVImages lists a series' posters, backdrops and logos.
func (c *Client) TVImages(ctx context.Context, id, lang string) (Images, error) {
	var out Images
	err := c.get(ctx, "/tv/"+url.PathEscape(id)+"/images", langQuery(lang), &out)
	return out, err
}

// SeasonImages lists a season's posters.
func (c *Client) SeasonImages(ctx context.Context, id string, season int, lang string) (Images, error) {
	var out Images
	err := c.get(ctx, "/tv/"+url.PathEscape(id)+"/season/"+strconv.Itoa(season)+"/images", langQuery(lang), &out)
	return out, err
}

// EpisodeImages lists an episode's stills.
func (c *Client) EpisodeImages(ctx context.Context, id string, season, episode int) (Images, error) {
	var out Images
	path := "/tv/" + url.PathEscape(id) + "/season/" + strconv.Itoa(season) + "/episode/" + strconv.Itoa(episode) + "/images"
	err := c.get(ctx, path, nil, &out)
	return out, err
}

// TVExternalIDs returns a series' TVDB and IMDb ids.
func (c *Client) TVExternalIDs(ctx context.Context, id string) (ExternalIDs, error) {
	var out ExternalIDs
	err := c.get(ctx, "/tv/"+url.PathEscape(id)+"/external_ids", nil, &out)
	return out, err
}

func langQuery(lang string) url.Values {
	short, _, _ := strings.Cut(lang, "-")
	return url.Values{"include_image_language": {short + ",null"}}
}

func or(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}
