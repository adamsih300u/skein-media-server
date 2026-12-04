package jellyfin

import (
	"net/http"
	"strings"

	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/version"
)

// Register mounts Jellyfin-compatible routes on mux. Route patterns are
// lowercase; wrap the final handler with CaseInsensitive so clients that
// send /System/Info/Public still match.
func Register(mux *http.ServeMux, info httpserver.ServerInfo) {
	mux.HandleFunc("GET /system/info/public", publicInfo(info))
	mux.HandleFunc("GET /system/ping", ping)
	mux.HandleFunc("POST /system/ping", ping)
}

func publicInfo(info httpserver.ServerInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpserver.WriteJSON(w, http.StatusOK, PublicSystemInfo{
			LocalAddress:           localAddress(r),
			ServerName:             info.Name,
			Version:                version.JellyfinCompat,
			ProductName:            "Jellyfin Server",
			OperatingSystem:        "",
			ID:                     string(info.ID),
			StartupWizardCompleted: true,
		})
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
