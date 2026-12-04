package fanart

import (
	"context"
	"errors"
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
	"github.com/adamsih300u/skein/internal/providers/httpx"
)

var _ providers.ArtProvider = (*Client)(nil)

// Art type names, best first within a kind.
var (
	movieTypes = map[media.ImageKind][]string{
		media.ImagePrimary:  {"movieposter"},
		media.ImageBackdrop: {"moviebackground"},
		media.ImageLogo:     {"hdmovielogo", "movielogo"},
		media.ImageArt:      {"hdmovieclearart", "movieart"},
		media.ImageBanner:   {"moviebanner"},
		media.ImageThumb:    {"moviethumb"},
		media.ImageDisc:     {"moviedisc"},
	}
	seriesTypes = map[media.ImageKind][]string{
		media.ImagePrimary:  {"tvposter"},
		media.ImageBackdrop: {"showbackground"},
		media.ImageLogo:     {"hdtvlogo", "clearlogo"},
		media.ImageArt:      {"hdclearart", "clearart"},
		media.ImageBanner:   {"tvbanner"},
		media.ImageThumb:    {"tvthumb"},
	}
	seasonTypes = map[media.ImageKind][]string{
		media.ImagePrimary: {"seasonposter"},
		media.ImageThumb:   {"seasonthumb"},
		media.ImageBanner:  {"seasonbanner"},
	}
)

// Source names fanart.tv in library options and item_images.
func (c *Client) Source() media.ImageSource { return media.SourceFanart }

// Images lists fanart.tv art for movies (TMDB or IMDb id) and series and
// seasons (TVDB id). Episodes have no fanart.tv art.
func (c *Client) Images(ctx context.Context, t providers.Target, _ string) ([]providers.Candidate, error) {
	var (
		resp  Response
		err   error
		types map[media.ImageKind][]string
	)
	switch {
	case t.Kind == media.Movie && (t.IDs.TMDB != "" || t.IDs.IMDB != ""):
		id := t.IDs.TMDB
		if id == "" {
			id = t.IDs.IMDB
		}
		types = movieTypes
		resp, err = c.Movie(ctx, id)
	case t.Kind == media.Series && t.IDs.TVDB != "":
		types = seriesTypes
		resp, err = c.TV(ctx, t.IDs.TVDB)
	case t.Kind == media.Season && t.IDs.TVDB != "":
		types = seasonTypes
		resp, err = c.TV(ctx, t.IDs.TVDB)
	default:
		return nil, nil
	}
	if errors.Is(err, httpx.ErrNotFound) {
		return nil, nil // fanart.tv has nothing for this item
	}
	if err != nil {
		return nil, err
	}
	return candidates(resp, types, t), nil
}

func candidates(resp Response, types map[media.ImageKind][]string, t providers.Target) []providers.Candidate {
	var out []providers.Candidate
	for kind, names := range types {
		for rank, name := range names {
			for _, im := range resp[name] {
				if t.Kind == media.Season && !seasonMatches(im.Season, t.Season) {
					continue
				}
				lang := im.Lang
				if lang == "00" {
					lang = "" // fanart.tv's "no text"
				}
				// Earlier (HD) types outrank later ones; likes break ties.
				score := float64(len(names)-rank)*1000 + float64(im.LikeCount())
				out = append(out, providers.Candidate{Kind: kind, Source: media.SourceFanart, URL: im.URL, Lang: lang, Score: score})
			}
		}
	}
	return out
}

func seasonMatches(s string, want int) bool {
	n, err := strconv.Atoi(s)
	return err == nil && n == want
}
