// Package markerjobs queues titles for intro and credit analysis and saves
// what the machines find (ADR 0057). The server owns the queue and Postgres.
// Workers only read files.
package markerjobs

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/markers"
)

// Service reads and changes the marker queue.
type Service struct {
	q *dbq.Queries
	// Engine analyses the files; nil when there is none. Set it before the
	// worker starts.
	Engine markers.Engine
}

// New returns a Service. The engine may be nil.
func New(pool *pgxpool.Pool, engine markers.Engine) *Service {
	return &Service{q: dbq.New(pool), Engine: engine}
}

// Queue drops waiting jobs in libraries with detection off, then adds a job
// for every movie and episode that has none in libraries with it on. A new
// file version of a title whose lead is done takes the lead's marks (ADR 0080).
func (s *Service) Queue(ctx context.Context) (int64, error) {
	if _, err := s.q.DropMarkerJobsOff(ctx); err != nil {
		return 0, err
	}
	n, err := s.q.QueueMarkerJobs(ctx)
	if err != nil {
		return n, err
	}
	if _, err := s.q.InheritMarkers(ctx); err != nil {
		return n, err
	}
	return n, nil
}
