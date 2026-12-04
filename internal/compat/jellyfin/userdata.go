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
)

// userDataDto maps the caller's data for one item.
func userDataDto(id uuid.UUID, d catalog.UserData) UserItemData {
	s := formatID(id)
	out := UserItemData{
		Key: s, ItemID: s, Played: d.Played, PlayCount: d.PlayCount, IsFavorite: d.IsFavorite,
		PlaybackPositionTicks: d.PositionMs * ticksPerMs, UnplayedItemCount: d.UnplayedCount,
	}
	if d.LastPlayedAt != nil {
		out.LastPlayedDate = d.LastPlayedAt.UTC().Format(time.RFC3339Nano)
	}
	return out
}

type setter func(ctx context.Context, id uuid.UUID) (catalog.UserData, error)

func (a *api) played(v bool) setter {
	return func(ctx context.Context, id uuid.UUID) (catalog.UserData, error) {
		return a.Catalog.SetPlayed(ctx, id, v)
	}
}

func (a *api) favorite(v bool) setter {
	return func(ctx context.Context, id uuid.UUID) (catalog.UserData, error) {
		return a.Catalog.SetFavorite(ctx, id, v)
	}
}

// setUserData serves PlayedItems and FavoriteItems (POST sets, DELETE
// clears) in both the /Users/{userId}/... and the 10.9+ /User... forms.
// It answers with the item's UserItemDataDto.
func (a *api) setUserData(set, clear setter) authed {
	return func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		if !selfOnly(r, p) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		id, err := parseID(r.PathValue("itemId"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		fn := set
		if r.Method == http.MethodDelete {
			fn = clear
		}
		d, err := fn(r.Context(), id)
		if errors.Is(err, catalog.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if a.fail(w, r, err) {
			return
		}
		httpserver.WriteJSON(w, http.StatusOK, userDataDto(id, d))
	}
}

// registerUserData mounts the watch-state and favorite routes.
func (a *api) registerUserData(mux *http.ServeMux) {
	played := a.requireUser(a.setUserData(a.played(true), a.played(false)))
	fav := a.requireUser(a.setUserData(a.favorite(true), a.favorite(false)))
	for _, m := range []string{"POST", "DELETE"} {
		mux.HandleFunc(m+" /users/{userId}/playeditems/{itemId}", played)
		mux.HandleFunc(m+" /userplayeditems/{itemId}", played)
		mux.HandleFunc(m+" /users/{userId}/favoriteitems/{itemId}", fav)
		mux.HandleFunc(m+" /userfavoriteitems/{itemId}", fav)
	}
}
