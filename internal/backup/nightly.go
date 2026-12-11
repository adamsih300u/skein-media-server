package backup

import (
	"context"
	"log/slog"
	"time"
)

// nightlyHour is the local hour of the nightly backup.
const nightlyHour = 3

// nextRun is the next nightlyHour after now.
func nextRun(now time.Time) time.Time {
	t := time.Date(now.Year(), now.Month(), now.Day(), nightlyHour, 0, 0, 0, now.Location())
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

// Run makes a nightly backup every night until ctx ends.
func (s *Service) Run(ctx context.Context) {
	s.Store.cleanScratch()
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(nextRun(time.Now()))):
		}
		if in, err := s.Create(ctx, Nightly); err != nil {
			slog.Error("backup: nightly failed", "err", err)
		} else {
			slog.Info("backup: nightly made", "name", in.Name, "bytes", in.Size)
		}
	}
}
