package tmdb

import (
	"context"
	"net/url"
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
)

var _ providers.MetadataProvider = (*Client)(nil)

// maxCast bounds the cast kept per item.
const maxCast = 20

// minVotes is how many votes a score needs to be shown; a handful of votes
// says little.
const minVotes = 5

// Metadata describes a movie, series or episode. Seasons have no text of
// their own that Skein shows. Without a TMDB id it returns nothing.
func (c *Client) Metadata(ctx context.Context, t providers.Target, lang string) (media.Metadata, error) {
	id := t.IDs.TMDB
	if id == "" {
		return media.Metadata{}, nil
	}
	switch t.Kind {
	case media.Movie:
		d, err := c.detail(ctx, "/movie/"+url.PathEscape(id), "credits,release_dates", lang)
		return d.movie(), err
	case media.Series:
		d, err := c.detail(ctx, "/tv/"+url.PathEscape(id), "credits,content_ratings", lang)
		return d.series(), err
	case media.Episode:
		if t.Episode == 0 {
			return media.Metadata{}, nil // an unnumbered special TMDB can't address
		}
		return c.episodeMeta(ctx, id, t.Season, t.Episode, lang)
	}
	return media.Metadata{}, nil
}

func (c *Client) detail(ctx context.Context, path, extra, lang string) (detail, error) {
	var d detail
	err := c.get(ctx, path, url.Values{"language": {lang}, "append_to_response": {extra}}, &d)
	return d, err
}

func (c *Client) episodeMeta(ctx context.Context, id string, seasonNo, episodeNo int, lang string) (media.Metadata, error) {
	key := id + "/" + strconv.Itoa(seasonNo) + "/" + lang
	s, ok := c.seasons.get(key)
	if !ok {
		path := "/tv/" + url.PathEscape(id) + "/season/" + strconv.Itoa(seasonNo)
		if err := c.get(ctx, path, url.Values{"language": {lang}}, &s); err != nil {
			return media.Metadata{}, err
		}
		c.seasons.put(key, s)
	}
	for _, e := range s.Episodes {
		if e.Number == episodeNo {
			return media.Metadata{
				Overview: e.Overview, Rating: score(e.VoteAverage, e.VoteCount), Premiered: e.AirDate,
				Cast: people(e.GuestStars),
			}, nil
		}
	}
	return media.Metadata{}, nil
}

func (d detail) movie() media.Metadata {
	m := d.common()
	m.Studio = first(d.Companies)
	m.Premiered = d.ReleaseDate
	for _, r := range d.ReleaseDates.Results {
		if r.Region != certRegion {
			continue
		}
		for _, rd := range r.Dates {
			if rd.Certification != "" {
				m.ContentRating = rd.Certification
				return m
			}
		}
	}
	return m
}

func (d detail) series() media.Metadata {
	m := d.common()
	m.Studio = first(d.Networks)
	m.Premiered = d.FirstAirDate
	for _, r := range d.ContentRatings.Results {
		if r.Region == certRegion {
			m.ContentRating = r.Rating
		}
	}
	return m
}

// common maps the fields movies and series share.
func (d detail) common() media.Metadata {
	m := media.Metadata{Overview: d.Overview, Tagline: d.Tagline, Rating: score(d.VoteAverage, d.VoteCount)}
	for _, g := range d.Genres {
		m.Genres = append(m.Genres, g.Name)
	}
	m.Cast = people(d.Credits.Cast)
	return m
}

// people maps TMDB cast entries, at most maxCast of them.
func people(in []cast) []media.Person {
	var out []media.Person
	for _, p := range in {
		if len(out) == maxCast {
			break
		}
		out = append(out, media.Person{Name: p.Name, Role: p.Character, TMDBID: idText(p.ID)})
	}
	return out
}

func first(in []named) string {
	if len(in) == 0 {
		return ""
	}
	return in[0].Name
}

func score(avg float64, votes int) float64 {
	if votes < minVotes {
		return 0
	}
	return avg
}

// idText is a TMDB id as text, or "" when TMDB sent none.
func idText(id int) string {
	if id <= 0 {
		return ""
	}
	return strconv.Itoa(id)
}
