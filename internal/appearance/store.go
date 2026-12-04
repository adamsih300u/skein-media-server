package appearance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const valueName = "appearance"

// ErrInvalid marks settings the caller must fix.
var ErrInvalid = errors.New("invalid appearance")

// Store keeps the settings in server_values, shared by every pod.
type Store struct{ q *dbq.Queries }

// NewStore returns a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{q: dbq.New(pool)} }

// Get returns the saved settings, or the defaults when none are saved or the
// saved theme has since been removed.
func (s *Store) Get(ctx context.Context) (Settings, error) {
	raw, err := s.q.GetServerValue(ctx, valueName)
	if errors.Is(err, pgx.ErrNoRows) {
		return Defaults(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	var out Settings
	if json.Unmarshal([]byte(raw), &out) != nil || out.Validate() != nil {
		return Defaults(), nil
	}
	return out, nil
}

// Set validates and saves the settings.
func (s *Store) Set(ctx context.Context, set Settings) error {
	if err := set.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	raw, err := json.Marshal(set)
	if err != nil {
		return err
	}
	return s.q.SetServerValue(ctx, dbq.SetServerValueParams{Name: valueName, Value: string(raw)})
}
