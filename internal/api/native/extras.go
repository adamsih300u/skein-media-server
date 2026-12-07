package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// ListItemExtras lists a movie's trailers and other bonus videos.
func (s *Server) ListItemExtras(ctx context.Context, req apitypes.ListItemExtrasRequestObject) (apitypes.ListItemExtrasResponseObject, error) {
	list, err := s.Catalog.Extras(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.ListItemExtras404JSONResponse(errBody("item not found")), nil
	}
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListItemExtras200JSONResponse, len(list))
	for i, x := range list {
		out[i] = extraBody(x)
	}
	return out, nil
}

func extraBody(x catalog.Extra) apitypes.Extra {
	return apitypes.Extra{
		Id: x.ID, ParentId: x.ParentID, Kind: apitypes.ExtraKind(x.Kind), Name: x.Name,
		Heading:    x.Kind.Heading(),
		DurationMs: x.DurationMs, Width: intp(x.Width), Height: intp(x.Height),
		Container: x.Container, SizeBytes: x.SizeBytes,
	}
}
