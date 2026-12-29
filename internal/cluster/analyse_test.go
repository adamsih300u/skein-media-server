package cluster

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
	"github.com/adamsih300u/skein/internal/markers"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// fakeMarkers answers every file with credits at 90 seconds. With hold set it
// waits until it is stopped, like a long scan.
type fakeMarkers struct {
	hold bool
	done atomic.Int32
}

func (f *fakeMarkers) Ready(context.Context) bool { return true }
func (f *fakeMarkers) Analyse(ctx context.Context, _ markers.Request) (markers.Reply, error) {
	f.done.Add(1)
	if f.hold {
		<-ctx.Done()
		return markers.Reply{}, ctx.Err()
	}
	at := int64(90_000)
	return markers.Reply{Node: "local", CreditsAtMs: &at}, nil
}

func joinMarkers(t *testing.T, pool *Pool, srvURL, name string, eng *fakeEngine, e Engines) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go Dialer{APIURL: srvURL, Key: testKey, Name: name, ID: name, Handler: Handler(eng, eng, e, nil, func(Config) {})}.Run(ctx)
	waitFor(t, func() bool {
		for _, w := range pool.All() {
			if w.Name == name && w.Status.Encoder != "" {
				return true
			}
		}
		return false
	})
}

var credits = markers.Request{Op: markers.Credits, Path: "/x.mkv", DurationMs: 2_400_000}

func TestAnalysePicksAmd64First(t *testing.T) {
	pool := NewPool(nil, nil)
	pool.members["a"] = &member{name: "a-pi", status: Status{Arch: "arm64"}}
	pool.members["b"] = &member{name: "b-pi", status: Status{Arch: "arm64"}}
	pool.members["z"] = &member{name: "z-gar", status: Status{Arch: "amd64"}}
	free, any := pool.analysts(TaskMarkers, (*member).enabled)
	if !any || len(free) != 3 || free[0].name != "z-gar" || free[1].name != "a-pi" {
		t.Fatalf("order %v", nameList(free))
	}
	pool.members["z"].status.Active = 1
	if free, _ = pool.analysts(TaskMarkers, (*member).enabled); free[0].name != "a-pi" || len(free) != 2 {
		t.Fatalf("a worker with a video was offered: %v", nameList(free))
	}
	pool.members["a"].override.Disabled = true
	if free, _ = pool.analysts(TaskMarkers, (*member).enabled); len(free) != 1 || free[0].name != "b-pi" {
		t.Fatalf("a disabled worker was offered: %v", nameList(free))
	}
}

func nameList(ms []*member) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.name
	}
	return out
}

func TestAnalyseRunsOnWorker(t *testing.T) {
	pool, srv := api(t)
	wm, local := &fakeMarkers{}, &fakeMarkers{}
	joinMarkers(t, pool, srv.URL, "gar", &fakeEngine{id: "s"}, Engines{Markers: wm})
	rep, err := Analyser{Pool: pool, Local: local}.Analyse(context.Background(), credits)
	if err != nil || rep.Node != "gar" || rep.CreditsAtMs == nil || *rep.CreditsAtMs != 90_000 || wm.done.Load() != 1 || local.done.Load() != 0 {
		t.Fatalf("reply %+v err %v worker %d local %d", rep, err, wm.done.Load(), local.done.Load())
	}
}

func TestAnalyseWaitsForBusyWorker(t *testing.T) {
	pool, srv := api(t)
	joinMarkers(t, pool, srv.URL, "gar", &fakeEngine{id: "s", active: 1}, Engines{Markers: &fakeMarkers{}})
	local := &fakeMarkers{}
	a := Analyser{Pool: pool, Local: local}
	if a.Ready(context.Background()) {
		t.Fatal("ready while the only worker plays a video")
	}
	if _, err := a.Analyse(context.Background(), credits); !errors.Is(err, markers.ErrMoved) || local.done.Load() != 0 {
		t.Fatalf("err %v, local ran %d", err, local.done.Load())
	}
}

func TestAnalyseFallsBackOnlyWithoutWorkers(t *testing.T) {
	pool, _ := api(t)
	local := &fakeMarkers{}
	a := Analyser{Pool: pool, Local: local}
	if !a.Ready(context.Background()) {
		t.Fatal("not ready with a local engine and no workers")
	}
	if _, err := a.Analyse(context.Background(), credits); err != nil || local.done.Load() != 1 {
		t.Fatalf("err %v, local ran %d", err, local.done.Load())
	}
	if _, err := (Analyser{Pool: pool}).Analyse(context.Background(), credits); !errors.Is(err, markers.ErrMoved) {
		t.Fatalf("no engine at all gave %v", err)
	}
}

func TestVideoStopsAnalysis(t *testing.T) {
	pool, srv := api(t)
	wm := &fakeMarkers{hold: true}
	joinMarkers(t, pool, srv.URL, "gar", &fakeEngine{id: "s"}, Engines{Markers: wm})
	a := Analyser{Pool: pool}
	done := make(chan error, 1)
	go func() { _, err := a.Analyse(context.Background(), credits); done <- err }()
	waitFor(t, func() bool { return wm.done.Load() == 1 })
	if _, err := NewRouter(pool, nil).Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, markers.ErrMoved) {
			t.Fatalf("stopped with %v, want the file to wait", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("analysis kept running after a video started")
	}
	if a.Ready(context.Background()) {
		t.Fatal("the worker takes analysis again at once")
	}
}

func TestSpeechAndMarkersShareTheSlot(t *testing.T) {
	pool, srv := api(t)
	sp := &fakeSpeech{hold: true}
	joinMarkers(t, pool, srv.URL, "gar", &fakeEngine{id: "s"}, Engines{Speech: sp, Markers: &fakeMarkers{}})
	go Hearer{Pool: pool}.Hear(context.Background(), hear.Request{Path: "/x.mkv"}, hear.Sink{Word: func(langfilter.Heard) {}})
	waitFor(t, func() bool { return sp.heard.Load() == 1 })
	a := Analyser{Pool: pool}
	if a.Ready(context.Background()) {
		t.Fatal("markers ran beside a title being heard")
	}
}
