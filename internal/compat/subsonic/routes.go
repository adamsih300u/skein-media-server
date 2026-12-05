// Package subsonic is the Subsonic and OpenSubsonic adapter for music
// clients. Like every adapter it is a thin layer over the catalog: each
// request is authenticated as a real Skein user and reads inside that user's
// database scope, so a client sees only what the web client would.
package subsonic

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/services"
)

type api struct{ services.Services }

// Register mounts /rest. The handler wrapper lowercases paths, so the table
// is keyed by lowercase method names; ".view" suffixes are ignored.
func Register(mux *http.ServeMux, s services.Services) {
	a := &api{s}
	table := a.table()
	mux.HandleFunc("/rest/{method}", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSuffix(r.PathValue("method"), ".view")
		h, ok := table[name]
		if !ok {
			a.dispatch(w, r, func(c *call) { c.fail(codeGeneric, "Unsupported method: "+name) })
			return
		}
		a.dispatch(w, r, h)
	})
}

func (a *api) table() map[string]handler {
	t := map[string]handler{}
	for _, add := range []func(map[string]handler){a.browseRoutes, a.listRoutes, a.annotateRoutes, a.playlistRoutes, a.radioRoutes, a.mediaRoutes, a.systemRoutes} {
		add(t)
	}
	return t
}

// dispatch reads the parameters, authenticates and runs h.
func (a *api) dispatch(w http.ResponseWriter, r *http.Request, h handler) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	_ = r.ParseForm() // merges the query and a POSTed form
	out := readFormat(r.Form.Get("f"))
	p, err := a.authenticate(r)
	if err != nil {
		code, msg := authFailure(err)
		out.fail(w, code, msg)
		return
	}
	h(&call{api: a, w: w, r: r.WithContext(auth.WithPrincipal(r.Context(), p)), p: p, out: out, v: r.Form})
}

func (a *api) authenticate(r *http.Request) (auth.Principal, error) {
	q := r.Form
	c := auth.SubsonicCreds{
		Name: q.Get("u"), Password: q.Get("p"), Token: q.Get("t"), Salt: q.Get("s"),
		APIKey: q.Get("apiKey"), Client: q.Get("c"), ClientIP: a.Proxies.ClientIP(r),
	}
	if c.APIKey != "" && (c.Name != "" || c.Password != "" || c.Token != "") {
		return auth.Principal{}, errConflict
	}
	if c.APIKey == "" && (c.Name == "" || (c.Password == "" && (c.Token == "" || c.Salt == ""))) {
		return auth.Principal{}, errMissingAuth
	}
	if a.Auth == nil {
		return auth.Principal{}, auth.ErrUnauthorized
	}
	p, err := a.Auth.SubsonicLogin(r.Context(), c)
	if errors.Is(err, auth.ErrInvalidCredentials) && c.APIKey != "" {
		return auth.Principal{}, errBadKey
	}
	return p, err
}

var (
	errConflict    = errors.New("conflict")
	errMissingAuth = errors.New("missing")
	errBadKey      = errors.New("bad key")
)

// authFailure maps an authentication error to a Subsonic code and message.
func authFailure(err error) (int, string) {
	switch {
	case errors.Is(err, errConflict):
		return codeConflict, "Multiple conflicting authentication mechanisms provided"
	case errors.Is(err, errMissingAuth):
		return codeMissing, "Required parameter is missing: u with p, or u with t and s, or apiKey"
	case errors.Is(err, errBadKey):
		return codeBadAPIKey, "Invalid API key"
	case errors.Is(err, auth.ErrInvalidCredentials):
		return codeBadAuth, "Wrong username or password"
	case errors.Is(err, auth.ErrDisabled):
		return codeNotAllowed, "This account is disabled"
	}
	if _, throttled := auth.AsThrottled(err); throttled {
		return codeBadAuth, err.Error()
	}
	slog.Error("subsonic auth", "err", err)
	return codeGeneric, "Internal error"
}
