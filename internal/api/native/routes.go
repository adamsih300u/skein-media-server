// Package native serves Skein's own API under /api/v1. Response types come
// from internal/apitypes, generated from api/openapi/skein.yaml.
package native

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/version"
)

// Prefix is where the native API is mounted.
const Prefix = "/api/v1"

// Register mounts the native API on mux.
func Register(mux *http.ServeMux, info httpserver.ServerInfo) {
	mux.HandleFunc("GET "+Prefix+"/system/info", systemInfo(info))
}

func systemInfo(info httpserver.ServerInfo) http.HandlerFunc {
	roles := make([]apitypes.Role, 0, len(info.Roles.Strings()))
	for _, r := range info.Roles.Strings() {
		roles = append(roles, apitypes.Role(r))
	}
	body := apitypes.SystemInfo{
		Id:             string(info.ID),
		Name:           info.Name,
		Product:        version.ProductName,
		Version:        version.Version,
		JellyfinCompat: version.JellyfinCompat,
		Roles:          roles,
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteJSON(w, http.StatusOK, body)
	}
}
