package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const (
	setupCodeName = "setup_code"
	setupCodeFile = "setup-code"
	// Crockford-style alphabet: no 0/O or 1/I/L to misread.
	codeAlphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"
)

// NeedsSetup reports whether no user exists yet.
func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	n, err := s.q.CountUsers(ctx)
	return n == 0, err
}

// PrepareSetup runs at startup. While setup is pending it makes sure every
// pod shares one setup code (stored in Postgres), logs it and writes it to
// <dataDir>/setup-code. Once setup is done it removes the file.
func (s *Service) PrepareSetup(ctx context.Context) error {
	path := filepath.Join(s.dataDir, setupCodeFile)
	needs, err := s.NeedsSetup(ctx)
	if err != nil {
		return err
	}
	if !needs {
		_ = os.Remove(path)
		return nil
	}
	code, err := s.q.EnsureServerValue(ctx, dbq.EnsureServerValueParams{Name: setupCodeName, Value: newSetupCode()})
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(code+"\n"), 0o600); err != nil {
		slog.Warn("could not write setup code file", "path", path, "err", err)
	}
	slog.Warn("Skein needs setup: open the web client and enter this setup code", "setup_code", code, "file", path)
	return nil
}

// CreateFirstAdmin creates the initial admin. It needs the setup code and
// fails once any user exists, even when two setup requests race.
func (s *Service) CreateFirstAdmin(ctx context.Context, code, name, password string) (dbq.User, error) {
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
		want, err := q.GetServerValue(ctx, setupCodeName)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSetupCode
		}
		if err != nil {
			return err
		}
		if !codesMatch(code, want) {
			return ErrSetupCode
		}
		if user, err = createUser(ctx, q, name, password, true); err != nil {
			return err
		}
		return q.DeleteServerValue(ctx, setupCodeName)
	})
	if err == nil {
		_ = os.Remove(filepath.Join(s.dataDir, setupCodeFile))
	}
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

// codesMatch compares setup codes in constant time, ignoring case, spaces
// and dashes so a code typed from the log works.
func codesMatch(got, want string) bool {
	norm := func(s string) []byte {
		return []byte(strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(s))))
	}
	g, w := norm(got), norm(want)
	return len(w) > 0 && subtle.ConstantTimeCompare(g, w) == 1
}

// newSetupCode returns 16 random characters as XXXX-XXXX-XXXX-XXXX (~78 bits).
func newSetupCode() string {
	var b strings.Builder
	limit := byte(256 / len(codeAlphabet) * len(codeAlphabet)) // reject above this: no modulo bias
	one := make([]byte, 1)
	for n := 0; n < 16; {
		_, _ = rand.Read(one)
		if one[0] >= limit {
			continue
		}
		if n > 0 && n%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(codeAlphabet[int(one[0])%len(codeAlphabet)])
		n++
	}
	return b.String()
}
