package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ActAs is the caller a server key becomes when a request names a user: that
// user's own libraries and tag limits, and never admin rights (ADR 0017).
func (s *Service) ActAs(ctx context.Context, key Principal, user uuid.UUID) (Principal, error) {
	if key.KeyScope != ServerKey {
		return Principal{}, ErrUnauthorized
	}
	if user == key.UserID {
		return key, nil
	}
	cacheKey := "as:" + key.SessionID.String() + user.String()
	if p, ok := s.keys.get(cacheKey); ok {
		return p, nil
	}
	u, err := s.q.GetUser(ctx, user)
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUserNotFound
	}
	if err != nil {
		return Principal{}, err
	}
	if u.Disabled {
		return Principal{}, ErrDisabled
	}
	libs, err := s.q.UserLibraries(ctx, user)
	if err != nil {
		return Principal{}, err
	}
	p := key
	p.UserID, p.UserName = u.ID, u.Name
	p.AllLibraries, p.Libraries = u.AllLibraries || u.IsAdmin, libs
	p.AllowTags, p.BlockTags = u.AllowTags, u.BlockTags
	s.keys.put(cacheKey, p)
	return p, nil
}
