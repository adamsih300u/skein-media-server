package main

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/api/native"
	"github.com/adamsih300u/skein/internal/compat/jellyfin"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/roles"
	"github.com/adamsih300u/skein/internal/webui"
)

// newHandler wires the HTTP surface for the roles this process runs.
func newHandler(info httpserver.ServerInfo) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	if !info.Roles.Has(roles.API) {
		return mux
	}
	native.Register(mux, info)
	jellyfin.Register(mux, info)
	webui.Register(mux)
	return jellyfin.CaseInsensitive(mux)
}
