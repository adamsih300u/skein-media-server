// Package scanschedule is the timed scan: the loop that queues each library
// when its own interval has passed.
package scanschedule

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

const tick = time.Minute

// Scheduler queues due scans.
type Scheduler struct{ q *dbq.Queries }

// New returns a Scheduler over pool.
func New(pool *pgxpool.Pool) *Scheduler { return &Scheduler{q: dbq.New(pool)} }

// Run queues due scans every minute until ctx ends.
func (s *Scheduler) Run(ctx context.Context) {
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		if err := s.QueueDue(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("scan schedule", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// QueueDue queues a scan of every library that is due.
func (s *Scheduler) QueueDue(ctx context.Context) error {
	queued, err := s.q.EnqueueDueScans(ctx, media.DefaultScanMinutes)
	if err == nil && queued > 0 {
		slog.Info("timed scan queued", "libraries", queued)
	}
	return err
}
