package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/cluster"
	"github.com/adamsih300u/skein/internal/tcconfig"
)

const noWorker = "no worker has that ID: it has never connected to this server"

// SetWorkerSettings saves one worker's overrides (admin).
func (s *Server) SetWorkerSettings(ctx context.Context, req apitypes.SetWorkerSettingsRequestObject) (apitypes.SetWorkerSettingsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetWorkerSettings403JSONResponse(errBody(adminOnly)), nil
	}
	o := overrideFrom(req.Body)
	if s.Workers == nil {
		return apitypes.SetWorkerSettings404JSONResponse(errBody(noWorker)), nil
	}
	err := s.Workers.Save(ctx, req.WorkerId, o)
	switch {
	case errors.Is(err, tcconfig.ErrInvalid):
		return apitypes.SetWorkerSettings400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, cluster.ErrUnknownWorker):
		return apitypes.SetWorkerSettings404JSONResponse(errBody(noWorker)), nil
	case err != nil:
		return nil, err
	}
	return apitypes.SetWorkerSettings200JSONResponse(settingsBody(o)), nil
}

func overrideFrom(b *apitypes.WorkerSettings) cluster.Override {
	o := cluster.Override{Disabled: !b.Enabled}
	if b.Encoder != nil {
		o.Encoder = *b.Encoder
	}
	if b.AheadSeconds != nil {
		o.AheadSeconds = *b.AheadSeconds
	}
	if b.MaxSessions != nil {
		o.MaxSessions = *b.MaxSessions
	}
	if b.BackgroundJobs != nil {
		o.BackgroundJobs = *b.BackgroundJobs
	}
	return o
}

// ForgetWorker deletes a disconnected worker's saved name and settings (admin).
func (s *Server) ForgetWorker(ctx context.Context, req apitypes.ForgetWorkerRequestObject) (apitypes.ForgetWorkerResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ForgetWorker403JSONResponse(errBody(adminOnly)), nil
	}
	if s.Workers == nil {
		return apitypes.ForgetWorker404JSONResponse(errBody(noWorker)), nil
	}
	err := s.Workers.Forget(ctx, req.WorkerId)
	switch {
	case errors.Is(err, cluster.ErrOnline):
		return apitypes.ForgetWorker409JSONResponse(errBody("the worker is connected: stop it first, or disable it")), nil
	case errors.Is(err, cluster.ErrUnknownWorker):
		return apitypes.ForgetWorker404JSONResponse(errBody(noWorker)), nil
	case err != nil:
		return nil, err
	}
	return apitypes.ForgetWorker204Response{}, nil
}
