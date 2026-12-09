package cluster

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// memDir is a Directory in memory.
type memDir struct {
	mu      sync.Mutex
	workers []Worker
	bound   map[string]string
}

func (d *memDir) Report(context.Context, Worker) error   { return nil }
func (d *memDir) Live(context.Context) ([]Worker, error) { return d.workers, nil }
func (d *memDir) Bind(_ context.Context, s, w string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.bound[s] = w
	return nil
}
func (d *memDir) Holder(_ context.Context, s string) (Worker, bool, error) {
	for _, w := range d.workers {
		if w.ID == d.bound[s] {
			return w, true, nil
		}
	}
	return Worker{}, false, nil
}

// fakeEngine records calls and answers with a fixed session.
type fakeEngine struct {
	id     string
	active int
	began  int
}

func (f *fakeEngine) Active() int { return f.active }
func (f *fakeEngine) Begin(context.Context, transcode.Owner, transcode.Source, playback.Plan, float64) (string, error) {
	f.began++
	return f.id, nil
}
func (f *fakeEngine) Serve(w http.ResponseWriter, _ *http.Request, o transcode.Owner, id, name string) {
	_, _ = io.WriteString(w, strings.Join([]string{o.User, o.Item, id, name}, "|"))
}

func TestWorkerSessionRoundTrip(t *testing.T) {
	eng := &fakeEngine{id: "abc"}
	srv := httptest.NewServer(Handler(eng, "s3cret"))
	defer srv.Close()
	dir := &memDir{workers: []Worker{{ID: "pi1", URL: srv.URL}}, bound: map[string]string{}}
	r := NewRouter(dir, nil, "s3cret")
	owner := transcode.Owner{User: "u1", Item: "i1"}

	id, err := r.Begin(context.Background(), owner, transcode.Source{Path: "/m/a.mkv", DurationMs: 1000}, playback.Plan{Mode: playback.Transcode}, 0)
	if err != nil || id != "abc" {
		t.Fatalf("Begin = %q, %v", id, err)
	}
	rec := httptest.NewRecorder()
	r.Serve(rec, httptest.NewRequest("GET", "/x", nil), owner, id, "seg00001.m4s")
	if got := rec.Body.String(); got != "u1|i1|abc|seg00001.m4s" {
		t.Fatalf("worker saw %q", got)
	}
}

func TestWrongSecretIsRefused(t *testing.T) {
	srv := httptest.NewServer(Handler(&fakeEngine{id: "abc"}, "right"))
	defer srv.Close()
	dir := &memDir{workers: []Worker{{ID: "pi1", URL: srv.URL}}, bound: map[string]string{}}
	_, err := NewRouter(dir, nil, "wrong").Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0)
	if err == nil {
		t.Fatal("a wrong secret started a session")
	}
}

func TestNoWorkerAndNoLocalFails(t *testing.T) {
	_, err := NewRouter(&memDir{bound: map[string]string{}}, nil, "s").Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0)
	if err != ErrNoWorker {
		t.Fatalf("err = %v, want ErrNoWorker", err)
	}
}

func TestBusyLocalHandsOffToWorker(t *testing.T) {
	remote := &fakeEngine{id: "r1"}
	srv := httptest.NewServer(Handler(remote, "s"))
	defer srv.Close()
	local := &fakeEngine{id: "l1", active: 3}
	dir := &memDir{workers: []Worker{{ID: "pi1", URL: srv.URL, Active: 1}}, bound: map[string]string{}}
	id, err := NewRouter(dir, local, "s").Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0)
	if err != nil || id != "r1" || local.began != 0 {
		t.Fatalf("id=%q err=%v local began=%d", id, err, local.began)
	}
}

func TestDeadWorkerFallsBackToLocal(t *testing.T) {
	local := &fakeEngine{id: "l1", active: 5}
	dir := &memDir{workers: []Worker{{ID: "pi1", URL: "http://127.0.0.1:1"}}, bound: map[string]string{}}
	id, err := NewRouter(dir, local, "s").Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0)
	if err != nil || id != "l1" {
		t.Fatalf("id=%q err=%v", id, err)
	}
}

// recDir records the reports it gets.
type recDir struct {
	memDir
	got []Worker
}

func (d *recDir) Report(_ context.Context, w Worker) error { d.got = append(d.got, w); return nil }

func TestWorkerReportsOverHTTP(t *testing.T) {
	dir := &recDir{}
	cfg := func(context.Context) (Config, error) { return Config{AheadSeconds: 90, Encoder: "software"}, nil }
	srv := httptest.NewServer(Registry(dir, "s", cfg))
	defer srv.Close()

	var got Config
	w := Worker{ID: "pi1", URL: "http://192.168.80.80:8096", Encoder: "h264_rkmpp", Active: 2}
	if err := NewRemote(srv.URL, "s", func(c Config) { got = c }).Send(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	if len(dir.got) != 1 || dir.got[0] != w {
		t.Fatalf("recorded %+v", dir.got)
	}
	if got != (Config{AheadSeconds: 90, Encoder: "software"}) {
		t.Fatalf("worker got settings %+v", got)
	}
}

func TestReportWithWrongSecretOrBadURLIsRefused(t *testing.T) {
	dir := &recDir{}
	cfg := func(context.Context) (Config, error) { return Config{}, nil }
	srv := httptest.NewServer(Registry(dir, "s", cfg))
	defer srv.Close()

	if err := NewRemote(srv.URL, "nope", nil).Send(context.Background(), Worker{ID: "a", URL: "http://x:1"}); err == nil {
		t.Fatal("a wrong secret was accepted")
	}
	if err := NewRemote(srv.URL, "s", nil).Send(context.Background(), Worker{ID: "a", URL: "file:///etc"}); err == nil {
		t.Fatal("a non-http worker URL was accepted")
	}
	if len(dir.got) != 0 {
		t.Fatalf("recorded %+v", dir.got)
	}
}
