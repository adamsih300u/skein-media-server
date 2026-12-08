package native

import (
	"context"
	"errors"
	"strings"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/livetv"
)

func (s *Server) liveAdmin(ctx context.Context) bool { return isAdmin(ctx) && s.LiveTV != nil }

func forbiddenBody() apitypes.ErrorJSONResponse {
	return apitypes.ErrorJSONResponse(errBody(adminOnly))
}

// ListLiveFeeds lists tuners, playlists and guides (admin).
func (s *Server) ListLiveFeeds(ctx context.Context, _ apitypes.ListLiveFeedsRequestObject) (apitypes.ListLiveFeedsResponseObject, error) {
	if !s.liveAdmin(ctx) {
		return apitypes.ListLiveFeeds403JSONResponse{ErrorJSONResponse: forbiddenBody()}, nil
	}
	rows, err := s.LiveTV.Feeds(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListLiveFeeds200JSONResponse, len(rows))
	for i, f := range rows {
		out[i] = apitypes.LiveFeed{Id: f.ID, Kind: apitypes.LiveFeedKind(f.Kind), Name: f.Name, Url: f.Url,
			Tuners: int(f.Tuners), Error: f.Error, RefreshedAt: f.Refreshed, Channels: int(f.Channels), Programs: int(f.Programs)}
	}
	return out, nil
}

func feedInput(b *apitypes.LiveFeedInput) livetv.FeedInput {
	return livetv.FeedInput{Kind: string(b.Kind), Name: b.Name, URL: b.Url, Tuners: val(b.Tuners)}
}

// CreateLiveFeed adds a tuner, playlist or guide (admin).
func (s *Server) CreateLiveFeed(ctx context.Context, req apitypes.CreateLiveFeedRequestObject) (apitypes.CreateLiveFeedResponseObject, error) {
	if !s.liveAdmin(ctx) {
		return apitypes.CreateLiveFeed403JSONResponse(errBody(adminOnly)), nil
	}
	f, err := s.LiveTV.CreateFeed(ctx, feedInput(req.Body))
	if errors.Is(err, livetv.ErrInvalid) {
		return apitypes.CreateLiveFeed400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.CreateLiveFeed201JSONResponse{Id: f.ID, Kind: apitypes.LiveFeedKind(f.Kind), Name: f.Name, Url: f.Url, Tuners: int(f.Tuners)}, nil
}

// UpdateLiveFeed changes a feed and reads it again (admin).
func (s *Server) UpdateLiveFeed(ctx context.Context, req apitypes.UpdateLiveFeedRequestObject) (apitypes.UpdateLiveFeedResponseObject, error) {
	if !s.liveAdmin(ctx) {
		return apitypes.UpdateLiveFeed403JSONResponse(errBody(adminOnly)), nil
	}
	switch err := s.LiveTV.UpdateFeed(ctx, req.Id, feedInput(req.Body)); {
	case errors.Is(err, livetv.ErrInvalid):
		return apitypes.UpdateLiveFeed400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, livetv.ErrNotFound):
		return apitypes.UpdateLiveFeed404JSONResponse(errBody("no such feed")), nil
	case err != nil:
		return nil, err
	}
	return apitypes.UpdateLiveFeed204Response{}, nil
}

// DeleteLiveFeed removes a feed (admin).
func (s *Server) DeleteLiveFeed(ctx context.Context, req apitypes.DeleteLiveFeedRequestObject) (apitypes.DeleteLiveFeedResponseObject, error) {
	if !s.liveAdmin(ctx) {
		return apitypes.DeleteLiveFeed403JSONResponse{ErrorJSONResponse: forbiddenBody()}, nil
	}
	err := s.LiveTV.DeleteFeed(ctx, req.Id)
	if errors.Is(err, livetv.ErrNotFound) {
		return apitypes.DeleteLiveFeed404JSONResponse(errBody("no such feed")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.DeleteLiveFeed204Response{}, nil
}

// RefreshLiveFeeds reads everything again (admin).
func (s *Server) RefreshLiveFeeds(ctx context.Context, _ apitypes.RefreshLiveFeedsRequestObject) (apitypes.RefreshLiveFeedsResponseObject, error) {
	if !s.liveAdmin(ctx) {
		return apitypes.RefreshLiveFeeds403JSONResponse{ErrorJSONResponse: forbiddenBody()}, nil
	}
	if err := s.LiveTV.RefreshAll(ctx); err != nil {
		return nil, err
	}
	return apitypes.RefreshLiveFeeds202Response{}, nil
}

// ListLiveChannels is the admin's view of the lineup.
func (s *Server) ListLiveChannels(ctx context.Context, _ apitypes.ListLiveChannelsRequestObject) (apitypes.ListLiveChannelsResponseObject, error) {
	if !s.liveAdmin(ctx) {
		return apitypes.ListLiveChannels403JSONResponse{ErrorJSONResponse: forbiddenBody()}, nil
	}
	channels, guide, err := s.LiveTV.Lineup(ctx)
	if err != nil {
		return nil, err
	}
	out := apitypes.LiveLineup{
		Channels:      make([]apitypes.LiveLineupChannel, len(channels)),
		GuideChannels: make([]apitypes.LiveGuideChannel, len(guide)),
	}
	for i, c := range channels {
		out.Channels[i] = apitypes.LiveLineupChannel{Id: c.ID, FeedName: c.FeedName, Number: c.Number, Name: c.Name,
			Hidden: c.Hidden, GuideFixed: c.GuideFixed, GuideId: optional(livetv.GuideRef(c.GuideFeed, c.GuideKey))}
	}
	for i, g := range guide {
		out.GuideChannels[i] = guideChannelBody(g)
	}
	return apitypes.ListLiveChannels200JSONResponse(out), nil
}

func guideChannelBody(g dbq.LiveGuideChannel) apitypes.LiveGuideChannel {
	name := strings.Join(g.Names, " / ")
	if name == "" {
		name = g.Key
	}
	return apitypes.LiveGuideChannel{Id: livetv.GuideRef(&g.FeedID, g.Key), Name: name}
}

// UpdateLiveChannel hides a channel or picks its guide listing (admin).
func (s *Server) UpdateLiveChannel(ctx context.Context, req apitypes.UpdateLiveChannelRequestObject) (apitypes.UpdateLiveChannelResponseObject, error) {
	if !s.liveAdmin(ctx) {
		return apitypes.UpdateLiveChannel403JSONResponse{ErrorJSONResponse: forbiddenBody()}, nil
	}
	b := req.Body
	err := s.LiveTV.UpdateChannel(ctx, req.Id, livetv.ChannelPatch{Hidden: b.Hidden, Guide: b.GuideId, GuideAuto: val(b.GuideAuto)})
	if errors.Is(err, livetv.ErrNotFound) {
		return apitypes.UpdateLiveChannel404JSONResponse(errBody("not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.UpdateLiveChannel204Response{}, nil
}
