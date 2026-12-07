package jellyfin

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/media"
)

// latestLimit matches Jellyfin's default for the "Latest" home rows.
const latestLimit = 20

// seasons is GET /Shows/{seriesId}/Seasons.
func (a *api) seasons(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id, err := parseID(r.PathValue("seriesId"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.writePage(w, r, p, catalog.Query{ParentID: &id, Kinds: []media.ItemKind{media.Season}, Sort: catalog.SortIndex})
}

// episodes is GET /Shows/{seriesId}/Episodes, optionally for one SeasonId.
func (a *api) episodes(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id, err := parseID(r.PathValue("seriesId"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ps := readParams(r)
	q := catalog.Query{
		Kinds: []media.ItemKind{media.Episode}, Sort: catalog.SortIndex,
		Offset: ps.int("StartIndex", 0), Limit: ps.int("Limit", catalog.MaxLimit),
	}
	if season := ps.id("SeasonId"); season != nil {
		q.ParentID = season
	} else {
		q.SeriesID = &id
	}
	a.writePage(w, r, p, q)
}

// latest is GET /Items/Latest: a bare array, not a QueryResult. Like
// Jellyfin it groups new episodes by show unless GroupItems=false, and
// hides what the caller has watched unless IsPlayed says otherwise.
func (a *api) latest(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	ps := readParams(r)
	q := catalog.Query{
		LibraryID: ps.id("ParentId"), Sort: catalog.SortDateAdded, Desc: true,
		Kinds: []media.ItemKind{media.Movie, media.Episode}, Limit: ps.int("Limit", latestLimit),
	}
	if kinds, ok := kindsFrom(ps.list("IncludeItemTypes")); ok && len(kinds) > 0 {
		q.Kinds = kinds
	}
	if q.Played, _ = userFilters(ps); q.Played == nil {
		unplayed := false
		q.Played = &unplayed
	}
	grouped := ps.str("GroupItems") == "" || ps.bool("GroupItems")
	var page catalog.Page
	var err error
	if grouped {
		page, err = a.Catalog.Latest(r.Context(), q)
	} else {
		page, err = a.Catalog.Items(r.Context(), q)
	}
	if a.fail(w, r, err) {
		return
	}
	dtos, err := a.dtos(r.Context(), page.Items, page.ChildCount, page.UserData)
	if a.fail(w, r, err) {
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, dtos)
}
