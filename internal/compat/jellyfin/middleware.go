package jellyfin

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
)

// authed is a handler that runs only for a signed-in caller.
type authed func(w http.ResponseWriter, r *http.Request, p auth.Principal)

// requireUser resolves the caller from Jellyfin's auth headers and answers
// 401 when there is no valid session. Routes that name a user
// (/Users/{userId}/..., or ?userId=) answer 403 when a non-admin names
// someone else. Data is always read as the caller, whatever the path says.
func (a *api) requireUser(h authed) http.HandlerFunc { return a.userOr(h, unauthorized) }

// syncUser is requireUser for the calls sync tools make, which a server key
// may also use.
func (a *api) syncUser(h authed) http.HandlerFunc { return a.resolve(h, unauthorized, true) }

// userOr is requireUser with a say in what happens to a token that is neither
// a session nor an app key.
func (a *api) userOr(h authed, otherwise http.HandlerFunc) http.HandlerFunc {
	return a.resolve(h, otherwise, false)
}

func (a *api) resolve(h authed, otherwise http.HandlerFunc, serverKeys bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ca := readClientAuth(r)
		if a.Auth == nil || ca.Token == "" {
			unauthorized(w, r)
			return
		}
		p, err := a.Auth.Validate(r.Context(), ca.Token)
		if errors.Is(err, auth.ErrUnauthorized) {
			p, err = a.Auth.ValidateKey(r.Context(), ca.Token, auth.AppKey)
		}
		if errors.Is(err, auth.ErrUnauthorized) && serverKeys {
			p, err = a.serverCaller(r, ca.Token)
		}
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			otherwise(w, r)
			return
		case errors.Is(err, auth.ErrUserNotFound):
			http.NotFound(w, r)
			return
		case errors.Is(err, auth.ErrDisabled):
			w.WriteHeader(http.StatusForbidden)
			return
		case err != nil:
			unauthorized(w, r)
			return
		}
		if other, ok := namedUser(r); ok && other != p.UserID && !p.IsAdmin {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		h(w, r.WithContext(auth.WithPrincipal(r.Context(), p)), p)
	}
}

// serverCaller resolves a server key to the user the request names, or to the
// key's owner when it names nobody.
func (a *api) serverCaller(r *http.Request, token string) (auth.Principal, error) {
	p, err := a.Auth.ValidateKey(r.Context(), token, auth.ServerKey)
	if user, ok := namedUser(r); err == nil && ok {
		return a.Auth.ActAs(r.Context(), p, user)
	}
	return p, err
}

func unauthorized(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }

// namedUser returns the user a request names in its path or query, if any
// valid id is given. Some clients send placeholders; those name nobody.
func namedUser(r *http.Request) (uuid.UUID, bool) {
	raw := r.PathValue("userId")
	if raw == "" {
		raw = readParams(r).str("UserId")
	}
	id, err := parseID(raw)
	return id, err == nil
}

// selfOnly rejects a write that names a user other than the caller, admin
// or not. A server key is already the user it names, and must name one, so a
// forgetful tool can't write to the key owner's history.
func selfOnly(r *http.Request, p auth.Principal) bool {
	other, ok := namedUser(r)
	if !ok {
		return p.KeyScope != auth.ServerKey
	}
	return other == p.UserID
}
