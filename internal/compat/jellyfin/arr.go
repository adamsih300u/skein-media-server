package jellyfin

// The "Emby / Jellyfin" connection of Sonarr, Radarr and Lidarr, which signs
// in with a scan key (ADR 0016). The key reads nothing: every list is empty,
// and each of those apps then reports its own folder or asks for a refresh.

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanhook"
)

func (a *api) registerArr(mux *http.ServeMux) {
	// GET /items serves players too, so it falls back to the scan key.
	mux.HandleFunc("GET /items", a.resolve(a.items, a.requireScanKey(noItems), true))
	mux.HandleFunc("GET /system/configuration", a.scanOnly(emptyConfiguration))
	mux.HandleFunc("GET /library/mediafolders", a.scanOnly(noItems))
	mux.HandleFunc("POST /library/media/updated", a.scanOnly(a.mediaUpdated))
	mux.HandleFunc("POST /library/refresh", a.scanOnly(a.refreshLibraries))
}

// scanOnly answers a signed-in user 403 rather than 401, which players take
// to mean their session has ended.
func (a *api) scanOnly(h authed) http.HandlerFunc {
	forbidden := func(w http.ResponseWriter, _ *http.Request, _ auth.Principal) {
		w.WriteHeader(http.StatusForbidden)
	}
	return a.userOr(forbidden, a.requireScanKey(h))
}

func (a *api) requireScanKey(h authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, err := a.Auth.ValidateKey(r.Context(), readClientAuth(r).Token, auth.ScanKey)
		if errors.Is(err, auth.ErrUnauthorized) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if a.fail(w, r, err) {
			return
		}
		h(w, r, p)
	}
}

func noItems(w http.ResponseWriter, _ *http.Request, _ auth.Principal) {
	httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: []BaseItemDto{}})
}

// emptyConfiguration is only the apps' connection test.
func emptyConfiguration(w http.ResponseWriter, _ *http.Request, _ auth.Principal) {
	httpserver.WriteJSON(w, http.StatusOK, struct{}{})
}

type mediaUpdates struct {
	Updates []struct {
		Path string `json:"Path"`
	} `json:"Updates"`
}

// mediaUpdated is POST /Library/Media/Updated: these folders changed.
func (a *api) mediaUpdated(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var body mediaUpdates
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	events := make([]scanhook.Event, len(body.Updates))
	for i, u := range body.Updates {
		events[i] = scanhook.Event{Path: u.Path, Kind: senderKind(r)}
	}
	a.queueScans(w, r, p, events...)
}

// refreshLibraries is POST /Library/Refresh.
func (a *api) refreshLibraries(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	a.queueScans(w, r, p, scanhook.Event{Kind: senderKind(r)})
}

func (a *api) queueScans(w http.ResponseWriter, r *http.Request, p auth.Principal, events ...scanhook.Event) {
	names, err := scanhook.Queue(r.Context(), a.Catalog, p.UserID, events...)
	if a.fail(w, r, err) {
		return
	}
	slog.Info("scan request", "from", r.UserAgent(), "events", events, "libraries", names)
	w.WriteHeader(http.StatusNoContent)
}

// senderKind narrows a scan to what the calling app manages. An unknown
// caller may mean any library.
func senderKind(r *http.Request) media.LibraryKind {
	app, _, _ := strings.Cut(r.UserAgent(), "/")
	switch strings.ToLower(app) {
	case "sonarr":
		return media.Shows
	case "radarr":
		return media.Movies
	case "lidarr":
		return media.Music
	}
	return ""
}
