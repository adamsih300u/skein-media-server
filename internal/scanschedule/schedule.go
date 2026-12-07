// Package scanschedule is the timed scan: how often libraries are re-read,
// stored for the whole server, and the loop that queues the due ones.
package scanschedule

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const (
	valueName = "scan_interval_minutes"
	// DefaultMinutes is a backstop; Sonarr and Radarr hooks bring new files
	// in sooner.
	DefaultMinutes = 360
	minMinutes     = 15
	maxMinutes     = 7 * 24 * 60
	tick           = time.Minute
)

// ErrInvalid marks an interval outside the allowed range.
var ErrInvalid = errors.New("invalid scan interval")

// Store reads and saves the interval.
type Store struct{ q *dbq.Queries }

// New returns a Store over pool.
func New(pool *pgxpool.Pool) *Store { return &Store{q: dbq.New(pool)} }

// Minutes is the saved interval; 0 means timed scans are off.
func (s *Store) Minutes(ctx context.Context) (int, error) {
	raw, err := s.q.GetServerValue(ctx, valueName)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultMinutes, nil
	}
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(raw)
	if err != nil || !valid(n) {
		return DefaultMinutes, nil
	}
	return n, nil
}

// SetMinutes saves the interval.
func (s *Store) SetMinutes(ctx context.Context, n int) error {
	if !valid(n) {
		return fmt.Errorf("%w: use 0 for off, or %d to %d minutes", ErrInvalid, minMinutes, maxMinutes)
	}
	return s.q.SetServerValue(ctx, dbq.SetServerValueParams{Name: valueName, Value: strconv.Itoa(n)})
}

func valid(n int) bool { return n == 0 || (n >= minMinutes && n <= maxMinutes) }

// Run queues due scans every minute until ctx ends.
func (s *Store) Run(ctx context.Context) {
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
func (s *Store) QueueDue(ctx context.Context) error {
	n, err := s.Minutes(ctx)
	if err != nil || n == 0 {
		return err
	}
	queued, err := s.q.EnqueueDueScans(ctx, int32(n))
	if err == nil && queued > 0 {
		slog.Info("timed scan queued", "libraries", queued)
	}
	return err
}
