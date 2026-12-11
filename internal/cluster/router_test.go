package cluster

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// fakeEngine records calls and answers with a fixed session.
type fakeEngine struct {
	id     string
	active int
	began  int
}

func (f *fakeEngine) Active() int     { return f.active }
func (f *fakeEngine) Encoder() string { return "fake-enc" }
func (f *fakeEngine) Begin(context.Context, transcode.Owner, transcode.Source, playback.Plan, float64) (string, error) {
	f.began++
	return f.id, nil
}
func (f *fakeEngine) Serve(w http.ResponseWriter, _ *http.Request, o transcode.Owner, id, name string) {
	_, _ = io.WriteString(w, strings.Join([]string{o.User, o.Item, id, name}, "|"))
}

const testKey = "worker-key"

var testKeyID = uuid.MustParse("6f1c1f0e-0000-4000-8000-000000000001")

// api starts an api process's side of the connection.
func api(t *testing.T) (*Pool, *httptest.Server) {
	t.Helper()
	pool := NewPool(
		func(_ context.Context, key string) (uuid.UUID, error) {
			if key != testKey {
				return uuid.Nil, errors.New("no")
			}
			return testKeyID, nil
		},
		func(context.Context) (Config, error) { return Config{AheadSeconds: 90, Encoder: "software"}, nil },
	)
	mux := http.NewServeMux()
	mux.Handle(ConnectPath, pool)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return pool, srv
}

// join starts a worker that dials srv and returns once the pool lists it.
func join(t *testing.T, pool *Pool, srv *httptest.Server, name string, eng *fakeEngine, got *atomic.Pointer[Config]) context.CancelFunc {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	d := Dialer{APIURL: srv.URL, Key: testKey, Name: name, ID: name, Handler: Handler(eng, eng, Engines{}, nil, func(c Config) { got.Store(&c) })}
	go d.Run(ctx)
	waitFor(t, func() bool {
		for _, w := range pool.All() {
			if w.Name == name && w.Status.Encoder != "" {
				return true
			}
		}
		return false
	})
	return cancel
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out")
}

func TestWorkerJoinsAndRunsASession(t *testing.T) {
	pool, srv := api(t)
	eng := &fakeEngine{id: "abc"}
	var cfg atomic.Pointer[Config]
	join(t, pool, srv, "pi1", eng, &cfg)

	if c := cfg.Load(); c == nil || c.AheadSeconds != 90 || c.Encoder != "software" {
		t.Fatalf("settings not pushed: %+v", c)
	}
	r := NewRouter(pool, nil)
	id, err := r.Begin(context.Background(), transcode.Owner{User: "u", Item: "i"}, transcode.Source{}, playback.Plan{}, 0)
	if err != nil || id != "abc" || eng.began != 1 {
		t.Fatalf("begin: %q %v began=%d", id, err, eng.began)
	}
	rec := httptest.NewRecorder()
	r.Serve(rec, httptest.NewRequest("GET", "/seg", nil), transcode.Owner{User: "u", Item: "i"}, "abc", "seg0.ts")
	if rec.Code != 200 || rec.Body.String() != "u|i|abc|seg0.ts" {
		t.Fatalf("serve: %d %q", rec.Code, rec.Body.String())
	}
}

func TestSameNameGetsANumber(t *testing.T) {
	pool, srv := api(t)
	var cfg atomic.Pointer[Config]
	for i := range 2 {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		d := Dialer{APIURL: srv.URL, Key: testKey, Name: "pi", ID: strconv.Itoa(i), Handler: Handler(&fakeEngine{}, &fakeEngine{}, Engines{}, nil, func(c Config) { cfg.Store(&c) })}
		go d.Run(ctx)
	}
	waitFor(t, func() bool { return len(pool.All()) == 2 })
	names := pool.All()
	if names[0].Name != "pi" || names[1].Name != "pi-2" {
		t.Fatalf("names: %+v", names)
	}
}

func TestWrongKeyIsRefused(t *testing.T) {
	_, srv := api(t)
	d := Dialer{APIURL: srv.URL, Key: "nope", Name: "x", Handler: http.NotFoundHandler()}
	if err := d.once(context.Background()); !errors.Is(err, ErrKeyRefused) {
		t.Fatalf("got %v", err)
	}
}

func TestNoWorkerNoLocal(t *testing.T) {
	pool, _ := api(t)
	_, err := NewRouter(pool, nil).Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0)
	if !errors.Is(err, ErrNoWorker) {
		t.Fatalf("got %v", err)
	}
}

func TestBusyLocalHandsOff(t *testing.T) {
	pool, srv := api(t)
	eng := &fakeEngine{id: "w"}
	var cfg atomic.Pointer[Config]
	join(t, pool, srv, "pi1", eng, &cfg)
	local := &fakeEngine{id: "l", active: 3}
	id, err := NewRouter(pool, local).Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0)
	if err != nil || id != "w" || local.began != 0 {
		t.Fatalf("got %q %v local=%d", id, err, local.began)
	}
}

func TestDroppedWorkerAnswers502AndLocalTakesOver(t *testing.T) {
	pool, srv := api(t)
	var cfg atomic.Pointer[Config]
	leave := join(t, pool, srv, "pi1", &fakeEngine{id: "w"}, &cfg)
	local := &fakeEngine{id: "l"}
	r := NewRouter(pool, local)
	if id, _ := r.Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0); id != "w" {
		t.Fatalf("worker should win a tie: %q", id)
	}
	leave()
	waitFor(t, func() bool { return len(pool.All()) == 0 })
	rec := httptest.NewRecorder()
	r.Serve(rec, httptest.NewRequest("GET", "/seg", nil), transcode.Owner{}, "w", "seg0.ts")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("serve after drop: %d", rec.Code)
	}
	if id, _ := r.Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0); id != "l" {
		t.Fatalf("local should take over: %q", id)
	}
}
