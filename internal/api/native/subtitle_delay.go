package native

import (
	"context"
	"errors"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/langjobs"
)

// SetSubtitleDelay shows a title's subtitles later or earlier.
func (s *Server) SetSubtitleDelay(ctx context.Context, req apitypes.SetSubtitleDelayRequestObject) (apitypes.SetSubtitleDelayResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetSubtitleDelay403JSONResponse(errBody(adminOnly)), nil
	}
	if _, err := s.Catalog.File(manage(ctx), req.Id); errors.Is(err, catalog.ErrNotFound) {
		return apitypes.SetSubtitleDelay404JSONResponse(errBody("item not found")), nil
	} else if err != nil {
		return nil, err
	}
	err := s.Language.SetDelay(ctx, req.Id, time.Duration(req.Body.DelayMs)*time.Millisecond)
	if errors.Is(err, langjobs.ErrBadDelay) {
		return apitypes.SetSubtitleDelay400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.SetSubtitleDelay204Response{}, nil
}
