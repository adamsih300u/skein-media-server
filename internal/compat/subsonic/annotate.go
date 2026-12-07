package subsonic

import (
	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/nowplaying"
)

func (a *api) annotateRoutes(t map[string]handler) {
	t["star"] = func(c *call) { a.star(c, true) }
	t["unstar"] = func(c *call) { a.star(c, false) }
	t["scrobble"] = a.scrobble
	t["setrating"] = a.setRating
}

// setRating stores 1 to 5 stars for the caller; 0 removes the rating.
func (a *api) setRating(c *call) {
	id, ok := c.id("id")
	if !ok {
		return
	}
	stars := c.int("rating", -1)
	if stars < 0 || stars > catalog.MaxRating {
		c.fail(codeMissing, "Required parameter rating is 0 to 5")
		return
	}
	if _, err := a.Catalog.SetRating(c.r.Context(), id, stars); c.check(err) {
		return
	}
	okEmpty(c)
}

func okEmpty(c *call) { c.wrap(func(*Response) {}) }

// starTargets is every id a star call names: songs and albums and artists
// all arrive by id, or by the two older parameters.
func (c *call) starTargets() []uuid.UUID {
	var out []uuid.UUID
	for _, n := range []string{"id", "albumId", "artistId"} {
		out = append(out, c.ids(n)...)
	}
	return out
}

func (a *api) star(c *call, on bool) {
	ids := c.starTargets()
	if len(ids) == 0 {
		c.fail(codeMissing, "Required parameter is missing: id")
		return
	}
	for _, id := range ids {
		if _, err := a.Catalog.SetFavorite(c.r.Context(), id, on); c.check(err) {
			return
		}
	}
	okEmpty(c)
}

// scrobble counts a play when the client reports one as submitted. A
// "now playing" notice (submission=false) feeds Now Playing.
func (a *api) scrobble(c *call) {
	ids := c.ids("id")
	if len(ids) == 0 {
		c.fail(codeMissing, "Required parameter is missing: id")
		return
	}
	if !c.bool("submission", true) {
		a.nowOn(c, ids[0])
	} else {
		for _, id := range ids {
			if _, err := a.Catalog.Scrobble(c.r.Context(), id); c.check(err) {
				return
			}
		}
	}
	okEmpty(c)
}

// nowOn notes the track a client says it is playing. Ids the caller can't see
// are ignored. The report lasts as long as the track.
func (a *api) nowOn(c *call, id uuid.UUID) {
	f, err := a.Catalog.File(c.r.Context(), id)
	if err != nil {
		return
	}
	a.NowPlaying.Playing(c.r.Context(), c.p, c.r, nowplaying.State{Media: id, Kind: nowplaying.Item, DurationMs: f.DurationMs})
}
