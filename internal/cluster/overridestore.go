package cluster

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Store keeps overrides in Postgres.
type Store struct{ q *dbq.Queries }

// NewStore returns a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{q: dbq.New(pool)} }

func fromRow(r dbq.WorkerSetting) Stored {
	key := uuid.Nil
	if r.KeyID != nil {
		key = *r.KeyID
	}
	return Stored{
		ID: r.WorkerID, Name: r.Name, SeenAt: r.SeenAt, KeyID: key,
		Override: Override{Encoder: r.Encoder, AheadSeconds: int(r.AheadSeconds), MaxSessions: int(r.MaxSessions), BackgroundJobs: int(r.BackgroundJobs), Disabled: r.Disabled},
	}
}

// Touch implements Overrides.
func (s *Store) Touch(ctx context.Context, id, name string, key uuid.UUID) error {
	var link *uuid.UUID // a worker with no known key is stored with none
	if key != uuid.Nil {
		link = &key
	}
	return s.q.TouchWorker(ctx, dbq.TouchWorkerParams{WorkerID: id, Name: name, KeyID: link})
}

// Get implements Overrides.
func (s *Store) Get(ctx context.Context, id string) (Override, error) {
	r, err := s.q.GetWorkerSettings(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Override{}, nil
	}
	return fromRow(r).Override, err
}

// List implements Overrides.
func (s *Store) List(ctx context.Context) ([]Stored, error) {
	rows, err := s.q.ListWorkerSettings(ctx)
	out := make([]Stored, len(rows))
	for i, r := range rows {
		out[i] = fromRow(r)
	}
	return out, err
}

// Save implements Overrides.
func (s *Store) Save(ctx context.Context, id string, o Override) error {
	n, err := s.q.SaveWorkerSettings(ctx, dbq.SaveWorkerSettingsParams{
		WorkerID: id, Encoder: o.Encoder, AheadSeconds: int32(o.AheadSeconds),
		MaxSessions: int32(o.MaxSessions), BackgroundJobs: int32(o.BackgroundJobs), Disabled: o.Disabled,
	})
	if err == nil && n == 0 {
		return ErrUnknownWorker
	}
	return err
}

// Delete implements Overrides.
func (s *Store) Delete(ctx context.Context, id string) error {
	n, err := s.q.DeleteWorkerSettings(ctx, id)
	if err == nil && n == 0 {
		return ErrUnknownWorker
	}
	return err
}
