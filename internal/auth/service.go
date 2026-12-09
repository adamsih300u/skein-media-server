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
	ErrDisabled           = errors.New("this account is disabled")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrSetupDone          = errors.New("setup already completed")
	ErrSetupCode          = errors.New("wrong or missing setup code; it is in the server log and in setup-code in the data folder")
	ErrWeakInput          = errors.New("user name and a password of at least 8 characters are required")
)

// dummyHash is verified against when a user does not exist, so a failed
// login takes the same time whether or not the name is real.
var dummyHash, _ = HashPassword("skein-timing-equalizer")

// Service authenticates users and manages sessions.
type Service struct {
	pool     *pgxpool.Pool
	q        *dbq.Queries
	cache    *tokenCache
	keys     *tokenCache // long-lived keys, apart so they never pass as sessions
	throttle Throttle
	dataDir  string
}

// NewService returns a Service backed by pool. dataDir holds the key secret,
// and the setup-code file while setup is pending.
func NewService(pool *pgxpool.Pool, dataDir string) *Service {
	return &Service{
		pool: pool, q: dbq.New(pool), cache: newTokenCache(30*time.Second, 50_000),
		keys:     newTokenCache(30*time.Second, 1_000),
		throttle: DefaultThrottle, dataDir: dataDir,
	}
}

// Credentials is one login attempt.
type Credentials struct {
	Name     string
	Password string
	Device   Device
	ClientIP string // for the login throttle; see httpserver.ClientIP
}

// Login verifies credentials and opens a session for the device. Repeated
// failures for a name and address return a *ThrottledError before any
// password check.
func (s *Service) Login(ctx context.Context, c Credentials) (Principal, error) {
	if err := s.checkThrottle(ctx, c); err != nil {
		return Principal{}, err
	}
	user, err := s.q.GetUserByName(ctx, c.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = VerifyPassword(c.Password, dummyHash)
		return Principal{}, s.failed(ctx, c)
	}
	if err != nil {
		return Principal{}, err
	}
	if ok, err := VerifyPassword(c.Password, user.PasswordHash); err != nil || !ok {
		return Principal{}, s.failed(ctx, c)
	}
	s.succeeded(ctx, c)
	if user.Disabled {
		return Principal{}, ErrDisabled // only after the password, so it can't probe names
	}
	return s.openSession(ctx, user, c.Device)
}

// principalFor is what a user sees right now: their access limits as stored.
func (s *Service) principalFor(ctx context.Context, user dbq.User, dev Device) (Principal, error) {
	libs, err := s.q.UserLibraries(ctx, user.ID)
	if err != nil {
		return Principal{}, err
	}
	return Principal{
		UserID: user.ID, UserName: user.Name, IsAdmin: user.IsAdmin,
		AllLibraries: user.AllLibraries, Libraries: libs, AllowTags: user.AllowTags, BlockTags: user.BlockTags,
		Device: dev,
	}, nil
}

func (s *Service) openSession(ctx context.Context, user dbq.User, dev Device) (Principal, error) {
	p, err := s.principalFor(ctx, user, dev)
	if err != nil {
		return Principal{}, err
	}
	token, hash, err := newToken()
	if err != nil {
		return Principal{}, err
	}
	p.SessionID, p.Token = uuid.New(), token
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.DeleteDeviceSessions(ctx, dbq.DeleteDeviceSessionsParams{UserID: user.ID, DeviceID: dev.ID}); err != nil {
			return err
		}
		if err := q.CreateSession(ctx, dbq.CreateSessionParams{
			ID: p.SessionID, UserID: user.ID, TokenHash: hash,
			DeviceID: dev.ID, DeviceName: dev.Name, Client: dev.Client, ClientVersion: dev.Version,
		}); err != nil {
			return err
		}
		return q.RecordSignIn(ctx, user.ID)
	})
	return p, err
}

// Validate resolves a raw token to its session. Sessions of disabled users
// don't resolve.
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
		SessionID: row.SessionID, UserID: row.UserID, UserName: row.UserName, IsAdmin: row.IsAdmin,
		AllLibraries: row.AllLibraries, Libraries: row.Libraries, AllowTags: row.AllowTags, BlockTags: row.BlockTags,
		Token:  token,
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

// endSessions ends a user's sessions except keep (uuid.Nil ends all). Other
// pods notice within the session cache TTL.
func (s *Service) endSessions(ctx context.Context, q *dbq.Queries, user, keep uuid.UUID) error {
	_, err := q.DeleteUserSessions(ctx, dbq.DeleteUserSessionsParams{UserID: user, Keep: keep})
	if err == nil {
		err = q.DropUserSignInCodes(ctx, user) // approvals not yet collected
	}
	s.forget(user, keep)
	return err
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
