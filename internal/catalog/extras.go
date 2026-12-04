package catalog

import (
	"context"
	"errors"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Extra is a trailer, featurette or other bonus video attached to a movie.
type Extra = dbq.Extra

// ExtraCount is how many extras a movie has, split the way Jellyfin clients
// ask: trailers, and everything else ("special features").
type ExtraCount struct {
	Trailers int64
	Specials int64
}

// Extras lists a movie's extras. A movie the caller can't see is
// ErrNotFound, so extras never reveal a hidden item.
func (s *Store) Extras(ctx context.Context, itemID uuid.UUID) ([]Extra, error) {
	var out []Extra
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if _, err := q.GetItem(ctx, itemID); err != nil {
			return err
		}
		var err error
		out, err = q.ListExtras(ctx, itemID)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	// Trailers first, then the rest in media.ExtraKinds order.
	sort.SliceStable(out, func(i, j int) bool { return out[i].Kind.Rank() < out[j].Kind.Rank() })
	return out, err
}

// Extra returns one extra by id, if the caller can see its library.
func (s *Store) Extra(ctx context.Context, id uuid.UUID) (Extra, error) {
	var x Extra
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		x, err = q.GetExtra(ctx, id)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Extra{}, ErrNotFound
	}
	return x, err
}

// ExtraCounts counts extras for a page of movies in one query.
func (s *Store) ExtraCounts(ctx context.Context, movieIDs []uuid.UUID) (map[uuid.UUID]ExtraCount, error) {
	out := make(map[uuid.UUID]ExtraCount, len(movieIDs))
	if len(movieIDs) == 0 {
		return out, nil
	}
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.CountExtras(ctx, movieIDs)
		for _, r := range rows {
			out[r.ParentID] = ExtraCount{Trailers: r.Trailers, Specials: r.Specials}
		}
		return err
	})
	return out, err
}
