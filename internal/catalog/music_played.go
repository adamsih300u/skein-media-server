package catalog

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// PlayedAlbums lists the albums the caller has listened to: the most recent
// first, or with byCount the most played first.
func (s *Store) PlayedAlbums(ctx context.Context, byCount bool, limit, offset int) (Page, error) {
	var page Page
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		ids, err := q.PlayedAlbums(ctx, dbq.PlayedAlbumsParams{ByCount: byCount, PageSize: int32(min(max(limit, 1), MaxLimit)), PageOffset: int32(max(offset, 0))})
		if err != nil {
			return err
		}
		for _, id := range ids {
			it, err := q.GetItem(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) {
				continue // went out of view since the play
			}
			if err != nil {
				return err
			}
			page.Items = append(page.Items, it)
		}
		page.Total = len(page.Items)
		if page.ChildCount, err = childCounts(ctx, q, page.Items); err != nil {
			return err
		}
		page.UserData, err = userData(ctx, q, page.Items)
		return err
	})
	return page, err
}
