package jellyfin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/httpserver"
)

// authenticateByName is POST /Users/AuthenticateByName.
func (a *api) authenticateByName(w http.ResponseWriter, r *http.Request) {
	var body AuthenticateUserByName
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	dev := readClientAuth(r).Device
	if dev.Client == "" {
		dev.Client = "Jellyfin client"
	}
	p, err := a.Auth.Login(r.Context(), auth.Credentials{
		Name: body.Username, Password: firstNonEmpty(body.Pw, body.Password), Device: dev, ClientIP: a.Proxies.ClientIP(r),
	})
	if wait, ok := auth.AsThrottled(err); ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		http.Error(w, "Invalid username or password entered.", http.StatusUnauthorized)
		return
	case errors.Is(err, auth.ErrDisabled):
		http.Error(w, "This account is disabled.", http.StatusUnauthorized)
		return
	case err != nil:
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	a.writeSignedIn(w, p)
}

// writeSignedIn answers either way of signing in with the new session.
func (a *api) writeSignedIn(w http.ResponseWriter, p auth.Principal) {
	dev := p.Device
	httpserver.WriteJSON(w, http.StatusOK, AuthenticationResult{
		User: a.userDto(p), AccessToken: p.Token, ServerID: a.serverID(),
		SessionInfo: SessionInfo{
			ID: formatID(p.SessionID), UserID: formatID(p.UserID), UserName: p.UserName,
			Client: dev.Client, DeviceID: dev.ID, DeviceName: dev.Name,
			ApplicationVersion: dev.Version, ServerID: a.serverID(), IsActive: true,
		},
	})
}

// me is GET /Users/Me.
func (a *api) me(w http.ResponseWriter, _ *http.Request, p auth.Principal) {
	httpserver.WriteJSON(w, http.StatusOK, a.userDto(p))
}

// user is GET /Users/{id}. The middleware already limits who may name others.
func (a *api) user(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id, ok := namedUser(r)
	if !ok || (id == p.UserID && p.KeyScope != auth.ServerKey) {
		a.me(w, r, p)
		return
	}
	u, err := a.Auth.User(r.Context(), id)
	if errors.Is(err, auth.ErrUserNotFound) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, a.accountDto(u))
}

// users is GET /Users: every account for admins and server keys, only
// yourself otherwise.
func (a *api) users(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	if !p.IsAdmin && p.KeyScope != auth.ServerKey {
		httpserver.WriteJSON(w, http.StatusOK, []UserDto{a.userDto(p)})
		return
	}
	list, err := a.Auth.ListUsers(r.Context())
	if a.fail(w, r, err) {
		return
	}
	out := make([]UserDto, len(list))
	for i, u := range list {
		out[i] = a.accountDto(u)
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}

// publicUsers is GET /Users/Public. Skein never lists accounts before login.
func publicUsers(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, []UserDto{})
}

// logout is POST /Sessions/Logout.
func (a *api) logout(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	_ = a.Auth.Logout(r.Context(), p.Token)
	w.WriteHeader(http.StatusNoContent)
}

// systemInfo is the authenticated GET /System/Info.
func (a *api) systemInfo(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	httpserver.WriteJSON(w, http.StatusOK, SystemInfo{PublicSystemInfo: a.publicInfoBody(r)})
}
