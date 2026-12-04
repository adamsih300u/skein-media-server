package jellyfin

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/media"
)

// extraTypes maps our extra kinds to Jellyfin's ExtraType names.
var extraTypes = map[media.ExtraKind]string{
	media.ExtraTrailer: "Trailer", media.ExtraBehindTheScenes: "BehindTheScenes",
	media.ExtraDeletedScene: "DeletedScene", media.ExtraFeaturette: "Featurette",
	media.ExtraInterview: "Interview", media.ExtraScene: "Scene", media.ExtraShort: "Short",
	media.ExtraClip: "Clip", media.ExtraOther: "Unknown",
}

// extraDto maps an extra. Jellyfin types a local trailer "Trailer" and every
// other bonus video "Video".
func (a *api) extraDto(x catalog.Extra) BaseItemDto {
	id := formatID(x.ID)
	d := BaseItemDto{
		Name: x.Name, ServerID: a.serverID(), ID: id, Type: "Video", ExtraType: extraTypes[x.Kind],
		MediaType: "Video", ParentID: formatID(x.ParentID), Width: x.Width, Height: x.Height,
		DateCreated: x.DateAdded.UTC().Format(time.RFC3339Nano), LocationType: "FileSystem",
		ImageTags: map[string]string{}, BackdropImageTags: []string{}, UserData: UserItemData{Key: id, ItemID: id},
	}
	if x.Kind == media.ExtraTrailer {
		d.Type = "Trailer"
	}
	if x.Container != nil {
		d.Container = *x.Container
	}
	if x.DurationMs != nil {
		t := *x.DurationMs * ticksPerMs
		d.RunTimeTicks = &t
	}
	return d
}

// extrasOf serves LocalTrailers (trailers) and SpecialFeatures (the rest);
// both answer a bare JSON array, as Jellyfin does.
func (a *api) extrasOf(trailers bool) authed {
	return func(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
		id, err := parseID(r.PathValue("itemId"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		list, err := a.Catalog.Extras(r.Context(), id)
		if errors.Is(err, catalog.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if a.fail(w, r, err) {
			return
		}
		out := []BaseItemDto{}
		for _, x := range list {
			if (x.Kind == media.ExtraTrailer) == trailers {
				out = append(out, a.extraDto(x))
			}
		}
		httpserver.WriteJSON(w, http.StatusOK, out)
	}
}

func (a *api) registerExtras(mux *http.ServeMux) {
	trailers, specials := a.requireUser(a.extrasOf(true)), a.requireUser(a.extrasOf(false))
	mux.HandleFunc("GET /items/{itemId}/localtrailers", trailers)
	mux.HandleFunc("GET /users/{userId}/items/{itemId}/localtrailers", trailers)
	mux.HandleFunc("GET /items/{itemId}/specialfeatures", specials)
	mux.HandleFunc("GET /users/{userId}/items/{itemId}/specialfeatures", specials)
}

// withExtraCounts sets the trailer and special-feature counts clients use to
// decide whether to show those sections. Only movies have extras.
func (a *api) withExtraCounts(ctx context.Context, items []catalog.Item, dtos []BaseItemDto) error {
	var ids []uuid.UUID
	for _, it := range items {
		if it.Kind == media.Movie {
			ids = append(ids, it.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	counts, err := a.Catalog.ExtraCounts(ctx, ids)
	if err != nil {
		return err
	}
	for i, it := range items {
		if it.Kind != media.Movie {
			continue
		}
		c := counts[it.ID]
		dtos[i].LocalTrailerCount, dtos[i].SpecialFeatureCount = &c.Trailers, &c.Specials
	}
	return nil
}
