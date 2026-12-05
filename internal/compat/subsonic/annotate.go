package subsonic

import (
	"github.com/google/uuid"
)

func (a *api) annotateRoutes(t map[string]handler) {
	t["star"] = func(c *call) { a.star(c, true) }
	t["unstar"] = func(c *call) { a.star(c, false) }
	t["scrobble"] = a.scrobble
	t["setrating"] = okEmpty // Skein keeps no ratings; accepting the call keeps clients quiet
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
// "now playing" report (submission=false) is accepted and not kept.
func (a *api) scrobble(c *call) {
	ids := c.ids("id")
	if len(ids) == 0 {
		c.fail(codeMissing, "Required parameter is missing: id")
		return
	}
	if c.bool("submission", true) {
		for _, id := range ids {
			if _, err := a.Catalog.Scrobble(c.r.Context(), id); c.check(err) {
				return
			}
		}
	}
	okEmpty(c)
}
