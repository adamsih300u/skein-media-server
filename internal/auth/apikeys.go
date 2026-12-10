package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// KeyScope is all a long-lived key can do (ADR 0035).
type KeyScope string

const (
	// ScanKey only asks for library scans, by webhook or as a "Jellyfin" server.
	ScanKey KeyScope = "scan"
	// ServerKey syncs any user's watched marks through the Jellyfin API.
	ServerKey KeyScope = "server"
	// ScannerKey lets a scanner on another machine work through the API (ADR 0056).
	ScannerKey KeyScope = "scanner"
	// WorkerKey lets a transcode worker connect to this server (ADR 0044).
	WorkerKey KeyScope = "worker"
)

const maxKeyName = 80

var (
	ErrKeyInput    = errors.New("a key needs a name of up to 80 characters and a scope of scan, server, worker or scanner")
	ErrKeyAdmin    = errors.New("only an admin can use keys")
	ErrKeyNotFound = errors.New("key not found")
)

// CreateKey makes a key for p. Its hash checks requests; an encrypted copy
// lets it be copied again.
func (s *Service) CreateKey(ctx context.Context, p Principal, name string, scope KeyScope) (string, dbq.ApiKey, error) {
	name = strings.TrimSpace(name)
	if !p.IsAdmin {
		return "", dbq.ApiKey{}, ErrKeyAdmin
	}
	if name == "" || len(name) > maxKeyName || (scope != ScanKey && scope != ServerKey && scope != WorkerKey && scope != ScannerKey) {
		return "", dbq.ApiKey{}, ErrKeyInput
	}
	key, hash, err := newToken()
	if err != nil {
		return "", dbq.ApiKey{}, err
	}
	seal, err := s.sealer()
	if err != nil {
		return "", dbq.ApiKey{}, err
	}
	id := uuid.New()
	row, err := s.q.CreateAPIKey(ctx, dbq.CreateAPIKeyParams{
		ID: id, UserID: p.UserID, Name: name, Scope: string(scope), KeyHash: hash,
		KeySealed: seal.Seal(nil, nil, []byte(key), id[:]), // bound to its row
	})
	return key, row, err
}

// Keys lists every key, to an admin.
func (s *Service) Keys(ctx context.Context, p Principal) ([]dbq.ListAPIKeysRow, error) {
	if !p.IsAdmin {
		return nil, ErrKeyAdmin
	}
	return s.q.ListAPIKeys(ctx)
}

// KeySecret returns a key again, to an admin.
func (s *Service) KeySecret(ctx context.Context, p Principal, id uuid.UUID) (string, error) {
	if !p.IsAdmin {
		return "", ErrKeyNotFound
	}
	sealed, err := s.q.GetSealedAPIKey(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sealed == nil) {
		return "", ErrKeyNotFound
	}
	if err != nil {
		return "", err
	}
	seal, err := s.sealer()
	if err != nil {
		return "", err
	}
	key, err := seal.Open(nil, nil, sealed, id[:])
	if err != nil {
		return "", ErrKeyNotFound // the secret was replaced; the key still works
	}
	return string(key), nil
}

// DeleteKey revokes a key. Other pods notice within the cache TTL.
func (s *Service) DeleteKey(ctx context.Context, p Principal, id uuid.UUID) error {
	if !p.IsAdmin {
		return ErrKeyNotFound
	}
	hash, err := s.q.DeleteAPIKey(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrKeyNotFound
	}
	if err != nil {
		return err
	}
	s.keys.drop(string(hash))
	return nil
}

// ValidateKey resolves a key of the given scope. The principal never carries
// admin rights, though its owner's key still sees every library.
func (s *Service) ValidateKey(ctx context.Context, key string, scope KeyScope) (Principal, error) {
	if key == "" {
		return Principal{}, ErrUnauthorized
	}
	hash := hashToken(key)
	cacheKey := string(hash)
	if p, ok := s.keys.get(cacheKey); ok && p.KeyScope == scope {
		return p, nil
	}
	row, err := s.q.GetAPIKeyUser(ctx, dbq.GetAPIKeyUserParams{KeyHash: hash, Scope: string(scope)})
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthorized
	}
	if err != nil {
		return Principal{}, err
	}
	libs, err := s.q.UserLibraries(ctx, row.UserID)
	if err != nil {
		return Principal{}, err
	}
	p := Principal{
		SessionID: row.KeyID, UserID: row.UserID, UserName: row.UserName, KeyScope: scope,
		AllLibraries: row.AllLibraries || row.IsAdmin, Libraries: libs,
		AllowTags: row.AllowTags, BlockTags: row.BlockTags, Token: key,
		Device: Device{ID: "key-" + row.KeyID.String(), Name: row.KeyName, Client: row.KeyName},
	}
	s.keys.put(cacheKey, p)
	_ = s.q.TouchAPIKey(ctx, row.KeyID)
	return p, nil
}

// forget drops a user's cached sessions (except keep) and keys, so changes to
// the account apply on this pod at once.
func (s *Service) forget(user, keep uuid.UUID) {
	s.cache.dropUser(user, keep)
	s.keys.dropUser(user, keep)
}
