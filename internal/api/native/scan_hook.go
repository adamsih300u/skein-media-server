package native

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanhook"
)

// hookDelay lets a burst of imports finish, and a network share show them.
const hookDelay = 30 * time.Second

// ScanHook queues scans for Sonarr, Radarr, Lidarr or a script. It is public
// to the session check because it takes a scan key instead.
func (s *Server) ScanHook(ctx context.Context, req apitypes.ScanHookRequestObject) (apitypes.ScanHookResponseObject, error) {
	owner, err := s.Auth.ValidateKey(ctx, hookKey(requestFrom(ctx)), auth.ScanKey)
	if errors.Is(err, auth.ErrUnauthorized) {
		return apitypes.ScanHook401JSONResponse(errBody("a scan key is required")), nil
	}
	if err != nil {
		return nil, err
	}
	// A scan key may queue any library, whatever its owner has hidden from view.
	ctx = db.WithScope(ctx, db.Scope{UserID: owner.UserID, AllLibraries: true})
	libs, err := s.Catalog.Libraries(ctx)
	if err != nil {
		return nil, err
	}
	all := make([]scanhook.Library, len(libs))
	for i, l := range libs {
		all[i] = scanhook.Library{ID: l.ID, Name: l.Name, Kind: l.Kind, Paths: l.Paths}
	}
	event := hookEvent(req.Body)
	out := apitypes.ScanHook202JSONResponse{Libraries: []string{}}
	for _, l := range scanhook.Plan(event, all) {
		if err := s.Catalog.RequestScan(ctx, l.ID, hookDelay); err != nil {
			return nil, err
		}
		out.Libraries = append(out.Libraries, l.Name)
	}
	slog.Info("scan hook", "event", event.Type, "path", event.Path, "libraries", out.Libraries)
	return out, nil
}

// hookKey reads the key from X-Api-Key or the Basic password, never the URL,
// which proxies log.
func hookKey(r *http.Request) string {
	if r == nil {
		return ""
	}
	if k := r.Header.Get("X-Api-Key"); k != "" {
		return k
	}
	_, password, _ := r.BasicAuth()
	return password
}

func hookEvent(body *apitypes.ScanHook) scanhook.Event {
	var e scanhook.Event
	if body == nil {
		return e
	}
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	e.Type, e.Path = str(body.EventType), str(body.Path)
	switch {
	case body.Series != nil:
		e.Kind, e.Path = media.Shows, str(body.Series.Path)
	case body.Movie != nil:
		e.Kind, e.Path = media.Movies, str(body.Movie.FolderPath)
	case body.Artist != nil:
		e.Kind, e.Path = media.Music, str(body.Artist.Path)
	}
	return e
}
