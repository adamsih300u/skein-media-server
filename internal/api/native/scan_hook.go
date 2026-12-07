package native

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanhook"
)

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
	event := hookEvent(req.Body)
	names, err := scanhook.Queue(ctx, s.Catalog, owner.UserID, event)
	if err != nil {
		return nil, err
	}
	slog.Info("scan hook", "event", event.Type, "path", event.Path, "libraries", names)
	return apitypes.ScanHook202JSONResponse{Libraries: names}, nil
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
