package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/scanschedule"
)

// GetScanSettings returns the timed scan interval (admin).
func (s *Server) GetScanSettings(ctx context.Context, _ apitypes.GetScanSettingsRequestObject) (apitypes.GetScanSettingsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetScanSettings403JSONResponse(errBody(adminOnly)), nil
	}
	n, err := s.ScanSchedule.Minutes(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetScanSettings200JSONResponse{IntervalMinutes: n}, nil
}

// SetScanSettings saves it (admin).
func (s *Server) SetScanSettings(ctx context.Context, req apitypes.SetScanSettingsRequestObject) (apitypes.SetScanSettingsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetScanSettings403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.ScanSchedule.SetMinutes(ctx, req.Body.IntervalMinutes)
	if errors.Is(err, scanschedule.ErrInvalid) {
		return apitypes.SetScanSettings400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.SetScanSettings200JSONResponse{IntervalMinutes: req.Body.IntervalMinutes}, nil
}
