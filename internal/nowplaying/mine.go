package nowplaying

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Titles lists the library titles one user is playing, or everyone's. A nil
// Store has none.
func (s *Store) Titles(ctx context.Context, user uuid.UUID, everyone bool) ([]dbq.PlayingTitlesRow, error) {
	if s == nil {
		return nil, nil
	}
	return s.q.PlayingTitles(ctx, dbq.PlayingTitlesParams{UserID: user, Everyone: everyone})
}

// Watching reports whether anyone is watching a movie or an episode now.
// Paused players do not count.
func (s *Store) Watching(ctx context.Context) (bool, error) {
	if s == nil {
		return false, nil
	}
	return s.q.VideoPlaying(ctx)
}
