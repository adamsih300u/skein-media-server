package native

import (
	"context"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/httpserver"
)

// publicOps are the operations with `security: []` in the spec. A test
// checks this list against the spec so the two can't drift.
var publicOps = map[string]bool{
	"GetSystemInfo": true,
	"GetAppearance": true, // the sign-in page wears the theme too
	"GetSetupState": true,
	"CompleteSetup": true,
	"Login":         true,
	// A device with no session yet (ADR 0019); the secret guards the claim.
	"StartCodeSignIn":    true,
	"ClaimCodeSignIn":    true,
	"GetLiveChannelLogo": true, // as above
	"GetItemImage":       true, // <img> tags can't send a token; Jellyfin's image endpoint is public too
	"GetPersonImage":     true, // as GetItemImage: person ids are unguessable
	"GetLibraryImage":    true, // a tile tag is the credential; TV posters and <img> tags send no token
	"GetCardImage":       true, // as GetLibraryImage: the card tag is the credential
	"ScanHook":           true, // takes a scan key, checked by the handler
}

// bearer resolves an `Authorization: Bearer` token to a principal when one
// is sent. It never rejects; requireAuth decides per operation.
func bearer(svc *auth.Service) apitypes.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := streamToken(r)
			if ok && svc != nil {
				p, err := svc.Validate(r.Context(), token)
				if err == nil {
					r = r.WithContext(auth.WithPrincipal(r.Context(), p))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// requireAuth rejects non-public operations without a valid session.
func requireAuth(next apitypes.StrictHandlerFunc, op string) apitypes.StrictHandlerFunc {
	if publicOps[op] {
		return next
	}
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
		if _, ok := auth.FromContext(ctx); !ok {
			httpserver.WriteJSON(w, http.StatusUnauthorized, apitypes.Error{Message: "sign in required"})
			return nil, nil
		}
		return next(ctx, w, r, req)
	}
}

// isAdmin reports whether the caller is an admin.
func isAdmin(ctx context.Context) bool {
	p, ok := auth.FromContext(ctx)
	return ok && p.IsAdmin
}

// manage widens an admin's scope to everything for management actions
// (scan, options, library list for the admin screens), so limits on their own
// view never hide what they administer. Non-admins keep their scope.
func manage(ctx context.Context) context.Context {
	if p, ok := auth.FromContext(ctx); ok && p.IsAdmin {
		return db.WithScope(ctx, p.ManageScope())
	}
	return ctx
}

func errBody(msg string) apitypes.Error { return apitypes.Error{Message: msg} }
