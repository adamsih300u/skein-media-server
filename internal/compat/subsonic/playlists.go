package subsonic

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
)

func (a *api) playlistRoutes(t map[string]handler) {
	t["getplaylists"] = a.playlists
	t["getplaylist"] = a.playlist
	t["createplaylist"] = a.createPlaylist
	t["updateplaylist"] = a.updatePlaylist
	t["deleteplaylist"] = a.deletePlaylist
}

func playlistOf(p catalog.Playlist) Playlist {
	return Playlist{
		ID: p.ID.String(), Name: p.Name, Comment: p.Description, Owner: p.OwnerName, Public: p.Share == "all",
		SongCount: int(p.TrackCount), Duration: int(p.DurationMs / 1000), Created: stamp(p.CreatedAt), Changed: stamp(p.UpdatedAt),
	}
}

func (a *api) playlists(c *call) {
	list, err := a.Catalog.Playlists(c.r.Context())
	if c.check(err) {
		return
	}
	out := &Playlists{Playlist: make([]Playlist, len(list))}
	for i, p := range list {
		out.Playlist[i] = playlistOf(p)
	}
	c.wrap(func(r *Response) { r.Playlists = out })
}

// playlistView loads a playlist as the caller sees it: only the tracks they
// may see, which is also what the indexes of updatePlaylist refer to.
func (a *api) playlistView(c *call, id uuid.UUID) (Playlist, catalog.PlaylistView, bool) {
	pv, err := a.Catalog.PlaylistByID(c.r.Context(), id)
	if c.check(err) {
		return Playlist{}, pv, false
	}
	items := make([]catalog.Item, len(pv.Tracks))
	for i, t := range pv.Tracks {
		items[i] = t.Item
	}
	v, err := c.viewOf(c.r.Context(), items, catalog.Page{UserData: pv.UserData})
	if c.check(err) {
		return Playlist{}, pv, false
	}
	out := playlistOf(pv.Playlist)
	out.Entry = v.songs(items)
	return out, pv, true
}

func (a *api) playlist(c *call) {
	id, ok := c.id("id")
	if !ok {
		return
	}
	if out, _, ok := a.playlistView(c, id); ok {
		c.wrap(func(r *Response) { r.Playlist = &out })
	}
}

// createPlaylist makes a playlist from name, or replaces the tracks of the
// one named by playlistId.
func (a *api) createPlaylist(c *call) {
	ctx, songs := c.r.Context(), c.ids("songId")
	var id uuid.UUID
	if existing := c.str("playlistId"); existing != "" {
		var ok bool
		if id, ok = c.id("playlistId"); !ok {
			return
		}
		if !a.clearPlaylist(c, id) {
			return
		}
		if len(songs) > 0 {
			if _, err := a.Catalog.AddToPlaylist(ctx, id, songs); c.check(err) {
				return
			}
		}
	} else {
		p, err := a.Catalog.CreatePlaylist(ctx, c.str("name"), "", songs)
		if c.check(err) {
			return
		}
		id = p.ID
	}
	if out, _, ok := a.playlistView(c, id); ok {
		c.wrap(func(r *Response) { r.Playlist = &out })
	}
}

func (a *api) clearPlaylist(c *call, id uuid.UUID) bool {
	pv, err := a.Catalog.PlaylistByID(c.r.Context(), id)
	if c.check(err) {
		return false
	}
	for _, t := range pv.Tracks {
		if c.check(a.Catalog.RemoveFromPlaylist(c.r.Context(), id, t.EntryID)) {
			return false
		}
	}
	return true
}

func (a *api) updatePlaylist(c *call) {
	ctx := c.r.Context()
	id, ok := c.id("playlistId")
	if !ok {
		return
	}
	if !a.renamePlaylist(c, id) {
		return
	}
	if !a.removeIndexes(c, id) {
		return
	}
	if add := c.ids("songIdToAdd"); len(add) > 0 {
		if _, err := a.Catalog.AddToPlaylist(ctx, id, add); c.check(err) {
			return
		}
	}
	okEmpty(c)
}

// renamePlaylist applies the name, comment and public parameters that were
// sent. Only the owner may; an editor may change entries, not these.
func (a *api) renamePlaylist(c *call, id uuid.UUID) bool {
	var name, desc, share *string
	if c.v.Has("name") {
		n := c.str("name")
		name = &n
	}
	if c.v.Has("comment") {
		d := c.str("comment")
		desc = &d
	}
	if c.v.Has("public") {
		s := "private"
		if c.bool("public", false) {
			s = "all"
		}
		share = &s
	}
	if name == nil && desc == nil && share == nil {
		return true
	}
	_, err := a.Catalog.UpdatePlaylist(c.r.Context(), id, name, desc, share)
	return !c.check(err)
}

// removeIndexes drops the entries at the given positions of the list the
// client was shown, highest first so earlier ones keep their place.
func (a *api) removeIndexes(c *call, id uuid.UUID) bool {
	raw := c.v["songIndexToRemove"]
	if len(raw) == 0 {
		return true
	}
	pv, err := a.Catalog.PlaylistByID(c.r.Context(), id)
	if c.check(err) {
		return false
	}
	drop := map[int]bool{}
	for _, s := range raw {
		if n, err := strconv.Atoi(s); err == nil && n >= 0 && n < len(pv.Tracks) {
			drop[n] = true
		}
	}
	for i := len(pv.Tracks) - 1; i >= 0; i-- {
		if drop[i] && c.check(a.Catalog.RemoveFromPlaylist(c.r.Context(), id, pv.Tracks[i].EntryID)) {
			return false
		}
	}
	return true
}

func (a *api) deletePlaylist(c *call) {
	id, ok := c.id("id")
	if !ok {
		return
	}
	if c.check(a.Catalog.DeletePlaylist(c.r.Context(), id)) {
		return
	}
	okEmpty(c)
}
