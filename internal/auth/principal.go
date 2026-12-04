package auth

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
)

// Device identifies the client app a session belongs to.
type Device struct {
	ID      string
	Name    string
	Client  string
	Version string
}

// Principal is the authenticated caller of a request.
type Principal struct {
	SessionID uuid.UUID
	UserID    uuid.UUID
	UserName  string
	IsAdmin   bool
	// AllLibraries is true for admins and users not narrowed to Libraries.
	AllLibraries bool
	Libraries    []uuid.UUID
	Device       Device
	Token        string
}

// Scope is what the principal may read in the database.
func (p Principal) Scope() db.Scope {
	return db.Scope{UserID: p.UserID, AllLibraries: p.IsAdmin || p.AllLibraries, Libraries: p.Libraries}
}

type ctxKey struct{}

// WithPrincipal stores p in ctx, together with its database scope, so every
// catalog read in the request is limited to what p may see.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return db.WithScope(context.WithValue(ctx, ctxKey{}, p), p.Scope())
}

// FromContext returns the caller, if the request was authenticated.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}
