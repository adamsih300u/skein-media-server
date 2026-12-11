package trickplay

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/media"
)

// Running is a title a machine cuts now.
type Running struct {
	ItemID     uuid.UUID
	Name, Node string
}

// Summary is the admin's view of the queue.
type Summary struct {
	Queued, RunningCount, Done, Failed int64
	StoredBytes                        int64 // sheets held in the derived store
	LowSpace                           bool  // the disk is nearly full, so no title is cut
	Running                            []Running
}

// Summary counts every state and lists the titles being cut.
func (s *Service) Summary(ctx context.Context) (Summary, error) {
	counts, err := s.q.CountTrickplayJobs(ctx)
	if err != nil {
		return Summary{}, err
	}
	out := Summary{LowSpace: !s.store.Roomy()}
	for _, c := range counts {
		switch c.State {
		case "queued":
			out.Queued = c.N
		case "running":
			out.RunningCount = c.N
		case "done":
			out.Done = c.N
			out.StoredBytes = c.TotalBytes
		case "failed":
			out.Failed = c.N
		}
	}
	rows, err := s.q.ListTrickplayRunning(ctx)
	if err != nil {
		return Summary{}, err
	}
	for _, r := range rows {
		n := r.Name
		if r.Kind == media.Episode {
			code := ""
			if r.ParentIndexNumber != nil && r.IndexNumber != nil {
				code = fmt.Sprintf(" S%02dE%02d", *r.ParentIndexNumber, *r.IndexNumber)
			}
			n = r.SeriesName + code + " · " + r.Name
		}
		out.Running = append(out.Running, Running{ItemID: r.ItemID, Name: n, Node: r.Node})
	}
	return out, nil
}
