package markerjobs

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const (
	idle       = 15 * time.Second
	beat       = 10 * time.Second
	queueEvery = 5 * time.Minute
	// startDelay lets workers dial in before the first claim, so this server
	// does not read files its workers would have taken.
	startDelay = time.Minute
)

// Worker takes queued titles and analyses them.
type Worker struct{ s *Service }

// NewWorker returns a Worker for the service.
func NewWorker(s *Service) *Worker { return &Worker{s: s} }

// Run claims jobs until ctx ends, in as many loops as there are machines that
// may work at once. Each loop waits while no machine is free, so no job fails
// for that.
func (w *Worker) Run(ctx context.Context, loops int) {
	go w.queue(ctx)
	select {
	case <-ctx.Done():
		return
	case <-time.After(startDelay):
	}
	var wg sync.WaitGroup
	for range max(loops, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				if w.next(ctx) {
					continue
				}
				select {
				case <-ctx.Done():
				case <-time.After(idle):
				}
			}
		}()
	}
	wg.Wait()
}

// queue adds jobs for new titles beside the loops.
func (w *Worker) queue(ctx context.Context) {
	tick := time.NewTicker(queueEvery)
	defer tick.Stop()
	for {
		if n, err := w.s.Queue(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("markers: queueing failed", "err", err)
		} else if n > 0 {
			slog.Info("markers: titles queued", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// next runs one job. It returns false when there was nothing to do, or no
// machine took the file.
func (w *Worker) next(ctx context.Context) bool {
	if w.s.Engine == nil || !w.s.Engine.Ready(ctx) {
		return false
	}
	job, err := w.s.q.ClaimMarkerJob(ctx)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			slog.Warn("markers: claim failed", "err", err)
		}
		return false
	}
	return w.run(ctx, job)
}

// heartbeat shows the job is alive and stops it when it was taken.
func (w *Worker) heartbeat(ctx context.Context, cancel context.CancelFunc, job dbq.ClaimMarkerJobRow) {
	tick := time.NewTicker(beat)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			n, err := w.s.q.BeatMarkerJob(ctx, dbq.BeatMarkerJobParams{ItemID: job.ItemID, Attempt: job.Attempt})
			if err == nil && n == 0 {
				cancel()
			}
		}
	}
}
