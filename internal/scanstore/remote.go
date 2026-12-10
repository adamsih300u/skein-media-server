package scanstore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Remote is a Store that works through the API, so a scanner on another
// machine holds no database connection (ADR 0056). It signs in with a worker key.
type Remote struct {
	base string
	key  string
	http *http.Client
}

// ErrNotFound means the server has no such library.
var ErrNotFound = errors.New("not found")

// NewRemote returns a Store that calls the API at base with a worker key.
func NewRemote(base, key string) *Remote {
	return &Remote{
		base: strings.TrimRight(base, "/"),
		key:  key,
		http: &http.Client{Timeout: 5 * time.Minute},
	}
}

// do sends one request and decodes a JSON answer into out. A nil in sends no
// body, a nil out ignores the answer. It returns the status code.
func (r *Remote) do(ctx context.Context, method, path string, q url.Values, in, out any) (int, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return 0, err
		}
		body = bytes.NewReader(b)
	}
	return r.send(ctx, method, path, q, "application/json", body, out)
}

func (r *Remote) send(ctx context.Context, method, path string, q url.Values, ctype string, body io.Reader, out any) (int, error) {
	u := r.base + "/api/v1" + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+r.key)
	if body != nil {
		req.Header.Set("Content-Type", ctype)
	}
	res, err := r.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("scanner API %s: %w. Check SKEIN_API_URL and that the API is up", path, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return res.StatusCode, r.fail(path, res)
	}
	if out != nil && res.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			return res.StatusCode, fmt.Errorf("scanner API %s: bad answer: %w", path, err)
		}
	}
	return res.StatusCode, nil
}

// fail turns an error answer into an error. A 400 wraps ErrBatch so callers
// treat a remote batch like a local one.
func (r *Remote) fail(path string, res *http.Response) error {
	var e struct {
		Message string `json:"message"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&e)
	switch res.StatusCode {
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", ErrBatch, e.Message)
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusUnauthorized:
		return fmt.Errorf("scanner API refused the key. Make a worker key in Admin > API keys and set SKEIN_API_KEY")
	}
	return fmt.Errorf("scanner API %s: status %d: %s", path, res.StatusCode, e.Message)
}
