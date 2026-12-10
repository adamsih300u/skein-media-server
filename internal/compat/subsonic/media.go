package subsonic

import (
	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/nowplaying"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/trackstream"
)

func (a *api) mediaRoutes(t map[string]handler) {
	t["stream"] = a.stream
	t["download"] = a.download
	t["getcoverart"] = a.coverArt
}

// track loads the track a call names. A track the caller may not see is
// answered as not found, like any other missing id.
func (a *api) track(c *call) (catalog.File, bool) {
	id, ok := c.id("id")
	if !ok {
		return catalog.File{}, false
	}
	f, err := a.Catalog.File(c.r.Context(), id)
	if err == nil && f.Kind != media.Track {
		err = catalog.ErrNotFound
	}
	return f, !c.check(err)
}

// stream sends a track as it is, or converted when the file is over the
// client's maxBitRate (kbps) or names a format the client can't take as is.
// The decision is the same one Jellyfin's /Audio/{id}/stream makes.
func (a *api) stream(c *call) {
	if id, err := uuid.Parse(c.str("id")); err == nil && c.relayStation(id) {
		return
	}
	f, ok := a.track(c)
	if !ok {
		return
	}
	maxBps := int64(c.int("maxBitRate", 0)) * 1000
	limit, err := a.Network.Limit(c.r.Context(), c.r)
	if c.check(err) {
		return
	}
	plan := playback.ForRequest(f.Source(limit), c.str("format"), maxBps)
	a.NowPlaying.Delivering(c.r.Context(), c.p, f.ID, plan, playback.Placement{})
	a.NowPlaying.Playing(c.r.Context(), c.p, c.r, nowplaying.State{
		Media: f.ID, Kind: nowplaying.Item, DurationMs: f.DurationMs, Inferred: true,
		PositionMs: int64(max(c.int("timeOffset", 0), 0)) * 1000,
	})
	trackstream.Serve(c.w, c.r, a.Transcode, f, plan, trackstream.Options{
		StartMs: int64(max(c.int("timeOffset", 0), 0)) * 1000, Kbps: c.int("maxBitRate", 0),
	})
}

// download sends the original file, whatever the client plays.
func (a *api) download(c *call) {
	if f, ok := a.track(c); ok {
		trackstream.Serve(c.w, c.r, a.Transcode, f, playback.Plan{Mode: playback.Direct}, trackstream.Options{})
	}
}

// coverArt serves the primary image of an item. The item is read first, in
// the caller's scope, so art of a hidden item is not served.
func (a *api) coverArt(c *call) {
	id, ok := c.id("id")
	if !ok {
		return
	}
	if _, err := a.Catalog.Item(c.r.Context(), id); c.check(err) {
		return
	}
	if a.Art == nil {
		c.notFound()
		return
	}
	size := max(c.int("size", 0), 0)
	a.Art.Write(c.w, c.r, artwork.Request{ItemID: id, Kind: media.ImagePrimary, MaxWidth: size, MaxHeight: size})
}
