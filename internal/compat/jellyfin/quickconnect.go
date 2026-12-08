// Quick Connect is Jellyfin's name for sign-in by code. It runs on the same
// auth service as Skein's own endpoints (ADR 0019).
package jellyfin

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/httpserver"
)

// QuickConnectResult is the state of one code request.
type QuickConnectResult struct {
	Authenticated bool      `json:"Authenticated"`
	Secret        string    `json:"Secret"`
	Code          string    `json:"Code"`
	DeviceID      string    `json:"DeviceId"`
	DeviceName    string    `json:"DeviceName"`
	AppName       string    `json:"AppName"`
	AppVersion    string    `json:"AppVersion"`
	DateAdded     time.Time `json:"DateAdded"`
}

func (a *api) registerQuickConnect(mux *http.ServeMux) {
	mux.HandleFunc("GET /quickconnect/enabled", trueJSON)
	mux.HandleFunc("POST /quickconnect/initiate", a.quickConnectInitiate)
	mux.HandleFunc("GET /quickconnect/initiate", a.quickConnectInitiate) // before Jellyfin 10.9
	mux.HandleFunc("GET /quickconnect/connect", a.quickConnectState)
	mux.HandleFunc("POST /users/authenticatewithquickconnect", a.quickConnectSignIn)
	mux.HandleFunc("POST /quickconnect/authorize", a.requireUser(a.quickConnectAuthorize))
}

func (a *api) quickConnectInitiate(w http.ResponseWriter, r *http.Request) {
	dev := readClientAuth(r).Device
	t, err := a.Auth.StartCode(r.Context(), dev, a.Proxies.ClientIP(r))
	switch {
	case errors.Is(err, auth.ErrNeedsDevice):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case errors.Is(err, auth.ErrTooManyCodes):
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	a.writeCodeState(w, r, t.Secret)
}

// quickConnectState is polled by the waiting device.
func (a *api) quickConnectState(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	a.writeCodeState(w, r, firstNonEmpty(q.Get("secret"), q.Get("Secret")))
}

func (a *api) writeCodeState(w http.ResponseWriter, r *http.Request, secret string) {
	c, err := a.Auth.CodeState(r.Context(), secret)
	if errors.Is(err, auth.ErrCodeUnknown) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, QuickConnectResult{
		Authenticated: c.Approved, Secret: secret, Code: c.Code, DeviceID: c.Device.ID,
		DeviceName: c.Device.Name, AppName: c.Device.Client, AppVersion: c.Device.Version, DateAdded: c.RequestedAt,
	})
}

func (a *api) quickConnectSignIn(w http.ResponseWriter, r *http.Request) {
	var body struct{ Secret string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	p, err := a.Auth.ClaimCode(r.Context(), body.Secret)
	switch {
	case errors.Is(err, auth.ErrCodePending), errors.Is(err, auth.ErrCodeUnknown), errors.Is(err, auth.ErrDisabled):
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	a.writeSignedIn(w, p)
}

// quickConnectAuthorize approves a code from a Jellyfin app.
func (a *api) quickConnectAuthorize(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	q := r.URL.Query()
	err := a.Auth.ApproveCode(r.Context(), p, firstNonEmpty(q.Get("code"), q.Get("Code")))
	if _, ok := auth.AsThrottled(err); ok {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	switch {
	case errors.Is(err, auth.ErrCodeUnknown):
		http.NotFound(w, r)
		return
	case errors.Is(err, auth.ErrUnauthorized):
		http.Error(w, "sign in to approve a code", http.StatusForbidden)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	trueJSON(w, r)
}
