// Package auth owns users' credentials and sessions. Both the native API
// and the Jellyfin adapter authenticate through this one service.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

var (
	ErrInvalidCredentials = errors.New("invalid user name or password")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrSetupDone          = errors.New("setup already completed")
	ErrWeakInput          = errors.New("user name and a password of at least 8 characters are required")
)

// dummyHash is verified against when a user does not exist, so a failed
// login takes the same time whether or not the name is real.
var dummyHash, _ = HashPassword("skein-timing-equalizer")

// Service authenticates users and manages sessions.
type Service struct {
	pool  *pgxpool.Pool
	q     *dbq.Queries
	cache *tokenCache
}

// NewService returns a Service backed by pool.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, q: dbq.New(pool), cache: newTokenCache(30*time.Second, 50_000)}
}

// NeedsSetup reports whether no user exists yet.
func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	n, err := s.q.CountUsers(ctx)
	return n == 0, err
}

// CreateFirstAdmin creates the initial admin. It fails once any user exists,
// even when two setup requests race.
func (s *Service) CreateFirstAdmin(ctx context.Context, name, password string) (dbq.User, error) {
	var user dbq.User
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(7302)"); err != nil {
			return err
		}
		q := s.q.WithTx(tx)
		n, err := q.CountUsers(ctx)
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrSetupDone
		}
		user, err = createUser(ctx, q, name, password, true)
		return err
	})
	return user, err
}

func createUser(ctx context.Context, q *dbq.Queries, name, password string, admin bool) (dbq.User, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(password) < 8 {
		return dbq.User{}, ErrWeakInput
	}
	hash, err := HashPassword(password)
	if err != nil {
		return dbq.User{}, err
	}
	return q.CreateUser(ctx, dbq.CreateUserParams{ID: uuid.New(), Name: name, PasswordHash: hash, IsAdmin: admin})
}

// Login verifies credentials and opens a session for dev.
func (s *Service) Login(ctx context.Context, name, password string, dev Device) (Principal, error) {
	user, err := s.q.GetUserByName(ctx, name)
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = VerifyPassword(password, dummyHash)
		return Principal{}, ErrInvalidCredentials
	}
	if err != nil {
		return Principal{}, err
	}
	ok, err := VerifyPassword(password, user.PasswordHash)
	if err != nil || !ok {
		return Principal{}, ErrInvalidCredentials
	}
	token, hash, err := newToken()
	if err != nil {
		return Principal{}, err
	}
	p := Principal{SessionID: uuid.New(), UserID: user.ID, UserName: user.Name, IsAdmin: user.IsAdmin, Device: dev, Token: token}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.DeleteDeviceSessions(ctx, dbq.DeleteDeviceSessionsParams{UserID: user.ID, DeviceID: dev.ID}); err != nil {
			return err
		}
		return q.CreateSession(ctx, dbq.CreateSessionParams{
			ID: p.SessionID, UserID: user.ID, TokenHash: hash,
			DeviceID: dev.ID, DeviceName: dev.Name, Client: dev.Client, ClientVersion: dev.Version,
		})
	})
	return p, err
}

// Validate resolves a raw token to its session.
func (s *Service) Validate(ctx context.Context, token string) (Principal, error) {
	if token == "" {
		return Principal{}, ErrUnauthorized
	}
	hash := hashToken(token)
	key := string(hash)
	if p, ok := s.cache.get(key); ok {
		return p, nil
	}
	row, err := s.q.GetSessionByToken(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthorized
	}
	if err != nil {
		return Principal{}, err
	}
	p := Principal{
		SessionID: row.SessionID, UserID: row.UserID, UserName: row.UserName, IsAdmin: row.IsAdmin, Token: token,
		Device: Device{ID: row.DeviceID, Name: row.DeviceName, Client: row.Client, Version: row.ClientVersion},
	}
	s.cache.put(key, p)
	// Touch at most once per cache TTL per pod, not on every request.
	_ = s.q.TouchSession(ctx, row.SessionID)
	return p, nil
}

// Logout ends the session for token.
func (s *Service) Logout(ctx context.Context, token string) error {
	hash := hashToken(token)
	s.cache.drop(string(hash))
	return s.q.DeleteSessionByToken(ctx, hash)
}

// newToken returns a 32-hex-char token (the shape Jellyfin clients expect)
// and the hash stored in the database.
func newToken() (string, []byte, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	t := hex.EncodeToString(b)
	return t, hashToken(t), nil
}

func hashToken(t string) []byte {
	sum := sha256.Sum256([]byte(strings.ToLower(t)))
	return sum[:]
}
