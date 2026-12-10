package native

import (
	"context"
	"net/http"
	"strings"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// scannerOps are the operations a worker key serves (ADR 0056). The spec
// marks them `security: []`, so requireWorkerKey guards them instead.
var scannerOps = []string{
	"ScannerClaim", "ScannerHeartbeat", "ScannerFinish", "ScannerLibrary", "ScannerItemStates",
	"ScannerWriteBatch", "ScannerExtraStates", "ScannerWriteExtras", "ScannerRemove", "ScannerMove",
	"ScannerWriteImages", "ScannerNfoStates", "ScannerWriteNfo", "ScannerRefresh", "ScannerOwners",
	"ScannerVideoNames", "ScannerSetNames", "ScannerVideosWithoutPoster", "ScannerAlbumsWithoutCover",
	"ScannerTrackGroups", "ScannerPutCover",
}

func init() {
	for _, op := range scannerOps {
		publicOps[op] = true
	}
}

// requireWorkerKey lets only a worker key reach the scanner operations.
func requireWorkerKey(svc *auth.Service, store scanstore.Store) apitypes.StrictMiddlewareFunc {
	return func(next apitypes.StrictHandlerFunc, op string) apitypes.StrictHandlerFunc {
		if !strings.HasPrefix(op, "Scanner") {
			return next
		}
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
			if store == nil {
				httpserver.WriteJSON(w, http.StatusServiceUnavailable, errBody("This server does not take scans. Start it with the api role."))
				return nil, nil
			}
			token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if _, err := svc.ValidateKey(ctx, token, auth.WorkerKey); err != nil {
				httpserver.WriteJSON(w, http.StatusUnauthorized, errBody("A worker key is required. Make one in Admin > API keys."))
				return nil, nil
			}
			return next(ctx, w, r, req)
		}
	}
}
