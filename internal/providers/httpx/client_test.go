package httpx

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func noSleep(context.Context, time.Duration) error { return nil }

func TestRetries429HonoursRetryAfter(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.UserAgent(), "Skein/") {
			t.Errorf("user agent %q", r.UserAgent())
		}
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	var waited []time.Duration
	c := New(Options{Sleep: func(_ context.Context, d time.Duration) error { waited = append(waited, d); return nil }})
	u, _ := url.Parse(srv.URL)
	var out struct{ OK bool }
	if err := c.GetJSON(context.Background(), u, nil, &out); err != nil || !out.OK {
		t.Fatalf("err %v out %+v", err, out)
	}
	if calls.Load() != 2 || len(waited) != 1 || waited[0] != 7*time.Second {
		t.Fatalf("calls %d waited %v", calls.Load(), waited)
	}
}

func TestNoRetryOn404AndTypedError(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	c := New(Options{Sleep: noSleep})
	u, _ := url.Parse(srv.URL)
	err := c.GetJSON(context.Background(), u, nil, &struct{}{})
	if !errors.Is(err, ErrNotFound) || calls.Load() != 1 {
		t.Fatalf("err %v calls %d", err, calls.Load())
	}
}

func TestRedactsKeysInErrors(t *testing.T) {
	const key, client = "sekrit-project-key", "sekrit-personal"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	c := New(Options{Secrets: []string{key, client}, Retries: -1})
	u, _ := url.Parse(srv.URL + "/movie/1?api_key=" + key + "&client_key=" + client)
	err := c.GetJSON(context.Background(), u, http.Header{"Authorization": {"Bearer " + key}}, &struct{}{})
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("want unauthorized, got %v", err)
	}
	if strings.Contains(err.Error(), key) || strings.Contains(err.Error(), client) {
		t.Fatalf("key leaked: %v", err)
	}
	// A transport error carries the URL too.
	u2, _ := url.Parse("http://127.0.0.1:1/x?api_key=" + key)
	err = c.GetJSON(context.Background(), u2, nil, &struct{}{})
	if err == nil || strings.Contains(err.Error(), key) {
		t.Fatalf("key leaked or no error: %v", err)
	}
}
