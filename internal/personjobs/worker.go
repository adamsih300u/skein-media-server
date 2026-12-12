package personjobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/adamsih300u/skein/internal/personsrc"
)

const (
	pause = 500 * time.Millisecond // between lookups; TMDB's own limit is far higher
	idle  = time.Minute
)

// Run looks people up until ctx ends. It idles while TMDB is off or missing.
func (s *Service) Run(ctx context.Context) {
	for {
		wait := idle
		if s.Step(ctx) {
			wait = pause
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// Step looks one person up. It returns true when a person was taken, so the
// caller keeps going.
func (s *Service) Step(ctx context.Context) bool {
	if s.Source == nil || s.Fetch == nil {
		return false
	}
	set, err := s.settings.Get(ctx)
	if err != nil || !set.On(personsrc.TMDB) {
		return false
	}
	p, ok, err := s.claim(ctx, set.Scope == personsrc.Everyone)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("people: claim failed", "err", err)
		}
		return false
	}
	if !ok {
		return false
	}
	if out, err := s.look(ctx, p); err != nil && ctx.Err() == nil {
		slog.Warn("people: lookup failed", "person", p.name, "outcome", out, "err", err)
	}
	return true
}
