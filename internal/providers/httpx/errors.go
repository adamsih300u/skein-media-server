package httpx

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Typed errors callers branch on.
var (
	ErrNotFound     = errors.New("provider: not found")
	ErrUnauthorized = errors.New("provider: unauthorized (check the API key)")
	ErrRateLimited  = errors.New("provider: rate limited")
)

// StatusError is a non-2xx response. URL is already redacted.
type StatusError struct {
	Code int
	URL  string
}

func (e *StatusError) Error() string { return fmt.Sprintf("provider: HTTP %d from %s", e.Code, e.URL) }

// Unwrap lets errors.Is match the typed errors.
func (e *StatusError) Unwrap() error {
	switch e.Code {
	case 404:
		return ErrNotFound
	case 401, 403:
		return ErrUnauthorized
	case 429:
		return ErrRateLimited
	}
	return nil
}

// secretParams are query parameters that carry keys.
var secretParams = []string{"api_key", "client_key", "apikey"}

// Redactor removes secrets from text before it is logged or returned.
type Redactor struct{ secrets []string }

// NewRedactor redacts each non-empty secret.
func NewRedactor(secrets ...string) Redactor {
	var keep []string
	for _, s := range secrets {
		if s != "" {
			keep = append(keep, s)
		}
	}
	return Redactor{secrets: keep}
}

const mask = "[redacted]"

// String masks every secret in s.
func (r Redactor) String(s string) string {
	for _, sec := range r.secrets {
		s = strings.ReplaceAll(s, sec, mask)
	}
	return s
}

// URL masks key query parameters, then any secret text left.
func (r Redactor) URL(u *url.URL) string {
	c := *u
	q := c.Query()
	for _, p := range secretParams {
		if q.Has(p) {
			q.Set(p, mask)
		}
	}
	c.RawQuery = q.Encode()
	return r.String(c.String())
}

// Error wraps err so its message is redacted while errors.Is still works
// for the typed sentinels.
func (r Redactor) Error(err error) error {
	if err == nil {
		return nil
	}
	return &redacted{msg: r.String(err.Error()), err: err}
}

type redacted struct {
	msg string
	err error
}

func (e *redacted) Error() string { return e.msg }

// Unwrap exposes only typed sentinels, never the raw chain whose messages
// may still hold a key.
func (e *redacted) Unwrap() error {
	for _, s := range []error{ErrNotFound, ErrUnauthorized, ErrRateLimited} {
		if errors.Is(e.err, s) {
			return s
		}
	}
	return nil
}
