package db

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// UserRole is the NOLOGIN role user requests run as. Migration 0003 creates
// it and the row-level security policies that apply to it.
const UserRole = "skein_user"

// ErrNoScope means a user-facing read ran without a caller. It is a bug in
// the caller, reported instead of silently reading everything.
var ErrNoScope = errors.New("db: no user scope in context")

// Scope is what one user may see: their own per-user rows, and items in
// every library (AllLibraries) or only the listed ones.
type Scope struct {
	UserID       uuid.UUID
	AllLibraries bool
	Libraries    []uuid.UUID
}

// Allows reports whether the scope includes library id.
func (s Scope) Allows(id uuid.UUID) bool {
	if s.AllLibraries {
		return true
	}
	for _, l := range s.Libraries {
		if l == id {
			return true
		}
	}
	return false
}

type scopeKey struct{}

// WithScope stores s in ctx. auth.WithPrincipal calls it for every
// authenticated request.
func WithScope(ctx context.Context, s Scope) context.Context {
	return context.WithValue(ctx, scopeKey{}, s)
}

// ScopeFrom returns the scope stored in ctx.
func ScopeFrom(ctx context.Context) (Scope, bool) {
	s, ok := ctx.Value(scopeKey{}).(Scope)
	return s, ok
}

// Read runs fn in a read-only transaction scoped to the caller in ctx.
func Read(ctx context.Context, pool *pgxpool.Pool, fn func(q *dbq.Queries, tx pgx.Tx) error) error {
	return inScope(ctx, pool, pgx.ReadOnly, fn)
}

// Write runs fn in a read-write transaction scoped to the caller in ctx.
func Write(ctx context.Context, pool *pgxpool.Pool, fn func(q *dbq.Queries, tx pgx.Tx) error) error {
	return inScope(ctx, pool, pgx.ReadWrite, fn)
}

// setScope switches the transaction to UserRole and sets the policy
// inputs. is_local=true ties every setting to the transaction, so a pooled
// connection never carries one caller's scope into the next.
const setScope = `SELECT set_config('role', $1, true), set_config('skein.user_id', $2, true),
	set_config('skein.all_libraries', $3, true), set_config('skein.libraries', $4, true)`

func inScope(ctx context.Context, pool *pgxpool.Pool, mode pgx.TxAccessMode, fn func(*dbq.Queries, pgx.Tx) error) error {
	s, ok := ScopeFrom(ctx)
	if !ok || s.UserID == uuid.Nil {
		return ErrNoScope
	}
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{AccessMode: mode}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, setScope, UserRole, s.UserID.String(), onOff(s.AllLibraries), joinIDs(s.Libraries)); err != nil {
			return err
		}
		return fn(dbq.New(tx), tx)
	})
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func joinIDs(ids []uuid.UUID) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = id.String()
	}
	return strings.Join(parts, ",")
}
