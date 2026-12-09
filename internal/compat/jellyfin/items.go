package jellyfin

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/userlook"
)

const maxIDs = 100

// userViews lists libraries as CollectionFolders.
func (a *api) userViews(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	libs, err := a.Catalog.Libraries(r.Context())
	if err == nil {
		libs, _, err = userlook.Visible(r.Context(), a.Auth, libs)
	}
	if a.fail(w, r, err) {
		return
	}
	tags, err := a.tiles().Tags(r.Context(), libs)
	if a.fail(w, r, err) {
		return
	}
	out := make([]BaseItemDto, len(libs))
	for i, l := range libs {
		out[i] = a.libraryDto(l, tags[l.ID])
	}
	httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: out, TotalRecordCount: len(out)})
}

// items is GET /Items, the workhorse browse endpoint.
func (a *api) items(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	ps := readParams(r)
	if ids := ps.list("Ids"); len(ids) > 0 {
		a.itemsByID(w, r, ids)
		return
	}
	if asksForRoot(ps) {
		a.userViews(w, r, p)
		return
	}
	if wantsPlaylists(ps) {
		a.playlistList(w, r)
		return
	}
	kinds, ok := kindsFrom(ps.list("IncludeItemTypes"))
	if !ok {
		httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: []BaseItemDto{}})
		return
	}
	q := catalog.Query{Kinds: kinds, Search: ps.str("SearchTerm"), Offset: ps.int("StartIndex", 0), Limit: ps.int("Limit", 100)}
	q.Sort, q.Desc = sortFrom(ps)
	if q.Search != "" && len(ps.list("SortBy")) == 0 {
		q.Sort = "" // a search with no stated order ranks by relevance
	}
	q.Played, q.Favorite = userFilters(ps)
	recursive := ps.bool("Recursive")
	if err := a.scopeToParent(r.Context(), &q, ps.id("ParentId"), recursive); err != nil {
		if errors.Is(err, catalog.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		a.fail(w, r, err)
		return
	}
	musicScope(&q, ps)
	a.writePage(w, r, p, q)
}

// scopeToParent applies ParentId, which may name a library or an item.
func (a *api) scopeToParent(ctx context.Context, q *catalog.Query, parent *uuid.UUID, recursive bool) error {
	if parent == nil {
		q.TopLevel = len(q.Kinds) == 0 && q.Search == ""
		return nil
	}
	if lib, err := a.Catalog.Library(ctx, *parent); err == nil {
		q.LibraryID = &lib.ID
		q.TopLevel = !recursive || len(q.Kinds) == 0
		return nil
	} else if !errors.Is(err, catalog.ErrNotFound) {
		return err
	}
	it, err := a.Catalog.Item(ctx, *parent)
	if err != nil {
		return err
	}
	if recursive && it.Kind == media.Series {
		q.SeriesID = &it.ID
	} else {
		q.ParentID = &it.ID
	}
	if it.Kind != media.Movie && q.Sort == catalog.SortName {
		q.Sort = catalog.SortIndex
	}
	return nil
}

func (a *api) writePage(w http.ResponseWriter, r *http.Request, p auth.Principal, q catalog.Query) {
	countOnly := readParams(r).str("Limit") == "0"
	if countOnly {
		q.Limit = 1
	}
	page, err := a.Catalog.Items(r.Context(), q)
	if a.fail(w, r, err) {
		return
	}
	dtos, err := a.dtos(r.Context(), page.Items, page.ChildCount, page.UserData)
	if a.fail(w, r, err) {
		return
	}
	if slices.ContainsFunc(readParams(r).list("Fields"), func(f string) bool { return strings.EqualFold(f, "MediaSources") }) {
		withSources(page.Items, dtos)
	}
	forSync(r, p, page.Items, dtos)
	if countOnly {
		dtos = []BaseItemDto{}
	}
	httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: dtos, TotalRecordCount: page.Total, StartIndex: q.Offset})
}

// item is GET /Items/{id}; the id may be a library.
func (a *api) item(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id, err := parseID(r.PathValue("itemId"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if lib, err := a.Catalog.Library(r.Context(), id); err == nil {
		libs, err := a.Catalog.Libraries(r.Context()) // for the item count
		if a.fail(w, r, err) {
			return
		}
		for _, l := range libs {
			if l.ID == lib.ID {
				lib = l
			}
		}
		tags, err := a.tiles().Tags(r.Context(), []catalog.Library{lib})
		if a.fail(w, r, err) {
			return
		}
		httpserver.WriteJSON(w, http.StatusOK, a.libraryDto(lib, tags[lib.ID]))
		return
	}
	it, err := a.Catalog.Item(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		if !a.playlistItem(w, r, id) {
			a.extra(w, r, id)
		}
		return
	}
	if a.fail(w, r, err) {
		return
	}
	items := []catalog.Item{it}
	dtos, err := a.dtos(r.Context(), items, nil, nil)
	if a.fail(w, r, err) || a.fail(w, r, a.withMetadata(r.Context(), items, dtos)) {
		return
	}
	withSources(items, dtos)
	forSync(r, p, items, dtos)
	httpserver.WriteJSON(w, http.StatusOK, dtos[0])
}

// extra answers GET /Items/{id} for a trailer or other extra, else 404.
func (a *api) extra(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	x, err := a.Catalog.Extra(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, a.extraDto(x))
}

func (a *api) itemsByID(w http.ResponseWriter, r *http.Request, raw []string) {
	items := make([]catalog.Item, 0, len(raw))
	for _, s := range raw[:min(len(raw), maxIDs)] {
		id, err := parseID(s)
		if err != nil {
			continue
		}
		it, err := a.Catalog.Item(r.Context(), id)
		if err == nil {
			items = append(items, it)
		}
	}
	dtos, err := a.dtos(r.Context(), items, nil, nil)
	if a.fail(w, r, err) || a.fail(w, r, a.withMetadata(r.Context(), items, dtos)) {
		return
	}
	withSources(items, dtos)
	httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: dtos, TotalRecordCount: len(dtos)})
}

// dtos maps items, resolving series and season names in one query. ud is
// the caller's data per item; nil means look it up.
func (a *api) dtos(ctx context.Context, items []catalog.Item, children map[uuid.UUID]int64, ud map[uuid.UUID]catalog.UserData) ([]BaseItemDto, error) {
	var ids []uuid.UUID
	for _, it := range items {
		if it.SeriesID != nil {
			ids = append(ids, *it.SeriesID)
		}
		if it.Kind == media.Episode && it.ParentID != nil {
			ids = append(ids, *it.ParentID)
		}
	}
	names, err := a.Catalog.Names(ctx, ids)
	if err != nil {
		return nil, err
	}
	if ud == nil {
		if ud, err = a.Catalog.UserData(ctx, items); err != nil {
			return nil, err
		}
	}
	var tags map[uuid.UUID]map[media.ImageKind]string
	if a.Art != nil {
		if tags, err = a.Art.Tags(ctx, items); err != nil {
			return nil, err
		}
	}
	out := make([]BaseItemDto, len(items))
	for i, it := range items {
		out[i] = a.itemDto(it, names, children)
		out[i].UserData = userDataDto(it.ID, ud[it.ID])
		applyTags(&out[i], tags[it.ID])
	}
	if err := a.withMusic(ctx, items, out); err != nil {
		return nil, err
	}
	return out, a.withExtraCounts(ctx, items, out)
}

// fail writes a 500 for err and reports whether it did.
func (a *api) fail(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	slog.Error("jellyfin compat", "path", r.URL.Path, "err", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
	return true
}
