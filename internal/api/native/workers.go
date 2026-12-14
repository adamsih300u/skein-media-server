package native

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/cluster"
)

// ListWorkers shows this server's transcoder, the workers connected now and
// the ones seen before (admin).
func (s *Server) ListWorkers(ctx context.Context, _ apitypes.ListWorkersRequestObject) (apitypes.ListWorkersResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ListWorkers403JSONResponse(errBody(adminOnly)), nil
	}
	out := apitypes.WorkerList{Workers: []apitypes.Worker{}}
	if m := s.Transcode; m != nil {
		out.Local = &apitypes.LocalWorker{Encoder: m.Encoder(), Active: m.Active()}
	}
	if s.Workers != nil {
		list, err := s.Workers.List(ctx)
		if err != nil {
			return nil, err
		}
		p, _ := auth.FromContext(ctx)
		keys, err := s.Auth.Keys(ctx, p)
		if err != nil {
			return nil, err
		}
		names := make(map[uuid.UUID]string, len(keys))
		for _, k := range keys {
			names[k.ID] = k.Name
		}
		for _, w := range list {
			b := workerBody(w)
			if name, ok := names[w.KeyID]; ok {
				b.KeyName = &name
			}
			out.Workers = append(out.Workers, b)
		}
	}
	return apitypes.ListWorkers200JSONResponse(out), nil
}

func workerBody(w cluster.Seen) apitypes.Worker {
	out := apitypes.Worker{
		Id: w.ID, Name: w.Name, Online: w.Online, Encoder: w.Status.Encoder, Active: w.Status.Active,
		Arch: w.Status.Arch, Speech: w.Status.Speech, Version: w.Status.Version,
		Settings: settingsBody(w.Override),
	}
	if w.Task != "" {
		t := apitypes.WorkerTask(w.Task)
		out.Task = &t
	}
	if w.Online {
		t := w.ConnectedAt
		out.ConnectedAt = &t
	}
	if !w.SeenAt.IsZero() {
		t := w.SeenAt
		out.LastSeen = &t
	}
	if w.Report != nil {
		r := reportBody(*w.Report)
		out.Report = &r
	}
	return out
}

func settingsBody(o cluster.Override) apitypes.WorkerSettings {
	out := apitypes.WorkerSettings{Enabled: !o.Disabled}
	if o.Encoder != "" {
		out.Encoder = &o.Encoder
	}
	if o.AheadSeconds > 0 {
		out.AheadSeconds = &o.AheadSeconds
	}
	if o.MaxSessions > 0 {
		out.MaxSessions = &o.MaxSessions
	}
	if o.BackgroundJobs > 0 {
		out.BackgroundJobs = &o.BackgroundJobs
	}
	return out
}
