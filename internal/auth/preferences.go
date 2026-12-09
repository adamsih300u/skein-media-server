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
	// AudioLanguage is a langcode two-letter code, or empty for the file's default (ADR 0047).
	AudioLanguage string
	// ContinueDays is how far back Continue watching looks; 0 is any time (ADR 0048).
	ContinueDays int
}

// Preferences returns the caller's settings.
func (s *Service) Preferences(ctx context.Context, p Principal) (Preferences, error) {
	u, err := s.q.GetUser(ctx, p.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Preferences{}, ErrUserNotFound
	}
	return Preferences{AcceptRecommendations: u.AcceptRecommendations, Wrapped: u.WrappedEnabled, AudioLanguage: u.AudioLanguage, ContinueDays: int(u.ContinueDays)}, err
}

// SetPreferences saves the caller's settings and returns them.
func (s *Service) SetPreferences(ctx context.Context, p Principal, pr Preferences) (Preferences, error) {
	n, err := s.q.SetPreferences(ctx, dbq.SetPreferencesParams{ID: p.UserID, Accept: pr.AcceptRecommendations, Wrapped: pr.Wrapped, AudioLanguage: pr.AudioLanguage, ContinueDays: int32(pr.ContinueDays)})
	if err == nil && n == 0 {
		err = ErrUserNotFound
	}
	return pr, err
}

// Look returns the caller's stored look as JSON (ADR 0034).
func (s *Service) Look(ctx context.Context, p Principal) ([]byte, error) {
	raw, err := s.q.GetUserLook(ctx, p.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	return raw, err
}

// SetLook saves the caller's look. It changes no access, so sessions stay valid.
func (s *Service) SetLook(ctx context.Context, p Principal, raw []byte) error {
	n, err := s.q.SetUserLook(ctx, dbq.SetUserLookParams{ID: p.UserID, Look: raw})
	if err == nil && n == 0 {
		err = ErrUserNotFound
	}
	return err
}
