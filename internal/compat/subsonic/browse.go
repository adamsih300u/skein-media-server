package subsonic

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

func (a *api) browseRoutes(t map[string]handler) {
	t["getmusicfolders"] = a.musicFolders
	t["getindexes"] = func(c *call) { a.artistIndex(c, func(r *Response, x *Artists) { r.Indexes = x }) }
	t["getartists"] = func(c *call) { a.artistIndex(c, func(r *Response, x *Artists) { r.Artists = x }) }
	t["getartist"] = a.artist
	t["getalbum"] = a.album
	t["getsong"] = a.song
	t["getmusicdirectory"] = a.musicDirectory
	t["getgenres"] = a.genres
}

// every reads all pages of q: some calls (the artist index) must return the
// whole list, which the catalog serves in capped pages.
func (a *api) every(ctx context.Context, q catalog.Query) (catalog.Page, error) {
	q.Limit = catalog.MaxLimit
	var all catalog.Page
	for {
		pg, err := a.Catalog.Items(ctx, q)
		if err != nil {
			return all, err
		}
		all.Items = append(all.Items, pg.Items...)
		all.Total = pg.Total
		all.ChildCount = merge(all.ChildCount, pg.ChildCount)
		all.UserData = merge(all.UserData, pg.UserData)
		if len(pg.Items) == 0 || len(all.Items) >= pg.Total {
			return all, nil
		}
		q.Offset = len(all.Items)
	}
}

func merge[V any](dst, src map[uuid.UUID]V) map[uuid.UUID]V {
	if dst == nil {
		dst = make(map[uuid.UUID]V, len(src))
	}
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// musicItem loads an item of the wanted kinds the caller may see. It answers
// the error itself and returns false when there is none.
func (c *call) musicItem(name string, kinds ...media.ItemKind) (catalog.Item, bool) {
	id, ok := c.id(name)
	if !ok {
		return catalog.Item{}, false
	}
	it, err := c.Catalog.Item(c.r.Context(), id)
	if err == nil && !containsKind(kinds, it.Kind) {
		err = catalog.ErrNotFound
	}
	return it, !c.check(err)
}

func containsKind(kinds []media.ItemKind, k media.ItemKind) bool {
	for _, x := range kinds {
		if x == k {
			return true
		}
	}
	return false
}

func (a *api) musicFolders(c *call) {
	libs, err := a.Catalog.Libraries(c.r.Context())
	if c.check(err) {
		return
	}
	out := &MusicFolders{MusicFolder: []MusicFolder{}}
	for _, l := range libs {
		if l.Kind == media.Music {
			out.MusicFolder = append(out.MusicFolder, MusicFolder{ID: l.ID.String(), Name: l.Name})
		}
	}
	c.wrap(func(r *Response) { r.MusicFolders = out })
}

func (a *api) artistIndex(c *call, set func(*Response, *Artists)) {
	q := catalog.Query{Kinds: []media.ItemKind{media.Artist}}
	if id, err := uuid.Parse(c.str("musicFolderId")); err == nil {
		q.LibraryID = &id
	}
	pg, err := a.every(c.r.Context(), q)
	if c.check(err) {
		return
	}
	v, err := c.viewOf(c.r.Context(), pg.Items, pg)
	if c.check(err) {
		return
	}
	c.wrap(func(r *Response) { set(r, indexed(pg.Items, v)) })
}

func (a *api) artist(c *call) {
	it, ok := c.musicItem("id", media.Artist)
	if !ok {
		return
	}
	pg, err := a.every(c.r.Context(), catalog.Query{ParentID: &it.ID, Kinds: []media.ItemKind{media.Album}, Sort: catalog.SortYear})
	if c.check(err) {
		return
	}
	v, err := c.viewOf(c.r.Context(), append([]catalog.Item{it}, pg.Items...), pg)
	if c.check(err) {
		return
	}
	v.kids = merge(v.kids, map[uuid.UUID]int64{it.ID: int64(len(pg.Items))})
	out := v.artist(it)
	out.Album = v.albums(pg.Items)
	c.wrap(func(r *Response) { r.Artist = &out })
}

// albumWithSongs loads an album and its tracks in disc and track order.
func (a *api) albumWithSongs(c *call, it catalog.Item) (AlbumID3, view, bool) {
	pg, err := a.every(c.r.Context(), catalog.Query{ParentID: &it.ID, Kinds: []media.ItemKind{media.Track}, Sort: catalog.SortIndex})
	if c.check(err) {
		return AlbumID3{}, view{}, false
	}
	v, err := c.viewOf(c.r.Context(), append([]catalog.Item{it}, pg.Items...), pg)
	if c.check(err) {
		return AlbumID3{}, view{}, false
	}
	out := v.album(it)
	out.Song = v.songs(pg.Items)
	out.SongCount = len(out.Song)
	for _, s := range out.Song {
		out.Duration += s.Duration
	}
	return out, v, true
}

func (a *api) album(c *call) {
	it, ok := c.musicItem("id", media.Album)
	if !ok {
		return
	}
	if out, _, ok := a.albumWithSongs(c, it); ok {
		c.wrap(func(r *Response) { r.Album = &out })
	}
}

func (a *api) song(c *call) {
	it, ok := c.musicItem("id", media.Track)
	if !ok {
		return
	}
	v, err := c.viewOf(c.r.Context(), []catalog.Item{it}, catalog.Page{})
	if c.check(err) {
		return
	}
	out := v.song(it)
	c.wrap(func(r *Response) { r.Song = &out })
}

// musicDirectory is the folder view older clients browse: an artist holds
// albums, an album holds songs.
func (a *api) musicDirectory(c *call) {
	it, ok := c.musicItem("id", media.Artist, media.Album)
	if !ok {
		return
	}
	dir := Directory{ID: it.ID.String(), Parent: idOf(it.SeriesID), Name: it.Name}
	if it.Kind == media.Artist {
		pg, err := a.every(c.r.Context(), catalog.Query{ParentID: &it.ID, Kinds: []media.ItemKind{media.Album}, Sort: catalog.SortYear})
		if c.check(err) {
			return
		}
		v, err := c.viewOf(c.r.Context(), pg.Items, pg)
		if c.check(err) {
			return
		}
		dir.Parent = ""
		dir.Child = make([]Child, len(pg.Items))
		for i, al := range pg.Items {
			dir.Child[i] = v.dirOf(al)
		}
	} else {
		al, _, ok := a.albumWithSongs(c, it)
		if !ok {
			return
		}
		dir.Child = al.Song
	}
	c.wrap(func(r *Response) { r.Directory = &dir })
}

func (a *api) genres(c *call) {
	list, err := a.Catalog.Genres(c.r.Context())
	if c.check(err) {
		return
	}
	out := &Genres{Genre: make([]Genre, len(list))}
	for i, g := range list {
		out.Genre[i] = Genre{SongCount: int(g.Songs), AlbumCount: int(g.Albums), Value: g.Name}
	}
	c.wrap(func(r *Response) { r.Genres = out })
}
