package cluster

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/tcconfig"
	"github.com/adamsih300u/skein/internal/transcode"
)

// memStore is Overrides in memory.
type memStore struct {
	mu   sync.Mutex
	rows map[string]Stored
}

func newMem() *memStore { return &memStore{rows: map[string]Stored{}} }

func (s *memStore) Touch(_ context.Context, id, name string, key uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.rows[id]
	r.ID, r.Name, r.SeenAt, r.KeyID = id, name, time.Now(), key
	s.rows[id] = r
	return nil
}
func (s *memStore) Get(_ context.Context, id string) (Override, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows[id].Override, nil
}
func (s *memStore) List(context.Context) ([]Stored, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Stored
	for _, r := range s.rows {
		out = append(out, r)
	}
	return out, nil
}
func (s *memStore) Save(_ context.Context, id string, o Override) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rows[id]
	if !ok {
		return ErrUnknownWorker
	}
	r.Override = o
	s.rows[id] = r
	return nil
}
func (s *memStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rows[id]; !ok {
		return ErrUnknownWorker
	}
	delete(s.rows, id)
	return nil
}

// reporting is a worker report with one working Rockchip encoder.
func reporting() ReportFunc {
	return func(context.Context) (hwenc.Report, error) {
		return hwenc.Report{Version: "9.1", Codecs: []hwenc.CodecReport{{Codec: "h264", Encoders: []hwenc.Result{
			{Encoder: hwenc.Encoder{Name: "h264_rkmpp", Codec: "h264", Family: hwenc.Rockchip}, Status: hwenc.Ready},
		}}}}, nil
	}
}

func TestWorkerReportsItsEncoders(t *testing.T) {
	pool, srv := api(t)
	pool.Overrides = newMem()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var cfg atomic.Pointer[Config]
	eng := &fakeEngine{id: "a"}
	go Dialer{APIURL: srv.URL, Key: testKey, Name: "pi", ID: "id1", Handler: Handler(eng, eng, Engines{}, reporting(), func(c Config) { cfg.Store(&c) })}.Run(ctx)
	waitFor(t, func() bool {
		all := pool.All()
		return len(all) == 1 && all[0].Report != nil && all[0].Report.Version == "9.1"
	})
	if all := pool.All(); all[0].ID != "id1" || all[0].Name != "pi" {
		t.Fatalf("identity: %+v", all[0])
	}
}

func TestOverrideReachesWorkerAndRouter(t *testing.T) {
	pool, srv := api(t)
	store := newMem()
	pool.Overrides = store
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var cfg atomic.Pointer[Config]
	eng := &fakeEngine{id: "a"}
	go Dialer{APIURL: srv.URL, Key: testKey, Name: "pi", ID: "id1", Handler: Handler(eng, eng, Engines{}, reporting(), func(c Config) { cfg.Store(&c) })}.Run(ctx)
	waitFor(t, func() bool { all := pool.All(); return len(all) == 1 && all[0].Report != nil })

	if err := pool.Save(ctx, "id1", Override{Encoder: "h264_rkmpp", AheadSeconds: 120}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { c := cfg.Load(); return c != nil && c.Encoder == "h264_rkmpp" && c.AheadSeconds == 120 })

	if err := pool.Save(ctx, "id1", Override{Encoder: "h264_nvenc"}); !errors.Is(err, tcconfig.ErrInvalid) {
		t.Fatalf("an encoder the worker lacks should be refused: %v", err)
	}
	if err := pool.Save(ctx, "nobody", Override{}); !errors.Is(err, ErrUnknownWorker) {
		t.Fatalf("unknown worker: %v", err)
	}

	// Disabled: no new videos. Capped: none past the cap.
	r := NewRouter(pool, nil)
	begin := func() error {
		_, err := r.Begin(ctx, transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0)
		return err
	}
	if err := pool.Save(ctx, "id1", Override{Disabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := begin(); !errors.Is(err, ErrNoWorker) {
		t.Fatalf("disabled worker took a video: %v", err)
	}
	eng.active = 1
	if err := pool.Save(ctx, "id1", Override{MaxSessions: 1}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return pool.All()[0].Status.Active == 1 })
	if err := begin(); !errors.Is(err, ErrNoWorker) {
		t.Fatalf("worker at its cap took a video: %v", err)
	}
	if err := pool.Save(ctx, "id1", Override{MaxSessions: 2}); err != nil {
		t.Fatal(err)
	}
	if err := begin(); err != nil {
		t.Fatalf("worker under its cap refused: %v", err)
	}
}

func TestOfflineWorkerIsListedAndForgotten(t *testing.T) {
	pool, srv := api(t)
	store := newMem()
	pool.Overrides = store
	_ = store.Touch(context.Background(), "gone", "old-pi", uuid.Nil)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	eng := &fakeEngine{id: "a"}
	go Dialer{APIURL: srv.URL, Key: testKey, Name: "pi", ID: "here", Handler: Handler(eng, eng, Engines{}, nil, func(Config) {})}.Run(ctx)
	waitFor(t, func() bool { return len(pool.All()) == 1 })

	list, err := pool.List(ctx)
	if err != nil || len(list) != 2 || !list[0].Online || list[1].Online || list[1].Name != "old-pi" {
		t.Fatalf("list: %+v %v", list, err)
	}
	if err := pool.Forget(ctx, "here"); !errors.Is(err, ErrOnline) {
		t.Fatalf("forget a connected worker: %v", err)
	}
	if err := pool.Forget(ctx, "gone"); err != nil {
		t.Fatal(err)
	}
}

func TestOverrideValidate(t *testing.T) {
	good := []Override{{}, {Encoder: "software", AheadSeconds: 60, MaxSessions: 2}, {Disabled: true}}
	for _, o := range good {
		if err := o.Validate(); err != nil {
			t.Errorf("%+v: %v", o, err)
		}
	}
	bad := []Override{{Encoder: "nonsense"}, {AheadSeconds: 5}, {AheadSeconds: 9999}, {MaxSessions: -1}, {MaxSessions: 65}}
	for _, o := range bad {
		if err := o.Validate(); !errors.Is(err, tcconfig.ErrInvalid) {
			t.Errorf("%+v: want invalid, got %v", o, err)
		}
	}
}
