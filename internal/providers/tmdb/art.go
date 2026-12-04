package tmdb

import (
	"context"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
)

var (
	_ providers.ArtProvider = (*Client)(nil)
	_ providers.IDResolver  = (*Client)(nil)
)

// Source names TMDB in library options and item_images.
func (c *Client) Source() media.ImageSource { return media.SourceTMDB }

// Images lists TMDB art for t. Without a TMDB id it returns nothing.
func (c *Client) Images(ctx context.Context, t providers.Target, lang string) ([]providers.Candidate, error) {
	id := t.IDs.TMDB
	if id == "" || (t.Kind == media.Episode && t.Episode == 0) {
		return nil, nil // no id, or an unnumbered special TMDB can't address
	}
	var (
		im  Images
		err error
	)
	switch t.Kind {
	case media.Movie:
		im, err = c.MovieImages(ctx, id, lang)
	case media.Series:
		im, err = c.TVImages(ctx, id, lang)
	case media.Season:
		im, err = c.SeasonImages(ctx, id, t.Season, lang)
	case media.Episode:
		im, err = c.EpisodeImages(ctx, id, t.Season, t.Episode)
	}
	if err != nil {
		return nil, err
	}
	var out []providers.Candidate
	out = c.add(out, media.ImagePrimary, im.Posters)
	out = c.add(out, media.ImagePrimary, im.Stills)
	out = c.add(out, media.ImageBackdrop, im.Backdrops)
	out = c.add(out, media.ImageLogo, im.Logos)
	return out, nil
}

func (c *Client) add(out []providers.Candidate, kind media.ImageKind, in []Image) []providers.Candidate {
	for _, im := range in {
		if strings.HasSuffix(strings.ToLower(im.FilePath), ".svg") {
			continue // many TMDB logos are SVG, which Skein can't resize
		}
		lang := ""
		if im.Lang != nil {
			lang = *im.Lang
		}
		out = append(out, providers.Candidate{
			Kind: kind, Source: media.SourceTMDB, URL: c.ImageURL(im.FilePath), Lang: lang,
			Width: im.Width, Height: im.Height, Score: im.VoteAverage + float64(min(im.VoteCount, 50))/100,
		})
	}
	return out
}

// ResolveIDs finds the TMDB id of a movie or series, preferring exact
// external ids over a title search, and a series' TVDB id for fanart.tv.
func (c *Client) ResolveIDs(ctx context.Context, t providers.Target) (media.ProviderIDs, error) {
	ids := t.IDs
	var err error
	switch t.Kind {
	case media.Movie:
		if ids.TMDB == "" {
			ids.TMDB, err = c.findMovie(ctx, t)
		}
	case media.Series:
		if ids.TMDB == "" {
			ids.TMDB, err = c.findSeries(ctx, t)
		}
		if err == nil && ids.TMDB != "" && (ids.TVDB == "" || ids.IMDB == "") {
			var ext ExternalIDs
			if ext, err = c.TVExternalIDs(ctx, ids.TMDB); err == nil {
				if ids.TVDB == "" && ext.TVDBID != nil && *ext.TVDBID > 0 {
					ids.TVDB = strconv.Itoa(*ext.TVDBID)
				}
				if ids.IMDB == "" {
					ids.IMDB = ext.IMDBID
				}
			}
		}
	}
	return ids, err
}

func (c *Client) findMovie(ctx context.Context, t providers.Target) (string, error) {
	if t.IDs.IMDB != "" {
		r, err := c.Find(ctx, t.IDs.IMDB, "imdb_id")
		if err != nil || len(r.MovieResults) > 0 {
			return firstID(r.MovieResults), err
		}
	}
	res, err := c.SearchMovie(ctx, t.Name, t.Year)
	return pick(res, t.Year), err
}

func (c *Client) findSeries(ctx context.Context, t providers.Target) (string, error) {
	for _, ext := range []struct{ id, source string }{{t.IDs.TVDB, "tvdb_id"}, {t.IDs.IMDB, "imdb_id"}} {
		if ext.id == "" {
			continue
		}
		r, err := c.Find(ctx, ext.id, ext.source)
		if err != nil || len(r.TVResults) > 0 {
			return firstID(r.TVResults), err
		}
	}
	res, err := c.SearchTV(ctx, t.Name, t.Year)
	return pick(res, t.Year), err
}

func firstID(r []idOnly) string {
	if len(r) == 0 {
		return ""
	}
	return strconv.Itoa(r[0].ID)
}

// pick takes the first result within a year of want, or the first result
// when the year is unknown.
func pick(res []SearchResult, want int) string {
	for _, r := range res {
		if want == 0 || r.Year == 0 || abs(r.Year-want) <= 1 {
			return strconv.Itoa(r.ID)
		}
	}
	return ""
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
