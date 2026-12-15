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

// BulkConvertQueue retries or removes every job in a view or group.
func (s *Server) BulkConvertQueue(ctx context.Context, req apitypes.BulkConvertQueueRequestObject) (apitypes.BulkConvertQueueResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.BulkConvertQueue403JSONResponse(errBody(adminOnly)), nil
	}
	b := req.Body
	f := convertjobs.Filter{View: convertjobs.View(b.View), Group: deref(b.Group), Error: deref(b.Error)}
	var n int64
	var err error
	if b.Action == apitypes.Retry && f.View != convertjobs.Failed {
		return apitypes.BulkConvertQueue400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody("Only failed jobs retry. Open the Failed view."))}, nil
	}
	switch b.Action {
	case apitypes.Retry:
		n, err = s.Convert.RetryMany(ctx, f)
	default:
		n, err = s.Convert.RemoveMany(ctx, f)
	}
	if errors.Is(err, convertjobs.ErrView) {
		return apitypes.BulkConvertQueue400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(badView))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.BulkConvertQueue200JSONResponse{Affected: int(n)}, nil
}
