package jellyfin

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/media"
)

// maxPlaylistBody bounds a create-playlist body: a name and a list of ids.
const maxPlaylistBody = 1 << 20

// registerMusic mounts the music-only routes.
func (a *api) registerMusic(mux *http.ServeMux) {
	mux.HandleFunc("GET /artists", a.requireUser(a.artists))
	mux.HandleFunc("GET /artists/albumartists", a.requireUser(a.artists))
	mux.HandleFunc("GET /audio/{itemId}/{file}", a.requireUser(a.audioStream))
	mux.HandleFunc("POST /playlists", a.requireUser(a.playlistCreate))
	mux.HandleFunc("GET /playlists/{id}/items", a.requireUser(a.playlistTracks))
	mux.HandleFunc("POST /playlists/{id}/items", a.requireUser(a.playlistAdd))
	mux.HandleFunc("DELETE /playlists/{id}/items", a.requireUser(a.playlistRemove))
	mux.HandleFunc("POST /playlists/{id}/items/{entryId}/move/{index}", a.requireUser(a.playlistMove))
	mix := a.requireUser(a.instantMix)
	for _, kind := range []string{"items", "albums", "artists", "playlists"} {
		mux.HandleFunc("GET /"+kind+"/{itemId}/instantmix", mix)
	}
}

// artists is GET /Artists and /Artists/AlbumArtists. Every artist Skein has
// is an album artist, so both answer alike.
func (a *api) artists(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	ps := readParams(r)
	q := catalog.Query{Kinds: []media.ItemKind{media.Artist}, Search: ps.str("SearchTerm"),
		Offset: ps.int("StartIndex", 0), Limit: ps.int("Limit", 100), LibraryID: ps.id("ParentId")}
	q.Sort, q.Desc = sortFrom(ps)
	q.Played, q.Favorite = userFilters(ps)
	a.writePage(w, r, p, q)
}

func wantsPlaylists(ps params) bool {
	types := ps.list("IncludeItemTypes")
	return len(types) == 1 && strings.EqualFold(types[0], "Playlist")
}

func (a *api) playlistDto(p catalog.Playlist) BaseItemDto {
	id := formatID(p.ID)
	n, ticks := p.TrackCount, p.DurationMs*ticksPerMs
	return BaseItemDto{
		Name: p.Name, ServerID: a.serverID(), ID: id, Type: "Playlist", IsFolder: true, MediaType: "Audio",
		ChildCount: &n, RunTimeTicks: &ticks, Overview: p.Description, LocationType: "FileSystem",
		DateCreated: p.UpdatedAt.UTC().Format("2006-01-02T15:04:05.0000000Z"),
		ImageTags:   map[string]string{}, BackdropImageTags: []string{}, UserData: UserItemData{Key: id, ItemID: id},
	}
}

// playlistList answers /Items?IncludeItemTypes=Playlist.
func (a *api) playlistList(w http.ResponseWriter, r *http.Request) {
	list, err := a.Catalog.Playlists(r.Context())
	if a.fail(w, r, err) {
		return
	}
	out := make([]BaseItemDto, len(list))
	for i, p := range list {
		out[i] = a.playlistDto(p)
	}
	httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: out, TotalRecordCount: len(out)})
}

// playlistItem answers GET /Items/{id} for a playlist, and reports whether
// the id was one the caller can see.
func (a *api) playlistItem(w http.ResponseWriter, r *http.Request, id uuid.UUID) bool {
	v, err := a.Catalog.PlaylistByID(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		return false
	}
	if a.fail(w, r, err) {
		return true
	}
	httpserver.WriteJSON(w, http.StatusOK, a.playlistDto(v.Playlist))
	return true
}

// playlistCreate is POST /Playlists: Name and Ids come in the body or the query.
func (a *api) playlistCreate(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	var body struct {
		Name string
		Ids  []string
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPlaylistBody)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}
	ps := readParams(r)
	if body.Name == "" {
		body.Name = ps.str("Name")
	}
	p, err := a.Catalog.CreatePlaylist(r.Context(), body.Name, "", parseIDs(append(body.Ids, ps.list("Ids")...)))
	if errors.Is(err, catalog.ErrInvalid) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]string{"Id": formatID(p.ID)})
}

// playlistTracks is GET /Playlists/{id}/Items: the tracks the caller can see,
// each with the entry id clients use to remove or move it.
func (a *api) playlistTracks(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	v, err := a.Catalog.PlaylistByID(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	items := make([]catalog.Item, len(v.Tracks))
	for i, t := range v.Tracks {
		items[i] = t.Item
	}
	dtos, err := a.dtos(r.Context(), items, nil, v.UserData)
	if a.fail(w, r, err) {
		return
	}
	withSources(items, dtos)
	for i, t := range v.Tracks {
		dtos[i].PlaylistItemID = formatID(t.EntryID)
	}
	httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: dtos, TotalRecordCount: len(dtos)})
}

// playlistAdd is POST /Playlists/{id}/Items?Ids=...
func (a *api) playlistAdd(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_, err = a.Catalog.AddToPlaylist(r.Context(), id, parseIDs(readParams(r).list("Ids")))
	a.playlistResult(w, r, err)
}

// playlistRemove is DELETE /Playlists/{id}/Items?EntryIds=...
func (a *api) playlistRemove(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	for _, e := range parseIDs(readParams(r).list("EntryIds")) {
		if err = a.Catalog.RemoveFromPlaylist(r.Context(), id, e); err != nil {
			break
		}
	}
	a.playlistResult(w, r, err)
}

// playlistMove is POST /Playlists/{id}/Items/{entryId}/Move/{index}.
func (a *api) playlistMove(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	id, err1 := parseID(r.PathValue("id"))
	entry, err2 := parseID(r.PathValue("entryId"))
	index, _ := strconv.Atoi(r.PathValue("index"))
	if err1 != nil || err2 != nil {
		http.NotFound(w, r)
		return
	}
	v, err := a.Catalog.PlaylistByID(r.Context(), id)
	if err == nil {
		order := make([]uuid.UUID, 0, len(v.Tracks))
		for _, t := range v.Tracks {
			order = append(order, t.EntryID)
		}
		if at := slices.Index(order, entry); at >= 0 {
			order = slices.Delete(order, at, at+1)
			order = slices.Insert(order, min(max(index, 0), len(order)), entry)
			err = a.Catalog.OrderPlaylist(r.Context(), id, order)
		}
	}
	a.playlistResult(w, r, err)
}

// playlistResult maps a playlist change's outcome onto Jellyfin's statuses.
func (a *api) playlistResult(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		http.NotFound(w, r)
	case errors.Is(err, catalog.ErrReadOnly):
		http.Error(w, "this playlist is read-only for you", http.StatusForbidden)
	case errors.Is(err, catalog.ErrInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case !a.fail(w, r, err):
		w.WriteHeader(http.StatusNoContent)
	}
}

func parseIDs(raw []string) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		if id, err := parseID(s); err == nil {
			out = append(out, id)
		}
	}
	return out
}
