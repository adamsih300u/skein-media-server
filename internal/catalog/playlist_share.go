package catalog

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// maxShares bounds how many users one playlist is shared with.
const maxShares = 200

// PlaylistShares lists who a playlist is shared with. Only its owner may ask.
func (s *Store) PlaylistShares(ctx context.Context, id uuid.UUID) ([]Share, error) {
	var out []Share
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustOwn(ctx, q, id); err != nil {
			return err
		}
		rows, err := q.PlaylistShares(ctx, id)
		for _, r := range rows {
			out = append(out, Share{UserID: r.UserID, Name: r.Name, CanEdit: r.CanEdit})
		}
		return err
	})
	return out, notFound(err)
}

// SetPlaylistShares replaces who a playlist is shared with. Unknown or
// disabled users are ignored rather than named in an error, so ids can't be
// probed.
func (s *Store) SetPlaylistShares(ctx context.Context, id uuid.UUID, shares []Share) error {
	if len(shares) > maxShares {
		return fmt.Errorf("%w: at most %d users", ErrInvalid, maxShares)
	}
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustOwn(ctx, q, id); err != nil {
			return err
		}
		if err := q.ClearPlaylistShares(ctx, id); err != nil {
			return err
		}
		for _, sh := range shares {
			if err := q.AddPlaylistShare(ctx, dbq.AddPlaylistShareParams{PlaylistID: id, UserID: sh.UserID, CanEdit: sh.CanEdit}); err != nil {
				return err
			}
		}
		return nil
	})
	return notFound(err)
}

// ShareableUsers lists the other enabled accounts a playlist can go to.
func (s *Store) ShareableUsers(ctx context.Context) ([]Share, error) {
	var out []Share
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.ShareableUsers(ctx)
		for _, r := range rows {
			out = append(out, Share{UserID: r.ID, Name: r.Name})
		}
		return err
	})
	return out, err
}
