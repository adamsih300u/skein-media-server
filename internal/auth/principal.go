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
	// AllLibraries is true for users not narrowed to Libraries. Admins may
	// narrow their own view like anyone else.
	AllLibraries bool
	Libraries    []uuid.UUID
	// AllowTags and BlockTags narrow what the user sees; see db.Scope.
	AllowTags []string
	BlockTags []string
	Device    Device
	Token     string
	// KeyScope is set when the caller used a long-lived key, not a session.
	KeyScope KeyScope
}

// Scope is what the principal sees when browsing. It applies to admins too,
// so an admin can narrow their own view (kids' profile, less clutter).
func (p Principal) Scope() db.Scope {
	return db.Scope{
		UserID: p.UserID, AllLibraries: p.AllLibraries, Libraries: p.Libraries,
		AllowTags: p.AllowTags, BlockTags: p.BlockTags,
	}
}

// ManageScope is what an admin may act on: everything, whatever their own
// view limits are, so narrowing the view can't lock them out of managing.
// Handlers use it only after checking IsAdmin.
func (p Principal) ManageScope() db.Scope {
	return db.Scope{UserID: p.UserID, AllLibraries: true}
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
