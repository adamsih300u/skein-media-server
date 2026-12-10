package cluster

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/probe"
)

// fakeProbe answers every file with a one-second duration, or fails.
type fakeProbe struct {
	fail bool
	n    atomic.Int32
}

func (f *fakeProbe) Probe(_ context.Context, _ string) (probe.Result, error) {
	f.n.Add(1)
	if f.fail {
		return probe.Result{}, errors.New("no such file")
	}
	ms := int64(1000)
	return probe.Result{DurationMs: &ms}, nil
}

// joinProber starts a worker whose probe engine is pr.
func joinProber(t *testing.T, pool *Pool, srvURL, name string, eng *fakeEngine, pr probe.Engine) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go Dialer{APIURL: srvURL, Key: testKey, Name: name, ID: name, Handler: Handler(eng, eng, hear.Engine(nil), pr, nil, func(Config) {})}.Run(ctx)
	waitFor(t, func() bool {
		for _, w := range pool.All() {
			if w.Name == name && w.Status.Encoder != "" {
				return true
			}
		}
		return false
	})
}

func TestProbeRunsOnIdleWorker(t *testing.T) {
	pool, srv := api(t)
	remote, local := &fakeProbe{}, &fakeProbe{}
	joinProber(t, pool, srv.URL, "gar", &fakeEngine{id: "p"}, remote)
	r, err := Prober{Pool: pool, Local: local}.Probe(context.Background(), "/x.mkv")
	if err != nil || r.DurationMs == nil || remote.n.Load() != 1 || local.n.Load() != 0 {
		t.Fatalf("err %v remote %d local %d", err, remote.n.Load(), local.n.Load())
	}
}

func TestProbeFallsBackWhenWorkerBusyOrAbsent(t *testing.T) {
	pool, srv := api(t)
	local := &fakeProbe{}
	if _, err := (Prober{Pool: pool, Local: local}).Probe(context.Background(), "/x.mkv"); err != nil || local.n.Load() != 1 {
		t.Fatalf("no workers: err %v local %d", err, local.n.Load())
	}
	remote := &fakeProbe{}
	joinProber(t, pool, srv.URL, "gar", &fakeEngine{id: "p", active: 1}, remote)
	if _, err := (Prober{Pool: pool, Local: local}).Probe(context.Background(), "/x.mkv"); err != nil || remote.n.Load() != 0 || local.n.Load() != 2 {
		t.Fatalf("busy worker: err %v remote %d local %d", err, remote.n.Load(), local.n.Load())
	}
}

func TestProbeRetriesLocallyWhenWorkerFails(t *testing.T) {
	pool, srv := api(t)
	remote, local := &fakeProbe{fail: true}, &fakeProbe{}
	joinProber(t, pool, srv.URL, "gar", &fakeEngine{id: "p"}, remote)
	if _, err := (Prober{Pool: pool, Local: local}).Probe(context.Background(), "/x.mkv"); err != nil || remote.n.Load() != 1 || local.n.Load() != 1 {
		t.Fatalf("err %v remote %d local %d", err, remote.n.Load(), local.n.Load())
	}
}
