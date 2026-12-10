package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/markers"
)

// GetMarkers returns where the intro and the credits of a title are. The
// catalog read applies row-level security, so a hidden title is a 404 here too.
func (s *Server) GetMarkers(ctx context.Context, req apitypes.GetMarkersRequestObject) (apitypes.GetMarkersResponseObject, error) {
	f, err := s.Catalog.File(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetMarkers404JSONResponse(errBody("no such item")), nil
	}
	if err != nil {
		return nil, err
	}
	if s.Markers == nil || f.Extra {
		return apitypes.GetMarkers200JSONResponse{}, nil
	}
	found, err := s.Markers.ForItem(ctx, f.ID, f.DurationMs)
	if err != nil {
		return nil, err
	}
	return apitypes.GetMarkers200JSONResponse{Intro: markerSpan(found.Intro), Credits: markerSpan(found.Credits)}, nil
}

func markerSpan(s *markers.Span) *apitypes.MarkerSpan {
	if s == nil {
		return nil
	}
	return &apitypes.MarkerSpan{StartMs: s.StartMs, EndMs: s.EndMs}
}

// GetMarkerJobs is the admin's view of the marker queue.
func (s *Server) GetMarkerJobs(ctx context.Context, _ apitypes.GetMarkerJobsRequestObject) (apitypes.GetMarkerJobsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetMarkerJobs403JSONResponse(errBody(adminOnly)), nil
	}
	out := apitypes.GetMarkerJobs200JSONResponse{Jobs: []apitypes.MarkerJob{}}
	if s.Markers == nil {
		return out, nil
	}
	sum, err := s.Markers.Summary(ctx)
	if err != nil {
		return nil, err
	}
	out.Queued, out.Running, out.Done, out.Failed = sum.Queued, sum.Running, sum.Done, sum.Failed
	for _, j := range sum.Jobs {
		out.Jobs = append(out.Jobs, apitypes.MarkerJob{
			ItemId: j.ItemID, Name: j.Name, State: apitypes.MarkerJobState(j.State),
			Step: apitypes.MarkerJobStep(j.Step), Node: j.Node, Error: j.Error,
		})
	}
	return out, nil
}
