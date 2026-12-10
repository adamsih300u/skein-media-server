package native

import (
	"context"
	"errors"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// startHLS starts an ffmpeg session for a remux or transcode plan and
// returns the playlist URL and where the session runs. The session is bound
// to the caller and the item.
func (s *Server) startHLS(ctx context.Context, f catalog.File, plan playback.Plan) (string, playback.Placement, error) {
	p, ok := auth.FromContext(ctx)
	if !ok {
		return "", playback.Placement{}, errors.New("hls: no caller")
	}
	src := transcode.Source{Path: f.Path, Streams: f.Streams, DurationMs: f.DurationMs}
	id, err := s.Sessions.Begin(ctx, transcode.Owner{User: p.UserID.String(), Item: f.ID.String()}, src, plan, float64(f.ResumeMs)/1000)
	if err != nil {
		return "", playback.Placement{}, err
	}
	return hlsURL(f.ID.String(), id, transcode.Playlist), transcode.PlaceOf(s.Sessions, id, s.encoder()), nil
}

func hlsURL(item, session, name string) string {
	return Prefix + "/items/" + item + "/hls/" + session + "/" + name
}

// GetHlsFile serves one file of an HLS session. The catalog read applies
// row-level security, so an item in a hidden library is a 404 here too; the
// session must also be the caller's, for this item.
func (s *Server) GetHlsFile(ctx context.Context, req apitypes.GetHlsFileRequestObject) (apitypes.GetHlsFileResponseObject, error) {
	p, ok := auth.FromContext(ctx)
	if !ok || s.Sessions == nil {
		return apitypes.GetHlsFile404Response{}, nil
	}
	if _, err := s.Catalog.File(ctx, req.Id); errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetHlsFile404Response{}, nil
	} else if err != nil {
		return nil, err
	}
	return hlsFile{
		r: requestFrom(ctx), m: s.Sessions, id: req.Session, name: req.Name,
		o: transcode.Owner{User: p.UserID.String(), Item: req.Id.String()},
	}, nil
}

// hlsFile hands the request to the transcode manager, which owns the
// session checks and the file serving.
type hlsFile struct {
	r    *http.Request
	m    transcode.Engine
	o    transcode.Owner
	id   string
	name string
}

func (v hlsFile) VisitGetHlsFileResponse(w http.ResponseWriter) error {
	v.m.Serve(w, v.r, v.o, v.id, v.name)
	return nil
}
