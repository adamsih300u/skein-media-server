package native

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/nowplaying"
	"github.com/adamsih300u/skein/internal/playback"
)

// ReportNowPlaying records what the caller's device is on.
func (s *Server) ReportNowPlaying(ctx context.Context, req apitypes.ReportNowPlayingRequestObject) (apitypes.ReportNowPlayingResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	b := req.Body
	st := nowplaying.State{
		Media: b.Id, Kind: nowplaying.Kind(b.Kind), PositionMs: b.PositionMs,
		DurationMs: val(b.DurationMs), Paused: b.Paused, Client: val(b.Client),
	}
	var err error
	switch st.Kind {
	case nowplaying.Item:
		_, err = s.Catalog.File(ctx, b.Id)
	case nowplaying.Station:
		_, err = s.Catalog.Station(ctx, b.Id)
	case nowplaying.Episode: // an unknown id lists as nothing
	default:
		return apitypes.ReportNowPlaying400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody("unknown kind"))}, nil
	}
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.ReportNowPlaying404JSONResponse(errBody("nothing to play")), nil
	}
	if err != nil {
		return nil, err
	}
	s.NowPlaying.Playing(ctx, p, requestFrom(ctx), st)
	return apitypes.ReportNowPlaying204Response{}, nil
}

// StopNowPlaying forgets what the caller's device was on.
func (s *Server) StopNowPlaying(ctx context.Context, req apitypes.StopNowPlayingRequestObject) (apitypes.StopNowPlayingResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	s.NowPlaying.Stopped(ctx, p, req.Params.Id)
	return apitypes.StopNowPlaying204Response{}, nil
}

// ListNowPlaying shows an admin everything being played.
func (s *Server) ListNowPlaying(ctx context.Context, _ apitypes.ListNowPlayingRequestObject) (apitypes.ListNowPlayingResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ListNowPlaying403JSONResponse(errBody(adminOnly)), nil
	}
	list, err := s.NowPlaying.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListNowPlaying200JSONResponse, len(list))
	for i, a := range list {
		out[i] = apitypes.ActiveStream{
			UserName: a.User, DeviceName: a.Device, Client: a.Client, Away: a.Away, Paused: a.Paused,
			Title: a.Title, Subtitle: a.Subtitle, ArtItemId: a.Art,
			PositionMs: a.PositionMs, DurationMs: a.DurationMs, StartedAt: a.StartedAt,
		}
		if d := a.Delivery; d != nil {
			reasons := d.Reasons
			if reasons == nil {
				reasons = []string{}
			}
			out[i].Delivery = &apitypes.StreamDelivery{
				Mode: apitypes.PlaybackMode(d.Mode), Label: d.Label, Reasons: reasons,
				Video: apitypes.StreamAction(d.Video), Audio: apitypes.StreamAction(d.Audio), Encoder: nonEmpty(d.Encoder), Placement: nonEmpty(d.Where()),
			}
		}
	}
	return out, nil
}

// delivering records how the caller is being sent id, and where the session
// runs.
func (s *Server) delivering(ctx context.Context, id uuid.UUID, plan playback.Plan, where playback.Placement) {
	if p, ok := auth.FromContext(ctx); ok {
		s.NowPlaying.Delivering(ctx, p, id, plan, where)
	}
}

// encoder is the video encoder this process converts with, if it converts.
func (s *Server) encoder() string {
	if s.Transcode == nil {
		return ""
	}
	return s.Transcode.Encoder()
}
