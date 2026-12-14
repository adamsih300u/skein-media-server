package convertjobs

import (
	"context"
	"log/slog"
	"time"
)

const autoEvery = time.Minute

// WatchAuto queues the new episodes of auto-queue shows until ctx ends.
func (w *Worker) WatchAuto(ctx context.Context) {
	tick := time.NewTicker(autoEvery)
	defer tick.Stop()
	for {
		n, err := w.s.QueueAuto(ctx)
		switch {
		case err != nil && ctx.Err() == nil:
			slog.Warn("convert: auto-queue failed", "err", err)
		case n > 0:
			slog.Info("convert: queued new episodes", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// QueueAuto queues the episodes added to auto-queue shows since their switch
// went on. It returns how many it added.
func (s *Service) QueueAuto(ctx context.Context) (int64, error) {
	return s.q.QueueConvertAuto(ctx)
}
