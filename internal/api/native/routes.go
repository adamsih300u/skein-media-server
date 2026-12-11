// Package native serves Skein's own API under /api/v1. Request and response
// types and the handler interface are generated from api/openapi/skein.yaml
// (internal/apitypes), so a handler that drifts from the spec won't compile.
package native

import (
	"log/slog"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/services"
)

// Prefix is where the native API is mounted.
const Prefix = "/api/v1"

// Server implements the generated strict server interface.
type Server struct{ services.Services }

var _ apitypes.StrictServerInterface = (*Server)(nil)

// Register mounts the native API on mux.
func Register(mux *http.ServeMux, deps services.Services) {
	strict := apitypes.NewStrictHandlerWithOptions(&Server{deps},
		[]apitypes.StrictMiddlewareFunc{requireAuth, requireWorkerKey(deps.Auth, deps.ScanStore), keepRequest},
		apitypes.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  badRequest,
			ResponseErrorHandlerFunc: serverError,
		})
	apitypes.HandlerWithOptions(strict, apitypes.StdHTTPServerOptions{
		BaseURL:          Prefix,
		BaseRouter:       mux,
		Middlewares:      []apitypes.MiddlewareFunc{requireClientLevel, bearer(deps.Auth), strictOptions},
		ErrorHandlerFunc: badRequest,
	})
}

func badRequest(w http.ResponseWriter, _ *http.Request, err error) {
	httpserver.WriteJSON(w, http.StatusBadRequest, apitypes.Error{Message: err.Error()})
}

func serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("native api", "path", r.URL.Path, "err", err)
	httpserver.WriteJSON(w, http.StatusInternalServerError, apitypes.Error{Message: "internal error"})
}
