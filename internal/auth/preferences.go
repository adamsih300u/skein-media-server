package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Preferences are the settings a user changes about themselves. They don't
// affect access, so changing them leaves sessions alone.
type Preferences struct {
	AcceptRecommendations bool
	Wrapped               bool // may see Wrapped and its prompts
}

// Preferences returns the caller's settings.
func (s *Service) Preferences(ctx context.Context, p Principal) (Preferences, error) {
	u, err := s.q.GetUser(ctx, p.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Preferences{}, ErrUserNotFound
	}
	return Preferences{AcceptRecommendations: u.AcceptRecommendations, Wrapped: u.WrappedEnabled}, err
}

// SetPreferences saves the caller's settings and returns them.
func (s *Service) SetPreferences(ctx context.Context, p Principal, pr Preferences) (Preferences, error) {
	n, err := s.q.SetPreferences(ctx, dbq.SetPreferencesParams{ID: p.UserID, Accept: pr.AcceptRecommendations, Wrapped: pr.Wrapped})
	if err == nil && n == 0 {
		err = ErrUserNotFound
	}
	return pr, err
}
