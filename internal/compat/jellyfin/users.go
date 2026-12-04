package jellyfin

import (
	"encoding/json"
	"errors"
	"net/http"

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
	p, err := a.Auth.Login(r.Context(), body.Username, firstNonEmpty(body.Pw, body.Password), dev)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		http.Error(w, "Invalid username or password entered.", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, AuthenticationResult{
		User: a.userDto(p), AccessToken: p.Token, ServerID: a.serverID(),
		SessionInfo: SessionInfo{
			ID: formatID(p.SessionID), UserID: formatID(p.UserID), UserName: p.UserName,
			Client: dev.Client, DeviceID: dev.ID, DeviceName: dev.Name,
			ApplicationVersion: dev.Version, ServerID: a.serverID(), IsActive: true,
		},
	})
}

// me is GET /Users/Me and GET /Users/{id}. Users can only see themselves
// until multi-user management arrives.
func (a *api) me(w http.ResponseWriter, _ *http.Request, p auth.Principal) {
	httpserver.WriteJSON(w, http.StatusOK, a.userDto(p))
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
