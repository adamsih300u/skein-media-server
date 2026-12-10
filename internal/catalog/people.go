package catalog

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Person is one credited person (ADR 0005).
type Person struct {
	ID        uuid.UUID
	Name      string
	BirthYear int
	Bio       string
	BioSource BioSource
	BioLocked bool
	ImageTag  string
	Roles     []string
}

// BioSource says where a bio came from, so a client can credit it.
type BioSource struct{ Name, URL, Licence string }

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
		var year *int32
		err := tx.QueryRow(ctx, `SELECT id, name, birth_year, bio, bio_locked,
			bio_source_name, bio_source_url, bio_licence,
			COALESCE((SELECT floor(extract(epoch FROM updated_at))::text FROM person_images
				WHERE person_id = people.id AND kind = 'primary' AND idx = 0), '')
			FROM people WHERE id = $1`, id).Scan(&p.ID, &p.Name, &year, &p.Bio, &p.BioLocked,
			&p.BioSource.Name, &p.BioSource.URL, &p.BioSource.Licence, &p.ImageTag)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if year != nil {
			p.BirthYear = int(*year)
		}
		p.Roles, err = personRoles(ctx, tx, id)
		return err
	})
	return p, err
}

// personRoles lists what a person is credited as, from credits the caller can
// see and from artist or author items linked to them.
func personRoles(ctx context.Context, tx pgx.Tx, id uuid.UUID) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT role FROM item_credits WHERE person_id = $1
		UNION SELECT kind FROM items WHERE person_id = $1 AND kind IN ('artist', 'author')
		ORDER BY 1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	roles := []string{}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return roles, rows.Err()
}

// SetPersonBio saves an admin's bio and locks it, or clears the lock so the
// lookup job may replace it. Callers check admin rights first.
func (s *Store) SetPersonBio(ctx context.Context, id uuid.UUID, bio *string, unlock bool) error {
	var tag pgconn.CommandTag
	var err error
	switch {
	case bio != nil:
		tag, err = s.pool.Exec(ctx, `UPDATE people SET bio = $2, bio_locked = true,
			bio_source_name = 'Skein admin', bio_source_url = '', bio_licence = '' WHERE id = $1`, id, *bio)
	case unlock:
		tag, err = s.pool.Exec(ctx, `UPDATE people SET bio_locked = false, lookup_state = 'pending' WHERE id = $1`, id)
	default:
		tag, err = s.pool.Exec(ctx, `SELECT 1 FROM people WHERE id = $1`, id)
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
