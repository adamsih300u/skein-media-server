// Package fanart is a client for the fanart.tv v3 API: logos, clear art,
// banners, thumbs and disc art. Keys travel in the api-key and client-key
// headers so they stay out of URLs.
package fanart

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/providers/httpx"
)

const defaultBase = "https://webservice.fanart.tv/v3"

// Options configures a Client.
type Options struct {
	Key       string // project key
	ClientKey string // optional personal key; skips the ~7 day delay on new art
	BaseURL   string // tests
	HTTP      *http.Client
	Sleep     func(context.Context, time.Duration) error
}

// Client calls fanart.tv.
type Client struct {
	h    *httpx.Client
	o    Options
	base string
}

// New returns a client limited to 10 requests per second.
func New(o Options) *Client {
	base := o.BaseURL
	if base == "" {
		base = defaultBase
	}
	h := httpx.New(httpx.Options{Name: "fanarttv", Rate: 10, Burst: 5, Secrets: []string{o.Key, o.ClientKey}, HTTP: o.HTTP, Sleep: o.Sleep})
	return &Client{h: h, o: o, base: strings.TrimRight(base, "/")}
}

// Image is one fanart.tv image.
type Image struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Lang   string `json:"lang"`
	Likes  string `json:"likes"`
	Season string `json:"season"` // season art only; "all" or a number
}

// LikeCount parses the likes string.
func (i Image) LikeCount() int {
	n, _ := strconv.Atoi(i.Likes)
	return n
}

// Response maps a fanart.tv art type (hdmovielogo, seasonposter...) to images.
type Response map[string][]Image

// Movie lists art for a movie by TMDB or IMDb id.
func (c *Client) Movie(ctx context.Context, id string) (Response, error) {
	return c.get(ctx, "/movies/"+url.PathEscape(id))
}

// TV lists art for a series by TVDB id.
func (c *Client) TV(ctx context.Context, tvdbID string) (Response, error) {
	return c.get(ctx, "/tv/"+url.PathEscape(tvdbID))
}

func (c *Client) get(ctx context.Context, path string) (Response, error) {
	u, err := url.Parse(c.base + path)
	if err != nil {
		return nil, err
	}
	hdr := http.Header{"Api-Key": {c.o.Key}}
	if c.o.ClientKey != "" {
		hdr.Set("Client-Key", c.o.ClientKey)
	}
	// The body mixes image arrays with name/id strings; keep only arrays.
	var raw map[string]json.RawMessage
	if err := c.h.GetJSON(ctx, u, hdr, &raw); err != nil {
		return nil, err
	}
	out := Response{}
	for k, v := range raw {
		var imgs []Image
		if json.Unmarshal(v, &imgs) == nil && len(imgs) > 0 {
			out[k] = imgs
		}
	}
	return out, nil
}
