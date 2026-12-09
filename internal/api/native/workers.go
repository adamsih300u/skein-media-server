package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
)

// ListWorkers shows this server's transcoder and the workers that reported (admin).
func (s *Server) ListWorkers(ctx context.Context, _ apitypes.ListWorkersRequestObject) (apitypes.ListWorkersResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ListWorkers403JSONResponse(errBody(adminOnly)), nil
	}
	out := apitypes.WorkerList{Enabled: s.Workers != nil, Workers: []apitypes.Worker{}}
	if m := s.Transcode; m != nil {
		out.Local = &apitypes.LocalWorker{Encoder: m.Encoder(), Active: m.Active()}
	}
	if s.Workers == nil {
		return apitypes.ListWorkers200JSONResponse(out), nil
	}
	seen, err := s.Workers.All(ctx)
	if err != nil {
		return nil, err
	}
	for _, w := range seen {
		out.Workers = append(out.Workers, apitypes.Worker{
			Id: w.ID, Url: w.URL, Encoder: w.Encoder, Active: w.Active, Live: w.Live, SeenAt: w.SeenAt,
		})
	}
	return apitypes.ListWorkers200JSONResponse(out), nil
}

// ForgetWorker removes a worker from the list (admin).
func (s *Server) ForgetWorker(ctx context.Context, req apitypes.ForgetWorkerRequestObject) (apitypes.ForgetWorkerResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ForgetWorker403JSONResponse(errBody(adminOnly)), nil
	}
	if s.Workers == nil {
		return apitypes.ForgetWorker404JSONResponse(errBody("this server has no workers")), nil
	}
	if err := s.Workers.Forget(ctx, req.Id); err != nil {
		return nil, err
	}
	return apitypes.ForgetWorker204Response{}, nil
}
