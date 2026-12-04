package auth

import (
	"context"

	"github.com/google/uuid"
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
	Device    Device
	Token     string
}

type ctxKey struct{}

// WithPrincipal stores p in ctx.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// FromContext returns the caller, if the request was authenticated.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}
