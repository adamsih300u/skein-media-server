package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Throttle limits failed logins. Counts live in Postgres so every API pod
// shares them. A successful login is never slowed.
type Throttle struct {
	Window    time.Duration
	PerNameIP int // failures for one name from one address
	PerIP     int // failures from one address across names (password spraying)
}

// DefaultThrottle is 10 failures per name and address, or 50 per address,
// in 15 minutes.
var DefaultThrottle = Throttle{Window: 15 * time.Minute, PerNameIP: 10, PerIP: 50}

// ThrottledError is returned while a login key is locked out.
type ThrottledError struct{ RetryAfter time.Duration }

func (e *ThrottledError) Error() string {
	return fmt.Sprintf("too many failed sign-ins; try again in %s", e.RetryAfter.Round(time.Second))
}

// AsThrottled reports whether err is a throttle, and for how long.
func AsThrottled(err error) (time.Duration, bool) {
	var t *ThrottledError
	if errors.As(err, &t) {
		return t.RetryAfter, true
	}
	return 0, false
}

func (t Throttle) keys(c Credentials) (nameIP, ip string) {
	ip = "ip:" + c.ClientIP
	return "user:" + strings.ToLower(strings.TrimSpace(c.Name)) + "|" + ip, ip
}

func (s *Service) checkThrottle(ctx context.Context, c Credentials) error {
	nameIP, ip := s.throttle.keys(c)
	for _, k := range []struct {
		key   string
		limit int
	}{{nameIP, s.throttle.PerNameIP}, {ip, s.throttle.PerIP}} {
		row, err := s.q.LoginFailures(ctx, k.key)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if wait := time.Until(row.WindowStart.Add(s.throttle.Window)); int(row.Count) >= k.limit && wait > 0 {
			return &ThrottledError{RetryAfter: wait}
		}
	}
	return nil
}

// failed counts a failure on both keys and returns ErrInvalidCredentials.
func (s *Service) failed(ctx context.Context, c Credentials) error {
	nameIP, ip := s.throttle.keys(c)
	for _, k := range []string{nameIP, ip} {
		_, err := s.q.RecordLoginFailure(ctx, dbq.RecordLoginFailureParams{Key: k, WindowSecs: s.throttle.Window.Seconds()})
		if err != nil {
			slog.Warn("login throttle", "err", err)
		}
	}
	_ = s.q.PruneLoginFailures(ctx)
	slog.Info("failed sign-in", "client_ip", c.ClientIP)
	return ErrInvalidCredentials
}

// succeeded clears the name+address count; the address-wide count stays so
// one good password doesn't reset a spray.
func (s *Service) succeeded(ctx context.Context, c Credentials) {
	nameIP, _ := s.throttle.keys(c)
	_ = s.q.ClearLoginFailures(ctx, nameIP)
}
