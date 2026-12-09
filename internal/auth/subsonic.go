package auth

import (
	"context"
	"crypto/md5" //nolint:gosec // Subsonic's token scheme is md5(secret+salt); the protocol fixes it.
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// secretAlphabet leaves out look-alike characters; people type these into
// client apps.
const (
	secretAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	secretLen      = 24
)

// SubsonicCreds is what a Subsonic request offers as proof of who it is. Give
// one of: Token with Salt (the app password, hashed), Password (the app or
// login password, plain or "enc:" hex), or APIKey (a Skein session token).
type SubsonicCreds struct {
	Name     string
	Password string
	Token    string
	Salt     string
	APIKey   string
	Client   string
	ClientIP string
}

// method names the proof being checked; a token wins over a password.
func (c SubsonicCreds) method() string {
	switch {
	case c.Token != "" && c.Salt != "":
		return "token"
	case strings.HasPrefix(c.Password, "enc:"):
		return "password-hex"
	}
	return "password-plain"
}

// SubsonicLogin authenticates one Subsonic request. It opens no session: the
// caller gets the user's current access limits, so a change to them or a
// disabled account takes effect on the next request. Failures count towards
// the same throttle as a login.
func (s *Service) SubsonicLogin(ctx context.Context, c SubsonicCreds) (Principal, error) {
	dev := Device{ID: "subsonic", Name: c.Client, Client: "Subsonic"}
	if c.APIKey != "" {
		p, err := s.Validate(ctx, c.APIKey)
		if err != nil {
			return Principal{}, ErrInvalidCredentials
		}
		p.Device = dev
		return p, nil
	}
	cred := Credentials{Name: c.Name, ClientIP: c.ClientIP}
	if err := s.checkThrottle(ctx, cred); err != nil {
		return Principal{}, err
	}
	user, err := s.q.GetUserByName(ctx, c.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = VerifyPassword(c.Password, dummyHash)
		return Principal{}, s.failed(ctx, cred)
	}
	if err != nil {
		return Principal{}, err
	}
	ok, err := s.subsonicProof(ctx, user, c)
	if err != nil {
		return Principal{}, err
	}
	if !ok {
		// Says how the app tried, never what it sent.
		slog.Info("subsonic sign-in rejected", "app", c.Client, "method", c.method())
		return Principal{}, s.failed(ctx, cred)
	}
	s.succeeded(ctx, cred)
	if user.Disabled {
		return Principal{}, ErrDisabled
	}
	_ = s.q.TouchUser(ctx, user.ID)
	return s.principalFor(ctx, user, dev)
}

func (s *Service) subsonicProof(ctx context.Context, user dbq.User, c SubsonicCreds) (bool, error) {
	secret, err := s.q.GetSubsonicSecret(ctx, user.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	hasSecret := err == nil
	if c.Token != "" && c.Salt != "" {
		return hasSecret && TokenMatches(secret, c.Salt, c.Token), nil
	}
	if c.Password == "" {
		return false, nil
	}
	password := DecodeLegacyPassword(c.Password)
	if hasSecret && subtle.ConstantTimeCompare([]byte(password), []byte(secret)) == 1 {
		return true, nil
	}
	ok, err := VerifyPassword(password, user.PasswordHash)
	return err == nil && ok, nil
}

// TokenMatches checks Subsonic's token: lowercase hex of md5(secret + salt).
func TokenMatches(secret, salt, token string) bool {
	sum := md5.Sum([]byte(secret + salt)) //nolint:gosec // see import
	want := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(want), []byte(strings.ToLower(token))) == 1
}

// DecodeLegacyPassword reads the p= parameter, which is the password or
// "enc:" followed by its hex encoding.
func DecodeLegacyPassword(p string) string {
	if hexed, ok := strings.CutPrefix(p, "enc:"); ok {
		if b, err := hex.DecodeString(hexed); err == nil {
			return string(b)
		}
	}
	return p
}

// SubsonicSecret returns the user's app password for Subsonic clients,
// making one the first time.
func (s *Service) SubsonicSecret(ctx context.Context, user uuid.UUID) (string, error) {
	secret, err := s.q.GetSubsonicSecret(ctx, user)
	if err == nil {
		return secret, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return s.ResetSubsonicSecret(ctx, user)
}

// ResetSubsonicSecret replaces the app password; clients using the old one
// stop working.
func (s *Service) ResetSubsonicSecret(ctx context.Context, user uuid.UUID) (string, error) {
	secret, err := newSecret()
	if err != nil {
		return "", err
	}
	return secret, s.q.SetSubsonicSecret(ctx, dbq.SetSubsonicSecretParams{UserID: user, Secret: secret})
}

func newSecret() (string, error) {
	b := make([]byte, secretLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i, v := range b {
		b[i] = secretAlphabet[int(v)%len(secretAlphabet)]
	}
	return string(b), nil
}
