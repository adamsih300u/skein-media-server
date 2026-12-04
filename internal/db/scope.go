package db

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// UserRole is the NOLOGIN role user requests run as. Migration 0003 creates
// it and the row-level security policies that apply to it.
const UserRole = "skein_user"

// TagSep joins tag lists in transaction settings; migration 0006 splits on it.
const TagSep = "\x1f"

// ErrNoScope means a user-facing read ran without a caller. It is a bug in
// the caller, reported instead of silently reading everything.
var ErrNoScope = errors.New("db: no user scope in context")

// Scope is what one user may see: their own per-user rows, and items in
// every library (AllLibraries) or only the listed ones.
type Scope struct {
	UserID       uuid.UUID
	AllLibraries bool
	Libraries    []uuid.UUID
	// AllowTags limits items to those carrying at least one of the tags (empty
	// means no limit); BlockTags hides items carrying any of them. Lowercase.
	AllowTags []string
	BlockTags []string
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

// Key names the access a scope grants, ignoring who holds it: two users who
// see the same things share a key, so anything cached per key can be shared
// between them, and a user whose access changes moves to a different key at
// once. Anything that narrows what a user sees (tags later) must be added
// here, or caches keyed on it would leak across the boundary.
func (s Scope) Key() string {
	base := "all"
	if !s.AllLibraries {
		ids := make([]string, len(s.Libraries))
		for i, id := range s.Libraries {
			ids[i] = id.String()
		}
		sort.Strings(ids)
		base = "libs:" + strings.Join(ids, ",")
	}
	return base + tagKey("+", s.AllowTags) + tagKey("-", s.BlockTags)
}

// tagKey renders a sorted tag list for Key, or nothing when it is empty.
func tagKey(mark string, tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	t := slices.Clone(tags)
	sort.Strings(t)
	return "|" + mark + strings.Join(t, "\x1f")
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
	set_config('skein.all_libraries', $3, true), set_config('skein.libraries', $4, true),
	set_config('skein.allow_tags', $5, true), set_config('skein.block_tags', $6, true)`

func inScope(ctx context.Context, pool *pgxpool.Pool, mode pgx.TxAccessMode, fn func(*dbq.Queries, pgx.Tx) error) error {
	s, ok := ScopeFrom(ctx)
	if !ok || s.UserID == uuid.Nil {
		return ErrNoScope
	}
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{AccessMode: mode}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, setScope, UserRole, s.UserID.String(), onOff(s.AllLibraries), joinIDs(s.Libraries),
			strings.Join(s.AllowTags, TagSep), strings.Join(s.BlockTags, TagSep)); err != nil {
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
