package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/convertjobs"
)

const (
	defaultPage = 50
	maxPage     = 500
	badView     = "That view does not exist. Pick Active, Waiting, Failed or Done."
	topNeeds    = "Move to top works on one waiting show or Movies. Open the Waiting view and pick a group."
)

func filterOf(p apitypes.GetConvertQueueParams) convertjobs.Filter {
	f := convertjobs.Filter{View: convertjobs.Active, Limit: defaultPage}
	if p.View != nil {
		f.View = convertjobs.View(*p.View)
	}
	if p.Group != nil {
		f.Group = *p.Group
	}
	if p.Error != nil {
		f.Error = *p.Error
	}
	if p.Limit != nil && *p.Limit > 0 {
		f.Limit = min(*p.Limit, maxPage)
	}
	if p.Offset != nil && *p.Offset > 0 {
		f.Offset = *p.Offset
	}
	return f
}

func bulkBad(msg string) apitypes.BulkConvertQueue400JSONResponse {
	return apitypes.BulkConvertQueue400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(msg))}
}

// BulkConvertQueue retries, removes or moves to top every job in a view or group.
func (s *Server) BulkConvertQueue(ctx context.Context, req apitypes.BulkConvertQueueRequestObject) (apitypes.BulkConvertQueueResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.BulkConvertQueue403JSONResponse(errBody(adminOnly)), nil
	}
	b := req.Body
	f := convertjobs.Filter{View: convertjobs.View(b.View), Group: deref(b.Group), Error: deref(b.Error)}
	var n int64
	var err error
	switch b.Action {
	case apitypes.Retry:
		if f.View != convertjobs.Failed {
			return bulkBad("Only failed jobs retry. Open the Failed view."), nil
		}
		n, err = s.Convert.RetryMany(ctx, f)
	case apitypes.Top:
		if f.View != convertjobs.Waiting || f.Group == "" {
			return bulkBad(topNeeds), nil
		}
		n, err = s.Convert.TopMany(ctx, f.Group)
	default:
		n, err = s.Convert.RemoveMany(ctx, f)
	}
	if errors.Is(err, convertjobs.ErrView) {
		return bulkBad(badView), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.BulkConvertQueue200JSONResponse{Affected: int(n)}, nil
}

// TopConvertJob moves a waiting job ahead of every other waiting job.
func (s *Server) TopConvertJob(ctx context.Context, req apitypes.TopConvertJobRequestObject) (apitypes.TopConvertJobResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.TopConvertJob403JSONResponse(errBody(adminOnly)), nil
	}
	switch err := s.Convert.Top(ctx, req.Id); {
	case errors.Is(err, convertjobs.ErrNotFound):
		return apitypes.TopConvertJob404JSONResponse(errBody("This job no longer exists. Reload the queue.")), nil
	case errors.Is(err, convertjobs.ErrBusy):
		return apitypes.TopConvertJob409JSONResponse(errBody("Only a waiting job moves to the top. Reload the queue.")), nil
	case err != nil:
		return nil, err
	}
	return apitypes.TopConvertJob204Response{}, nil
}
