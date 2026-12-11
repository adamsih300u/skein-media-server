package native

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/version"
)

// Headers a client sends on every call (ADR 0062).
const (
	clientHeader   = "X-Skein-Client"
	apiLevelHeader = "X-Skein-Api-Level"
)

// systemInfoPath stays open, so a refused client can still read the reason.
const systemInfoPath = Prefix + "/system/info"

// requireClientLevel answers 426 when a client sends an API level below the
// server's minimum. A call with no level passes: scripts send none.
func requireClientLevel(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get(apiLevelHeader)
		if raw == "" || r.URL.Path == systemInfoPath {
			next.ServeHTTP(w, r)
			return
		}
		if n, err := strconv.Atoi(raw); err == nil && n < version.MinClientAPILevel {
			httpserver.WriteJSON(w, http.StatusUpgradeRequired, apitypes.Error{Message: fmt.Sprintf(
				"This app is too old for this server. Update the app to use server %s.", version.Version)})
			return
		}
		next.ServeHTTP(w, r)
	})
}
