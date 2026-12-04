package jellyfin

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/auth"
)

// authed is a handler that runs only for a signed-in caller.
type authed func(w http.ResponseWriter, r *http.Request, p auth.Principal)

// requireUser resolves the caller from Jellyfin's auth headers and answers
// 401 when there is no valid session.
func (a *api) requireUser(h authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ca := readClientAuth(r)
		if a.Auth == nil || ca.Token == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		p, err := a.Auth.Validate(r.Context(), ca.Token)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		h(w, r.WithContext(auth.WithPrincipal(r.Context(), p)), p)
	}
}
