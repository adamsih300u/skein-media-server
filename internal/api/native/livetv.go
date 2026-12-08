package native

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/livetv"
)

const (
	noLiveTV  = "Live TV is not turned on for your account"
	maxLogo   = 2 << 20
	guideBack = 30 * time.Minute // so the programme on now shows from its start
)

// mayWatch reports whether the caller's account has Live TV.
func (s *Server) mayWatch(ctx context.Context) (auth.Principal, bool, error) {
	p, ok := auth.FromContext(ctx)
	if !ok || s.LiveTV == nil {
		return p, false, nil
	}
	allowed, err := s.LiveTV.Allowed(ctx, p.UserID)
	return p, allowed, err
}

// GetLiveGuide lists the channels and what is on them.
func (s *Server) GetLiveGuide(ctx context.Context, req apitypes.GetLiveGuideRequestObject) (apitypes.GetLiveGuideResponseObject, error) {
	_, ok, err := s.mayWatch(ctx)
	if err != nil {
		return nil, err
	}
	if !ok {
		return apitypes.GetLiveGuide403JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(noLiveTV))}, nil
	}
	from := time.Now().Add(-guideBack).Truncate(30 * time.Minute)
	if req.Params.From != nil {
		from = *req.Params.From
	}
	hours := 4
	if req.Params.Hours != nil {
		hours = min(max(*req.Params.Hours, 1), 48)
	}
	to := from.Add(time.Duration(hours) * time.Hour)
	channels, on, err := s.LiveTV.Guide(ctx, from, to)
	if err != nil {
		return nil, err
	}
	out := apitypes.LiveGuide{From: from, To: to, Channels: make([]apitypes.LiveChannel, len(channels))}
	for i, c := range channels {
		out.Channels[i] = apitypes.LiveChannel{
			Id: c.ID, Number: c.Number, Name: c.Name, Group: c.Grouping, HasLogo: c.Logo != "",
			Programs: programBodies(on[c.ID]),
		}
	}
	return apitypes.GetLiveGuide200JSONResponse(out), nil
}

func programBodies(rows []dbq.LiveProgramsBetweenRow) []apitypes.LiveProgram {
	out := make([]apitypes.LiveProgram, len(rows))
	for i, r := range rows {
		out[i] = apitypes.LiveProgram{
			Start: r.Starts, Stop: r.Stops, Title: r.Title, Subtitle: optional(r.Subtitle),
			Description: optional(r.Description), Episode: optional(r.Episode), Rating: optional(r.Rating),
		}
		if len(r.Categories) > 0 {
			c := r.Categories
			out[i].Categories = &c
		}
	}
	return out
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// GetLiveChannelLogo relays a logo, so browsers never call third parties.
// SVG is refused: it can carry script.
func (s *Server) GetLiveChannelLogo(ctx context.Context, req apitypes.GetLiveChannelLogoRequestObject) (apitypes.GetLiveChannelLogoResponseObject, error) {
	if s.LiveTV == nil {
		return apitypes.GetLiveChannelLogo404Response{}, nil
	}
	res, err := s.LiveTV.Logo(ctx, req.Id)
	if err != nil {
		return apitypes.GetLiveChannelLogo404Response{}, nil
	}
	defer res.Body.Close()
	kind := res.Header.Get("Content-Type")
	if !strings.HasPrefix(kind, "image/") || strings.Contains(kind, "svg") {
		return apitypes.GetLiveChannelLogo404Response{}, nil
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxLogo))
	if err != nil {
		return apitypes.GetLiveChannelLogo404Response{}, nil
	}
	return apitypes.GetLiveChannelLogo200ImageResponse{
		Body: strings.NewReader(string(body)), ContentType: kind, ContentLength: int64(len(body)),
	}, nil
}

// liveError names the reasons a channel does not start.
func liveError(err error) (apitypes.PlayLiveChannelResponseObject, error) {
	switch {
	case errors.Is(err, livetv.ErrNotFound):
		return apitypes.PlayLiveChannel404JSONResponse(errBody("no such channel")), nil
	case errors.Is(err, livetv.ErrBusy):
		return apitypes.PlayLiveChannel409JSONResponse(errBody("every tuner is in use; try again when someone stops watching")), nil
	case errors.Is(err, livetv.ErrNoSignal):
		return apitypes.PlayLiveChannel502JSONResponse(errBody(err.Error())), nil
	}
	return nil, err
}
