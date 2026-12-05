package subsonic

import (
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

func (a *api) listRoutes(t map[string]handler) {
	t["getalbumlist2"] = func(c *call) { a.albumList(c, func(r *Response, l *AlbumList) { r.AlbumList2 = l }) }
	t["getalbumlist"] = func(c *call) { a.albumList(c, func(r *Response, l *AlbumList) { r.AlbumList = l }) }
	t["getrandomsongs"] = a.randomSongs
	t["getsongsbygenre"] = a.songsByGenre
	t["search3"] = a.search
	t["getstarred2"] = a.starred
}

// listSize reads Subsonic's size/count parameters, capped to one catalog page.
func (c *call) listSize(name string, def int) int {
	return min(max(c.int(name, def), 1), catalog.MaxLimit)
}

// scoped starts a query limited to the music folder the client picked, if any.
func (c *call) scoped(kinds ...media.ItemKind) catalog.Query {
	q := catalog.Query{Kinds: kinds}
	if id, err := uuid.Parse(c.str("musicFolderId")); err == nil {
		q.LibraryID = &id
	}
	return q
}

// albumList is getAlbumList2: albums by a named ordering. Orderings that
// need data Skein does not keep (ratings) fall back to name order.
func (a *api) albumList(c *call, set func(*Response, *AlbumList)) {
	ctx := c.r.Context()
	q := c.scoped(media.Album)
	q.Limit, q.Offset = c.listSize("size", 10), max(c.int("offset", 0), 0)
	var pg catalog.Page
	var err error
	switch kind := c.str("type"); kind {
	case "recent", "frequent":
		pg, err = a.Catalog.PlayedAlbums(ctx, kind == "frequent", q.Limit, q.Offset)
	default:
		if !shapeAlbumQuery(c, &q, kind) {
			return
		}
		pg, err = a.Catalog.Items(ctx, q)
	}
	if c.check(err) {
		return
	}
	v, err := c.viewOf(ctx, pg.Items, pg)
	if c.check(err) {
		return
	}
	out := &AlbumList{Album: v.albums(pg.Items)}
	c.wrap(func(r *Response) { set(r, out) })
}

// shapeAlbumQuery applies the list type to q. It answers the error itself and
// returns false for a type it does not know or one that lacks a parameter.
func shapeAlbumQuery(c *call, q *catalog.Query, kind string) bool {
	switch kind {
	case "random":
		q.Sort = catalog.SortRandom
	case "newest":
		q.Sort, q.Desc = catalog.SortDateAdded, true
	case "alphabeticalByName", "alphabeticalByArtist", "highest", "":
		q.Sort = catalog.SortName
	case "starred":
		fav := true
		q.Favorite = &fav
	case "byYear":
		from, to := int32(c.int("fromYear", 0)), int32(c.int("toYear", 9999))
		q.Desc = from > to
		q.YearFrom, q.YearTo = &from, &to
		if q.Desc {
			q.YearFrom, q.YearTo = &to, &from
		}
		q.Sort = catalog.SortYear
	case "byGenre":
		if q.Genre = c.str("genre"); q.Genre == "" {
			c.fail(codeMissing, "Required parameter is missing: genre")
			return false
		}
		q.Sort = catalog.SortName
	default:
		c.fail(codeMissing, "Unknown list type: "+kind)
		return false
	}
	return true
}

func (a *api) randomSongs(c *call) {
	q := c.scoped(media.Track)
	q.Sort, q.Limit, q.Genre = catalog.SortRandom, c.listSize("size", 10), c.str("genre")
	if y := c.int("fromYear", 0); y > 0 {
		from := int32(y)
		q.YearFrom = &from
	}
	if y := c.int("toYear", 0); y > 0 {
		to := int32(y)
		q.YearTo = &to
	}
	a.songList(c, q, func(r *Response, l *SongList) { r.RandomSongs = l })
}

func (a *api) songsByGenre(c *call) {
	q := c.scoped(media.Track)
	q.Genre, q.Limit, q.Offset = c.str("genre"), c.listSize("count", 10), max(c.int("offset", 0), 0)
	if q.Genre == "" {
		c.fail(codeMissing, "Required parameter is missing: genre")
		return
	}
	a.songList(c, q, func(r *Response, l *SongList) { r.SongsByGenre = l })
}

func (a *api) songList(c *call, q catalog.Query, set func(*Response, *SongList)) {
	pg, err := a.Catalog.Items(c.r.Context(), q)
	if c.check(err) {
		return
	}
	v, err := c.viewOf(c.r.Context(), pg.Items, pg)
	if c.check(err) {
		return
	}
	out := &SongList{Song: v.songs(pg.Items)}
	c.wrap(func(r *Response) { set(r, out) })
}

// search runs one name search per kind. Clients send an empty or quoted-empty
// query to walk the whole library, which this serves in pages.
func (a *api) search(c *call) {
	text := strings.Trim(strings.TrimSpace(c.str("query")), `"*`)
	out := &SearchResult{}
	var all []catalog.Item
	pages := map[media.ItemKind]catalog.Page{}
	for _, k := range []struct {
		kind  media.ItemKind
		count string
		off   string
	}{{media.Artist, "artistCount", "artistOffset"}, {media.Album, "albumCount", "albumOffset"}, {media.Track, "songCount", "songOffset"}} {
		q := c.scoped(k.kind)
		q.Search, q.Limit, q.Offset = text, c.listSize(k.count, 20), max(c.int(k.off, 0), 0)
		pg, err := a.Catalog.Items(c.r.Context(), q)
		if c.check(err) {
			return
		}
		pages[k.kind] = pg
		all = append(all, pg.Items...)
	}
	v, err := c.viewOf(c.r.Context(), all, catalog.Page{ChildCount: mergeCounts(pages)})
	if c.check(err) {
		return
	}
	out.Artist, out.Album, out.Song = v.artists(pages[media.Artist].Items), v.albums(pages[media.Album].Items), v.songs(pages[media.Track].Items)
	c.wrap(func(r *Response) { r.SearchResult3 = out })
}

func mergeCounts(pages map[media.ItemKind]catalog.Page) map[uuid.UUID]int64 {
	var out map[uuid.UUID]int64
	for _, pg := range pages {
		out = merge(out, pg.ChildCount)
	}
	return out
}

// starred is getStarred2: what the caller marked as favorite.
func (a *api) starred(c *call) {
	fav := true
	out := &Starred{}
	var all []catalog.Item
	pages := map[media.ItemKind]catalog.Page{}
	for _, k := range []media.ItemKind{media.Artist, media.Album, media.Track} {
		q := c.scoped(k)
		q.Favorite = &fav
		pg, err := a.every(c.r.Context(), q)
		if c.check(err) {
			return
		}
		pages[k] = pg
		all = append(all, pg.Items...)
	}
	v, err := c.viewOf(c.r.Context(), all, catalog.Page{ChildCount: mergeCounts(pages)})
	if c.check(err) {
		return
	}
	out.Artist, out.Album, out.Song = v.artists(pages[media.Artist].Items), v.albums(pages[media.Album].Items), v.songs(pages[media.Track].Items)
	c.wrap(func(r *Response) { r.Starred2 = out })
}
