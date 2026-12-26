package catalog

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// titleKinds are the kinds a genre or a collection can hold.
var titleKinds = []media.ItemKind{media.Movie, media.Series}

// GenreCount is a genre and how many visible titles have it.
type GenreCount struct {
	Name  string
	Count int
}

// CollectionCount is a collection and how many of a list's titles it holds.
type CollectionCount struct {
	ID    uuid.UUID
	Name  string
	Count int
}

// Filters is what can narrow a list of movies and shows (ADR 0093).
type Filters struct {
	Genres      []GenreCount
	Collections []CollectionCount
}

// Filters returns the genres and collections of the movies and shows that q
// selects. A list that is one collection offers no other collections.
func (s *Store) Filters(ctx context.Context, q Query) (Filters, error) {
	q.Kinds = titleKinds
	where, args, _ := q.where()
	var out Filters
	err := s.read(ctx, func(_ *dbq.Queries, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, fmt.Sprintf(`
			SELECT g.genre, count(*)::int FROM item_genres g
			WHERE g.item_id IN (SELECT id FROM items%s)
			GROUP BY g.genre ORDER BY lower(g.genre), g.genre`, where), args...)
		if err != nil {
			return err
		}
		if out.Genres, err = pgx.CollectRows(rows, pgx.RowToStructByPos[GenreCount]); err != nil || q.CollectionID != nil {
			return err
		}
		rows, err = tx.Query(ctx, fmt.Sprintf(`
			SELECT c.id, c.name, count(*)::int FROM collections c
			JOIN (SELECT tags FROM items%s) i ON i.tags @> ARRAY[c.tag]
			GROUP BY c.id, c.name ORDER BY lower(c.name)`, where), args...)
		if err != nil {
			return err
		}
		out.Collections, err = pgx.CollectRows(rows, pgx.RowToStructByPos[CollectionCount])
		return err
	})
	return out, err
}
