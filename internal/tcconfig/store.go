package tcconfig

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const valueName = "transcode"

// Store keeps the settings in server_values.
type Store struct {
	q        *dbq.Queries
	defaults Settings
}

// NewStore returns a Store over pool.
func NewStore(pool *pgxpool.Pool, defaults Settings) *Store {
	return &Store{q: dbq.New(pool), defaults: defaults}
}

// Get returns the saved settings, or the defaults when none are saved or the
// saved ones are no longer valid.
func (s *Store) Get(ctx context.Context) (Settings, error) {
	raw, err := s.q.GetServerValue(ctx, valueName)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.defaults, nil
	}
	if err != nil {
		return Settings{}, err
	}
	out := s.defaults
	if json.Unmarshal([]byte(raw), &out) != nil || out.Validate() != nil {
		return s.defaults, nil
	}
	return out, nil
}

// Set validates and saves the settings.
func (s *Store) Set(ctx context.Context, set Settings) error {
	if err := set.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(set)
	if err != nil {
		return err
	}
	return s.q.SetServerValue(ctx, dbq.SetServerValueParams{Name: valueName, Value: string(raw)})
}
