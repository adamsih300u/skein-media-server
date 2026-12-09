package main

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/api/native"
	"github.com/adamsih300u/skein/internal/cluster"
	"github.com/adamsih300u/skein/internal/compat/jellyfin"
	"github.com/adamsih300u/skein/internal/compat/subsonic"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/roles"
	"github.com/adamsih300u/skein/internal/services"
	"github.com/adamsih300u/skein/internal/webui"
)

// newHandler wires the HTTP surface for the roles this process runs.
func newHandler(svc services.Services) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	if svc.ClusterWorker != nil {
		mux.Handle(cluster.SessionsPath, svc.ClusterWorker)
		mux.Handle(cluster.SessionsPath+"/", svc.ClusterWorker)
	}
	if svc.ClusterRegistry != nil {
		mux.Handle(cluster.WorkersPath, svc.ClusterRegistry)
	}
	if !svc.Info.Roles.Has(roles.API) {
		return mux
	}
	native.Register(mux, svc)
	jellyfin.Register(mux, svc)
	subsonic.Register(mux, svc)
	webui.Register(mux)
	return httpserver.SecurityHeaders(webui.Prefix, jellyfin.CaseInsensitive(mux))
}
