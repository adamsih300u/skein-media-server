// Package personsrc holds the admin's choice of where photos and bios come from (ADR 0053).
package personsrc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const valueName = "person_sources"

// ErrInvalid marks settings the caller must fix.
var ErrInvalid = errors.New("invalid person sources")

// Source is one place a person's name can be sent to.
type Source string

// The sources. TMDB and fanart.tv start on because Skein already calls them.
const (
	TMDB        Source = "tmdb"
	FanartTV    Source = "fanarttv"
	MusicBrainz Source = "musicbrainz"
	Wikipedia   Source = "wikipedia"
	OpenLibrary Source = "openlibrary"
)

// All lists the sources in the order a client shows them.
var All = []Source{TMDB, FanartTV, MusicBrainz, Wikipedia, OpenLibrary}

// Scope is how many people the lookup job covers.
type Scope string

// The scopes.
const (
	Popular  Scope = "popular" // two or more credits, or in Wrapped
	Everyone Scope = "all"
)

// Settings is what the admin chose.
type Settings struct {
	Enabled map[Source]bool `json:"enabled"`
	Scope   Scope           `json:"scope"`
}

// Defaults turns on the two sources Skein already used.
func Defaults() Settings {
	return Settings{Enabled: map[Source]bool{TMDB: true, FanartTV: true}, Scope: Popular}
}

// On reports whether src may receive a name.
func (s Settings) On(src Source) bool { return s.Enabled[src] }

// Validate rejects an unknown source or scope.
func (s Settings) Validate() error {
	for src := range s.Enabled {
		if !known(src) {
			return fmt.Errorf("unknown source %q", src)
		}
	}
	if s.Scope != Popular && s.Scope != Everyone {
		return fmt.Errorf("scope must be popular or all")
	}
	return nil
}

func known(src Source) bool {
	for _, k := range All {
		if k == src {
			return true
		}
	}
	return false
}

// Store keeps the settings in server_values, shared by every pod.
type Store struct {
	q    *dbq.Queries
	pool *pgxpool.Pool
}

// NewStore returns a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{q: dbq.New(pool), pool: pool} }

// Get returns the saved settings, or the defaults when none are saved.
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

// Pending counts the people still waiting for a lookup.
func (s *Store) Pending(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM people WHERE lookup_state = 'pending'`).Scan(&n)
	return n, err
}
