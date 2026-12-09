package catalog

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Person is one credited person (ADR 0005).
type Person struct {
	ID   uuid.UUID
	Name string
}

// PersonKey is how people are matched: names compare without case or edge
// spaces, the same rule as the people.name_key column.
func PersonKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// PersonIDs returns the person row for each name the caller can see, keyed by
// PersonKey. A person with no visible credit is left out.
func (s *Store) PersonIDs(ctx context.Context, names []string) (map[string]uuid.UUID, error) {
	out := make(map[string]uuid.UUID, len(names))
	if len(names) == 0 {
		return out, nil
	}
	keys := make([]string, len(names))
	for i, n := range names {
		keys[i] = PersonKey(n)
	}
	err := s.read(ctx, func(_ *dbq.Queries, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT name_key, id FROM people WHERE name_key = ANY($1)`, keys)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var key string
			var id uuid.UUID
			if err := rows.Scan(&key, &id); err != nil {
				return err
			}
			out[key] = id
		}
		return rows.Err()
	})
	return out, err
}

// Person returns one person, or ErrNotFound when none of their titles are visible.
func (s *Store) Person(ctx context.Context, id uuid.UUID) (Person, error) {
	var p Person
	err := s.read(ctx, func(_ *dbq.Queries, tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id, name FROM people WHERE id = $1`, id).Scan(&p.ID, &p.Name)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	})
	return p, err
}
