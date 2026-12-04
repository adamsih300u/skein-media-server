// Package httpx is the one HTTP client every metadata provider uses. It
// rate-limits, retries 429 and 5xx with backoff (honouring Retry-After),
// sends User-Agent Skein/<version> and nothing personal, and redacts keys
// from every error and log line.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/adamsih300u/skein/internal/version"
)

// Options configures a Client.
type Options struct {
	Name       string                                     // provider name for logs
	Rate       float64                                    // requests per second; 0 = unlimited
	Burst      int                                        // bucket size; default 1
	Retries    int                                        // retries after the first attempt; 0 = 3, <0 = none
	Timeout    time.Duration                              // per attempt; default 20s
	MaxBackoff time.Duration                              // cap on one wait; default 30s
	Secrets    []string                                   // key values to redact
	HTTP       *http.Client                               // default: a plain client
	Sleep      func(context.Context, time.Duration) error // tests
}

// Client performs provider requests.
type Client struct {
	o      Options
	hc     *http.Client
	bucket *bucket
	red    Redactor
}

// New returns a Client with defaults filled.
func New(o Options) *Client {
	if o.Burst <= 0 {
		o.Burst = 1
	}
	switch {
	case o.Retries == 0:
		o.Retries = 3
	case o.Retries < 0:
		o.Retries = 0
	}
	if o.Timeout <= 0 {
		o.Timeout = 20 * time.Second
	}
	if o.MaxBackoff <= 0 {
		o.MaxBackoff = 30 * time.Second
	}
	if o.Sleep == nil {
		o.Sleep = sleep
	}
	hc := o.HTTP
	if hc == nil {
		hc = &http.Client{}
	}
	return &Client{o: o, hc: hc, bucket: newBucket(o.Rate, o.Burst), red: NewRedactor(o.Secrets...)}
}

// UserAgent is sent on every request.
func UserAgent() string { return "Skein/" + version.Version }

// Redact masks keys in s.
func (c *Client) Redact(s string) string { return c.red.String(s) }

// GetJSON fetches u and decodes a JSON body into out.
func (c *Client) GetJSON(ctx context.Context, u *url.URL, hdr http.Header, out any) error {
	return c.Do(ctx, u, hdr, func(body io.Reader) error {
		if err := json.NewDecoder(body).Decode(out); err != nil {
			return fmt.Errorf("decode %s: %w", c.red.URL(u), err)
		}
		return nil
	})
}

// Do fetches u and hands a 2xx body to read. Retries happen before read is
// called, so read runs at most once.
func (c *Client) Do(ctx context.Context, u *url.URL, hdr http.Header, read func(io.Reader) error) error {
	var last error
	for attempt := 0; attempt <= c.o.Retries; attempt++ {
		if err := c.bucket.wait(ctx); err != nil {
			return err
		}
		resp, err := c.once(ctx, u, hdr)
		if err == nil && resp.StatusCode < 300 {
			err = read(resp.Body)
			drain(resp)
			return c.red.Error(err)
		}
		wait, retry := c.backoff(attempt, resp, err)
		if err == nil {
			last = &StatusError{Code: resp.StatusCode, URL: c.red.URL(u)}
			drain(resp)
		} else {
			last = fmt.Errorf("GET %s: %w", c.red.URL(u), unwrapURL(err))
		}
		if !retry || attempt == c.o.Retries || ctx.Err() != nil {
			break
		}
		slog.Debug("provider retry", "provider", c.o.Name, "attempt", attempt+1, "wait", wait, "err", c.red.String(last.Error()))
		if err := c.o.Sleep(ctx, wait); err != nil {
			return err
		}
	}
	return c.red.Error(last)
}

func (c *Client) once(ctx context.Context, u *url.URL, hdr http.Header) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(ctx, c.o.Timeout)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		cancel()
		return nil, err
	}
	for k, v := range hdr {
		req.Header[k] = v
	}
	req.Header.Set("User-Agent", UserAgent())
	resp, err := c.hc.Do(req)
	if err != nil {
		cancel()
		return nil, err
	}
	resp.Body = cancelOnClose{resp.Body, cancel}
	return resp, nil
}

// backoff decides whether to retry and how long to wait first.
func (c *Client) backoff(attempt int, resp *http.Response, err error) (time.Duration, bool) {
	if err != nil {
		return c.expo(attempt), !errors.Is(err, context.Canceled)
	}
	if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
		return 0, false
	}
	if d, ok := retryAfter(resp.Header.Get("Retry-After")); ok {
		return min(d, c.o.MaxBackoff), true
	}
	return c.expo(attempt), true
}

func (c *Client) expo(attempt int) time.Duration {
	d := 500 * time.Millisecond << attempt
	d += time.Duration(rand.Int64N(int64(d / 4)))
	return min(d, c.o.MaxBackoff)
}

// retryAfter parses seconds or an HTTP date.
func retryAfter(v string) (time.Duration, bool) {
	if v == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(v); err == nil && n >= 0 {
		return time.Duration(n) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		return max(time.Until(t), 0), true
	}
	return 0, false
}

func unwrapURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err // url.Error's message repeats the full URL
	}
	return err
}

func drain(resp *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c cancelOnClose) Close() error {
	err := c.ReadCloser.Close()
	c.cancel()
	return err
}
