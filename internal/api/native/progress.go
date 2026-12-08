package native

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// ReportProgress records where the caller is in a movie or episode.
func (s *Server) ReportProgress(ctx context.Context, req apitypes.ReportProgressRequestObject) (apitypes.ReportProgressResponseObject, error) {
	if req.Body.PositionMs < 0 { // the generated server doesn't enforce the schema's minimum
		return apitypes.ReportProgress400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody("positionMs must not be negative"))}, nil
	}
	d, ok, err := change(ctx, req.Id, func(ctx context.Context, id uuid.UUID) (catalog.UserData, error) {
		return s.Catalog.ReportProgress(ctx, id, req.Body.PositionMs)
	})
	if !ok || err != nil {
		return apitypes.ReportProgress404JSONResponse(errBody("item not found")), err
	}
	return apitypes.ReportProgress200JSONResponse{UserDataJSONResponse: apitypes.UserDataJSONResponse(*d)}, nil
}

// ResumeItems lists the caller's unfinished movies and episodes.
func (s *Server) ResumeItems(ctx context.Context, req apitypes.ResumeItemsRequestObject) (apitypes.ResumeItemsResponseObject, error) {
	page, err := s.Catalog.Resume(ctx, val(req.Params.Limit))
	if err != nil {
		return nil, err
	}
	out, err := s.itemPage(ctx, page)
	return apitypes.ResumeItems200JSONResponse(out), err
}
