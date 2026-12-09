package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
)

// ListWorkers shows this server's transcoder and the workers connected now (admin).
func (s *Server) ListWorkers(ctx context.Context, _ apitypes.ListWorkersRequestObject) (apitypes.ListWorkersResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ListWorkers403JSONResponse(errBody(adminOnly)), nil
	}
	out := apitypes.WorkerList{Workers: []apitypes.Worker{}}
	if m := s.Transcode; m != nil {
		out.Local = &apitypes.LocalWorker{Encoder: m.Encoder(), Active: m.Active()}
	}
	if s.Workers != nil {
		for _, w := range s.Workers.All() {
			out.Workers = append(out.Workers, apitypes.Worker{
				Id: w.ID, Encoder: w.Status.Encoder, Active: w.Status.Active, ConnectedAt: w.ConnectedAt,
			})
		}
	}
	return apitypes.ListWorkers200JSONResponse(out), nil
}
