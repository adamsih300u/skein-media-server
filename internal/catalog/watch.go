package catalog

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/budget"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Budget is where the caller stands against their viewing limit. Exempt
// callers (admins) are unlimited. The limit is checked when a title starts;
// what is already playing is never cut off.
func (s *Store) Budget(ctx context.Context, exempt bool) (budget.Status, error) {
	if exempt {
		return budget.Status{}, nil
	}
	var st budget.Status
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		row, err := q.MyBudget(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // no limit set
		}
		if err != nil {
			return err
		}
		lim := budget.Limit{Minutes: int(row.MaxMinutes), Hours: int(row.WindowHours)}
		buckets, err := q.WatchBuckets(ctx, row.WindowHours)
		if err != nil {
			return err
		}
		bs := make([]budget.Bucket, len(buckets))
		for i, b := range buckets {
			bs[i] = budget.Bucket{Minute: b.Minute, Seconds: int(b.Seconds)}
		}
		st = budget.Evaluate(&lim, bs, time.Now())
		return nil
	})
	return st, err
}

// recordWatch credits the time between the caller's previous progress report
// of this title and now, then remembers this report. The first report of a
// session earns nothing; it only sets the mark.
func recordWatch(ctx context.Context, q *dbq.Queries, id uuid.UUID, posMs int64) error {
	now := time.Now()
	prev, err := q.WatchCursor(ctx, id)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if err := q.PruneWatchCursors(ctx); err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		if sec := budget.Credit(prev.At, prev.PositionMs, now, posMs); sec > 0 {
			if err := q.AddWatchSeconds(ctx, dbq.AddWatchSecondsParams{Minute: now.Truncate(time.Minute), Seconds: int32(sec)}); err != nil {
				return err
			}
			if err := q.PruneWatchLog(ctx); err != nil {
				return err
			}
		}
	}
	return q.SaveWatchCursor(ctx, dbq.SaveWatchCursorParams{ItemID: id, At: now, PositionMs: posMs})
}
