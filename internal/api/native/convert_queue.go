package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/convertjobs"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

const noProfile = "This profile no longer exists. Reload the list."

func jobOut(j dbq.ListConvertViewRow) apitypes.ConvertJob {
	out := apitypes.ConvertJob{Id: j.ID, ItemId: j.ItemID, ProfileId: j.ProfileID, ProfileName: j.ProfileName,
		State: apitypes.ConvertJobState(j.State), Progress: j.Progress, Name: j.Name, Kind: string(j.Kind),
		SourceSize: j.SourceSize, ResultSize: j.ResultSize,
		Node: strp(j.Node), Error: strp(j.Error), ResultPath: strp(j.ResultPath),
		SeriesName: strp(j.SeriesName), SeasonNumber: intp(j.ParentIndexNumber), EpisodeNumber: intp(j.IndexNumber),
		AirDate: dateOut(j.AirDate)}
	if j.State == "running" {
		out.Stage, out.Encoder = strp(j.Stage), strp(j.Encoder)
		out.StartedAt, out.HeardAt = j.StartedAt, j.HeardAt
		if j.Encoder != "" {
			out.Hardware = &j.Hardware
		}
		out.Quality, out.Score, out.Speed = posInt(j.Quality), posFloat(j.Score), posFloat(j.Speed)
	}
	if j.Attempt > 0 {
		n := int(j.Attempt)
		out.Attempt = &n
	}
	return out
}

func posInt(n int32) *int {
	if n <= 0 {
		return nil
	}
	v := int(n)
	return &v
}

func posFloat(f float64) *float32 {
	if f <= 0 {
		return nil
	}
	v := float32(f)
	return &v
}

// GetConvertJobEvents returns a job's log.
func (s *Server) GetConvertJobEvents(ctx context.Context, req apitypes.GetConvertJobEventsRequestObject) (apitypes.GetConvertJobEventsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetConvertJobEvents403JSONResponse(errBody(adminOnly)), nil
	}
	events, err := s.Convert.Events(ctx, req.Id)
	if errors.Is(err, convertjobs.ErrNotFound) {
		return apitypes.GetConvertJobEvents404JSONResponse(errBody("This job no longer exists. Reload the queue.")), nil
	}
	if err != nil {
		return nil, err
	}
	out := apitypes.GetConvertJobEvents200JSONResponse{Events: make([]apitypes.ConvertEvent, len(events))}
	for i, e := range events {
		out.Events[i] = apitypes.ConvertEvent{Attempt: e.Attempt, At: e.At, Text: e.Text}
	}
	return out, nil
}

// GetConvertQueue lists the queue and what finished jobs saved.
func (s *Server) GetConvertQueue(ctx context.Context, req apitypes.GetConvertQueueRequestObject) (apitypes.GetConvertQueueResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetConvertQueue403JSONResponse(errBody(adminOnly)), nil
	}
	f := filterOf(req.Params)
	page, err := s.Convert.View(ctx, f)
	if errors.Is(err, convertjobs.ErrView) {
		return apitypes.GetConvertQueue400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(badView))}, nil
	}
	if err != nil {
		return nil, err
	}
	counts, saved, err := s.Convert.Counts(ctx)
	if err != nil {
		return nil, err
	}
	paused, err := s.Convert.Paused(ctx)
	if err != nil {
		return nil, err
	}
	out := apitypes.GetConvertQueue200JSONResponse{View: apitypes.ConvertQueueView(f.View), Total: page.Total,
		Jobs: make([]apitypes.ConvertJob, len(page.Jobs)), Groups: make([]apitypes.ConvertGroup, len(page.Groups)),
		Counts: counts, SavedBytes: saved, Paused: paused}
	for i, j := range page.Jobs {
		out.Jobs[i] = jobOut(j)
	}
	for i, g := range page.Groups {
		out.Groups[i] = apitypes.ConvertGroup{Key: g.Key, Label: g.Label, Count: g.Count}
	}
	return out, nil
}

// SetConvertPaused stops or resumes new conversion jobs.
func (s *Server) SetConvertPaused(ctx context.Context, req apitypes.SetConvertPausedRequestObject) (apitypes.SetConvertPausedResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetConvertPaused403JSONResponse(errBody(adminOnly)), nil
	}
	if err := s.Convert.SetPaused(ctx, req.Body.Paused); err != nil {
		return nil, err
	}
	return apitypes.SetConvertPaused200JSONResponse(*req.Body), nil
}

// QueueConversion adds titles to the queue under a profile.
func (s *Server) QueueConversion(ctx context.Context, req apitypes.QueueConversionRequestObject) (apitypes.QueueConversionResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.QueueConversion403JSONResponse(errBody(adminOnly)), nil
	}
	n, skipped, err := s.Convert.Queue(ctx, req.Body.ProfileId, req.Body.ItemIds)
	if errors.Is(err, convertjobs.ErrNotFound) {
		return apitypes.QueueConversion404JSONResponse(errBody(noProfile)), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.QueueConversion200JSONResponse{Queued: int(n), Skipped: int(skipped)}, nil
}

// ClearConvertQueue drops finished jobs from the list.
func (s *Server) ClearConvertQueue(ctx context.Context, _ apitypes.ClearConvertQueueRequestObject) (apitypes.ClearConvertQueueResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ClearConvertQueue403JSONResponse(errBody(adminOnly)), nil
	}
	if err := s.Convert.ClearFinished(ctx); err != nil {
		return nil, err
	}
	return apitypes.ClearConvertQueue204Response{}, nil
}

// RemoveConvertJob deletes a job that is not running.
func (s *Server) RemoveConvertJob(ctx context.Context, req apitypes.RemoveConvertJobRequestObject) (apitypes.RemoveConvertJobResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.RemoveConvertJob403JSONResponse(errBody(adminOnly)), nil
	}
	switch err := s.Convert.Remove(ctx, req.Id); {
	case errors.Is(err, convertjobs.ErrNotFound):
		return apitypes.RemoveConvertJob404JSONResponse(errBody("This job no longer exists. Reload the queue.")), nil
	case errors.Is(err, convertjobs.ErrBusy):
		return apitypes.RemoveConvertJob409JSONResponse(errBody("The job is running. Wait for it to finish.")), nil
	case err != nil:
		return nil, err
	}
	return apitypes.RemoveConvertJob204Response{}, nil
}

// RetryConvertJob queues a failed job again.
func (s *Server) RetryConvertJob(ctx context.Context, req apitypes.RetryConvertJobRequestObject) (apitypes.RetryConvertJobResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.RetryConvertJob403JSONResponse(errBody(adminOnly)), nil
	}
	switch err := s.Convert.Retry(ctx, req.Id); {
	case errors.Is(err, convertjobs.ErrNotFound):
		return apitypes.RetryConvertJob404JSONResponse(errBody("This job no longer exists. Reload the queue.")), nil
	case errors.Is(err, convertjobs.ErrBusy):
		return apitypes.RetryConvertJob409JSONResponse(errBody("Only a failed job can retry, and its title must have no other open job.")), nil
	case err != nil:
		return nil, err
	}
	return apitypes.RetryConvertJob204Response{}, nil
}

// GetConvertAuto returns the profile a show queues new episodes under.
func (s *Server) GetConvertAuto(ctx context.Context, req apitypes.GetConvertAutoRequestObject) (apitypes.GetConvertAutoResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetConvertAuto403JSONResponse(errBody(adminOnly)), nil
	}
	id, err := s.Convert.Auto(ctx, req.SeriesId)
	if errors.Is(err, convertjobs.ErrNotFound) {
		return apitypes.GetConvertAuto404JSONResponse(errBody("This show does not queue new episodes.")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetConvertAuto200JSONResponse{ProfileId: id}, nil
}

// SetConvertAuto turns on auto-queue for a show.
func (s *Server) SetConvertAuto(ctx context.Context, req apitypes.SetConvertAutoRequestObject) (apitypes.SetConvertAutoResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetConvertAuto403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Convert.SetAuto(ctx, req.SeriesId, req.Body.ProfileId)
	if errors.Is(err, convertjobs.ErrNotFound) {
		return apitypes.SetConvertAuto404JSONResponse(errBody(noProfile)), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.SetConvertAuto200JSONResponse(*req.Body), nil
}

// ClearConvertAuto turns auto-queue off for a show.
func (s *Server) ClearConvertAuto(ctx context.Context, req apitypes.ClearConvertAutoRequestObject) (apitypes.ClearConvertAutoResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ClearConvertAuto403JSONResponse(errBody(adminOnly)), nil
	}
	if err := s.Convert.ClearAuto(ctx, req.SeriesId); err != nil {
		return nil, err
	}
	return apitypes.ClearConvertAuto204Response{}, nil
}
