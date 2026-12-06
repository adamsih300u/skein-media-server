package native

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/podcast"
)

const (
	msgNoPodcast  = "podcast not found"
	msgNoPodcasts = "podcasts are not enabled for your account"
)

func podcastBody(p podcast.Podcast) apitypes.Podcast {
	return apitypes.Podcast{
		Id: p.ID, Url: p.Url, Title: p.Title, Author: p.Author, Description: p.Description,
		ImageUrl: nonEmpty(p.ImageUrl), Error: nonEmpty(p.Error), FetchedAt: p.FetchedAt,
		KeepLatest: int(p.KeepLatest), Unplayed: p.Unplayed,
	}
}

func episodeBody(e podcast.Episode) apitypes.PodcastEpisode {
	return apitypes.PodcastEpisode{
		Id: e.ID, Title: e.Title, Description: e.Description, PublishedAt: e.PublishedAt,
		DurationMs: e.DurationMs, Downloaded: e.Downloaded, PositionMs: e.PositionMs, Played: e.Played,
	}
}

// nonEmpty is nil for "", so optional text fields are left out of the reply.
func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ListPodcasts lists the podcasts the caller follows.
func (s *Server) ListPodcasts(ctx context.Context, _ apitypes.ListPodcastsRequestObject) (apitypes.ListPodcastsResponseObject, error) {
	list, err := s.Podcasts.Podcasts(ctx)
	if errors.Is(err, podcast.ErrDisabled) {
		return apitypes.ListPodcasts403JSONResponse(errBody(msgNoPodcasts)), nil
	}
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListPodcasts200JSONResponse, len(list))
	for i, p := range list {
		out[i] = podcastBody(p)
	}
	return out, nil
}

// FollowPodcast follows a feed, after fetching it once to check it.
func (s *Server) FollowPodcast(ctx context.Context, req apitypes.FollowPodcastRequestObject) (apitypes.FollowPodcastResponseObject, error) {
	p, err := s.Podcasts.Subscribe(ctx, req.Body.Url, val(req.Body.KeepLatest))
	switch {
	case errors.Is(err, podcast.ErrDisabled):
		return apitypes.FollowPodcast403JSONResponse(errBody(msgNoPodcasts)), nil
	case errors.Is(err, podcast.ErrInvalid):
		return apitypes.FollowPodcast400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.FollowPodcast201JSONResponse(podcastBody(p)), nil
}

// GetPodcast returns one followed podcast.
func (s *Server) GetPodcast(ctx context.Context, req apitypes.GetPodcastRequestObject) (apitypes.GetPodcastResponseObject, error) {
	p, err := s.Podcasts.Podcast(ctx, req.Id)
	switch {
	case errors.Is(err, podcast.ErrDisabled):
		return apitypes.GetPodcast403JSONResponse(errBody(msgNoPodcasts)), nil
	case errors.Is(err, podcast.ErrNotFound):
		return apitypes.GetPodcast404JSONResponse(errBody(msgNoPodcast)), nil
	case err != nil:
		return nil, err
	}
	return apitypes.GetPodcast200JSONResponse(podcastBody(p)), nil
}

// UpdatePodcast changes how many recent episodes the caller keeps.
func (s *Server) UpdatePodcast(ctx context.Context, req apitypes.UpdatePodcastRequestObject) (apitypes.UpdatePodcastResponseObject, error) {
	p, err := s.Podcasts.SetKeep(ctx, req.Id, req.Body.KeepLatest)
	switch {
	case errors.Is(err, podcast.ErrDisabled):
		return apitypes.UpdatePodcast403JSONResponse(errBody(msgNoPodcasts)), nil
	case errors.Is(err, podcast.ErrNotFound):
		return apitypes.UpdatePodcast404JSONResponse(errBody(msgNoPodcast)), nil
	case errors.Is(err, podcast.ErrInvalid):
		return apitypes.UpdatePodcast400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.UpdatePodcast200JSONResponse(podcastBody(p)), nil
}

// UnfollowPodcast stops following a podcast.
func (s *Server) UnfollowPodcast(ctx context.Context, req apitypes.UnfollowPodcastRequestObject) (apitypes.UnfollowPodcastResponseObject, error) {
	err := s.Podcasts.Unsubscribe(ctx, req.Id)
	switch {
	case errors.Is(err, podcast.ErrDisabled):
		return apitypes.UnfollowPodcast403JSONResponse(errBody(msgNoPodcasts)), nil
	case errors.Is(err, podcast.ErrNotFound):
		return apitypes.UnfollowPodcast404JSONResponse(errBody(msgNoPodcast)), nil
	case err != nil:
		return nil, err
	}
	return apitypes.UnfollowPodcast204Response{}, nil
}

// ListPodcastEpisodes lists a followed podcast's episodes, newest first.
func (s *Server) ListPodcastEpisodes(ctx context.Context, req apitypes.ListPodcastEpisodesRequestObject) (apitypes.ListPodcastEpisodesResponseObject, error) {
	list, err := s.Podcasts.Episodes(ctx, req.Id, val(req.Params.Limit), val(req.Params.Offset))
	switch {
	case errors.Is(err, podcast.ErrDisabled):
		return apitypes.ListPodcastEpisodes403JSONResponse(errBody(msgNoPodcasts)), nil
	case errors.Is(err, podcast.ErrNotFound):
		return apitypes.ListPodcastEpisodes404JSONResponse(errBody(msgNoPodcast)), nil
	case err != nil:
		return nil, err
	}
	out := make(apitypes.ListPodcastEpisodes200JSONResponse, len(list))
	for i, e := range list {
		out[i] = episodeBody(e)
	}
	return out, nil
}

// SetPodcastProgress saves the caller's place in an episode.
func (s *Server) SetPodcastProgress(ctx context.Context, req apitypes.SetPodcastProgressRequestObject) (apitypes.SetPodcastProgressResponseObject, error) {
	err := s.Podcasts.SetProgress(ctx, req.Id, req.Body.PositionMs, val(req.Body.Played))
	switch {
	case errors.Is(err, podcast.ErrDisabled):
		return apitypes.SetPodcastProgress403JSONResponse(errBody(msgNoPodcasts)), nil
	case errors.Is(err, podcast.ErrNotFound):
		return apitypes.SetPodcastProgress404JSONResponse(errBody("episode not found")), nil
	case errors.Is(err, podcast.ErrInvalid):
		return apitypes.SetPodcastProgress400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.SetPodcastProgress204Response{}, nil
}

// GetPodcastAudio sends an episode's audio.
func (s *Server) GetPodcastAudio(ctx context.Context, req apitypes.GetPodcastAudioRequestObject) (apitypes.GetPodcastAudioResponseObject, error) {
	return podcastAudio{ctx: ctx, r: requestFrom(ctx), svc: s.Podcasts, id: req.Id}, nil
}

// podcastAudio writes the audio itself, because the service decides between
// a file it has and one it must fetch first.
type podcastAudio struct {
	ctx context.Context
	r   *http.Request
	svc *podcast.Service
	id  uuid.UUID
}

func (v podcastAudio) VisitGetPodcastAudioResponse(w http.ResponseWriter) error {
	err := v.svc.Serve(v.ctx, w, v.r, v.id)
	switch {
	case err == nil:
	case errors.Is(err, podcast.ErrDisabled):
		http.Error(w, msgNoPodcasts, http.StatusForbidden)
	case errors.Is(err, podcast.ErrNotFound):
		http.Error(w, "episode not found", http.StatusNotFound)
	case errors.Is(err, podcast.ErrInvalid):
		http.Error(w, err.Error(), http.StatusBadGateway)
	default:
		return err
	}
	return nil
}
