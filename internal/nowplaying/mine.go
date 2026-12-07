package nowplaying

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Mine lists the library titles one user is playing. A nil Store has none.
func (s *Store) Mine(ctx context.Context, user uuid.UUID) ([]dbq.MyNowPlayingRow, error) {
	if s == nil {
		return nil, nil
	}
	return s.q.MyNowPlaying(ctx, user)
}
