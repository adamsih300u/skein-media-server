package jellyfin

import (
	"net/http"
	"strings"

	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/services"
	"github.com/adamsih300u/skein/internal/version"
)

type api struct{ services.Services }

// Register mounts Jellyfin-compatible routes on mux. Route patterns are
// lowercase; wrap the final handler with CaseInsensitive so clients that
// send /System/Info/Public still match.
func Register(mux *http.ServeMux, s services.Services) {
	a := &api{s}
	mux.HandleFunc("GET /system/info/public", a.publicInfo)
	mux.HandleFunc("GET /system/ping", ping)
	mux.HandleFunc("POST /system/ping", ping)
	mux.HandleFunc("GET /branding/configuration", branding)
	mux.HandleFunc("GET /branding/css", emptyCSS)
	mux.HandleFunc("GET /branding/css.css", emptyCSS)
	mux.HandleFunc("GET /quickconnect/enabled", falseJSON)
	mux.HandleFunc("GET /users/public", publicUsers)
	mux.HandleFunc("POST /users/authenticatebyname", a.authenticateByName)
	// Images are public in Jellyfin too; GET patterns also answer HEAD.
	mux.HandleFunc("GET /items/{itemId}/images/{imageType}", a.image)
	mux.HandleFunc("GET /items/{itemId}/images/{imageType}/{imageIndex}", a.image)

	// Everything below needs a session.
	mux.HandleFunc("GET /system/info", a.requireUser(a.systemInfo))
	mux.HandleFunc("GET /users/me", a.requireUser(a.me))
	mux.HandleFunc("GET /users/{userId}", a.requireUser(a.user))
	mux.HandleFunc("GET /users", a.requireUser(a.users))
	mux.HandleFunc("POST /sessions/logout", a.requireUser(a.logout))
	mux.HandleFunc("POST /sessions/capabilities", a.requireUser(noContent))
	mux.HandleFunc("POST /sessions/capabilities/full", a.requireUser(noContent))
	mux.HandleFunc("GET /displaypreferences/{id}", a.requireUser(displayPreferences))
	mux.HandleFunc("POST /displaypreferences/{id}", a.requireUser(noContent))

	mux.HandleFunc("GET /userviews", a.requireUser(a.userViews))
	mux.HandleFunc("GET /users/{userId}/views", a.requireUser(a.userViews))
	mux.HandleFunc("GET /items", a.requireUser(a.items))
	mux.HandleFunc("GET /users/{userId}/items", a.requireUser(a.items))
	mux.HandleFunc("GET /items/{itemId}", a.requireUser(a.item))
	mux.HandleFunc("GET /users/{userId}/items/{itemId}", a.requireUser(a.item))
	mux.HandleFunc("GET /items/latest", a.requireUser(a.latest))
	mux.HandleFunc("GET /users/{userId}/items/latest", a.requireUser(a.latest))
	mux.HandleFunc("GET /shows/{seriesId}/seasons", a.requireUser(a.seasons))
	mux.HandleFunc("GET /shows/{seriesId}/episodes", a.requireUser(a.episodes))

	a.registerUserData(mux)
	a.registerExtras(mux)

	// Resume and next-up need playback positions (M2); honestly empty until then.
	mux.HandleFunc("GET /shows/nextup", a.requireUser(emptyResult))
	mux.HandleFunc("GET /useritems/resume", a.requireUser(emptyResult))
	mux.HandleFunc("GET /users/{userId}/items/resume", a.requireUser(emptyResult))
}

func (a *api) publicInfo(w http.ResponseWriter, r *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, a.publicInfoBody(r))
}

func (a *api) publicInfoBody(r *http.Request) PublicSystemInfo {
	return PublicSystemInfo{
		LocalAddress: localAddress(r), ServerName: a.Info.Name, Version: version.JellyfinCompat,
		ProductName: "Jellyfin Server", ID: string(a.Info.ID), StartupWizardCompleted: true,
	}
}

func ping(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, "Jellyfin Server")
}

func localAddress(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
