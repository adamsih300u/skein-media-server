package cluster

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store is the Postgres Directory.
type Store struct{ pool *pgxpool.Pool }

// NewStore returns a Directory backed by pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Report(ctx context.Context, w Worker) error {
	_, err := s.pool.Exec(ctx, `
INSERT INTO transcode_workers (id, url, encoder, active, seen_at) VALUES ($1, $2, $3, $4, now())
ON CONFLICT (id) DO UPDATE SET url = $2, encoder = $3, active = $4, seen_at = now()`,
		w.ID, w.URL, w.Encoder, w.Active)
	return err
}

func (s *Store) Live(ctx context.Context) ([]Worker, error) {
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
SELECT id, url, encoder, active FROM transcode_workers
WHERE seen_at > now() - interval '%d seconds' ORDER BY active, id`, int(LiveFor.Seconds())))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Worker])
}

func (s *Store) Bind(ctx context.Context, session, worker string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM transcode_sessions WHERE created_at < now() - interval '12 hours'`)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO transcode_sessions (id, worker_id) VALUES ($1, $2)
ON CONFLICT (id) DO UPDATE SET worker_id = $2`, session, worker)
	return err
}

func (s *Store) Holder(ctx context.Context, session string) (Worker, bool, error) {
	var w Worker
	err := s.pool.QueryRow(ctx, `
SELECT w.id, w.url, w.encoder, w.active FROM transcode_sessions t
JOIN transcode_workers w ON w.id = t.worker_id WHERE t.id = $1`, session).
		Scan(&w.ID, &w.URL, &w.Encoder, &w.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return Worker{}, false, nil
	}
	return w, err == nil, err
}

// All lists every worker that ever reported, live ones first.
func (s *Store) All(ctx context.Context) ([]Seen, error) {
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
SELECT id, url, encoder, active, seen_at, seen_at > now() - interval '%d seconds'
FROM transcode_workers ORDER BY 6 DESC, id`, int(LiveFor.Seconds())))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Seen
	for rows.Next() {
		var w Seen
		var at time.Time
		if err := rows.Scan(&w.ID, &w.URL, &w.Encoder, &w.Active, &at, &w.Live); err != nil {
			return nil, err
		}
		w.SeenAt = at
		out = append(out, w)
	}
	return out, rows.Err()
}

// Forget removes a worker and the sessions bound to it.
func (s *Store) Forget(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM transcode_workers WHERE id = $1`, id)
	return err
}
