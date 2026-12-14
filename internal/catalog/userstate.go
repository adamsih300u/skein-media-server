package catalog

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// UserState is a partial write of the caller's data for one title; nil parts
// are left as they are.
type UserState struct {
	Played       *bool
	PositionMs   *int64
	LastPlayedAt *time.Time
	IsFavorite   *bool
}

// SetUserState writes state for one visible title and returns the result.
func (s *Store) SetUserState(ctx context.Context, id uuid.UUID, st UserState) (UserData, error) {
	return s.change(ctx, id, func(q *dbq.Queries, id uuid.UUID) error {
		_, err := q.SetUserState(ctx, dbq.SetUserStateParams{
			ItemID: id, Played: st.Played, PositionMs: st.PositionMs,
			PlayedAt: st.LastPlayedAt, Favorite: st.IsFavorite,
		})
		return err
	})
}
