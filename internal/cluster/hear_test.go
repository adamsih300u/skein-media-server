package cluster

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// fakeSpeech hears a file by sending one word. With hold set it then waits
// until it is stopped, like a long film.
type fakeSpeech struct {
	hold  bool
	heard atomic.Int32
}

func (f *fakeSpeech) Ready(context.Context) bool { return true }
func (f *fakeSpeech) Hear(ctx context.Context, _ hear.Request, sink hear.Sink) error {
	f.heard.Add(1)
	sink.Word(langfilter.Heard{StartMs: 1000, EndMs: 1200, Text: "word", Prob: 0.9})
	if f.hold {
		<-ctx.Done()
		return ctx.Err()
	}
	return nil
}

// joinSpeech starts a worker that has a speech engine.
func joinSpeech(t *testing.T, pool *Pool, srvURL, name string, eng *fakeEngine, sp hear.Engine) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var got atomic.Pointer[Config]
	d := Dialer{APIURL: srvURL, Key: testKey, Name: name, ID: name, Handler: Handler(eng, eng, Engines{Speech: sp}, nil, func(c Config) { got.Store(&c) })}
	go d.Run(ctx)
	waitFor(t, func() bool {
		for _, w := range pool.All() {
			if w.Name == name && w.Status.Encoder != "" {
				return true
			}
		}
		return false
	})
}

func TestHearOnWorker(t *testing.T) {
	pool, srv := api(t)
	sp := &fakeSpeech{}
	joinSpeech(t, pool, srv.URL, "gar", &fakeEngine{id: "s"}, sp)
	local := &fakeSpeech{}
	var node string
	var words int
	err := Hearer{Pool: pool, Local: local}.Hear(context.Background(), hear.Request{Path: "/x.mkv"}, hear.Sink{
		Start: func(n string) { node = n },
		Word:  func(langfilter.Heard) { words++ },
	})
	if err != nil || node != "gar" || words != 1 || sp.heard.Load() != 1 || local.heard.Load() != 0 {
		t.Fatalf("err %v node %q words %d worker %d local %d", err, node, words, sp.heard.Load(), local.heard.Load())
	}
}

func TestHearWaitsForBusyWorker(t *testing.T) {
	pool, srv := api(t)
	joinSpeech(t, pool, srv.URL, "gar", &fakeEngine{id: "s", active: 1}, &fakeSpeech{})
	local := &fakeSpeech{}
	h := Hearer{Pool: pool, Local: local}
	if h.Ready(context.Background()) {
		t.Fatal("ready while the only worker with speech plays a video")
	}
	if !h.Present(context.Background()) {
		t.Fatal("a busy worker with speech is still connected")
	}
	err := h.Hear(context.Background(), hear.Request{Path: "/x.mkv"}, hear.Sink{Word: func(langfilter.Heard) {}})
	if !errors.Is(err, hear.ErrMoved) || local.heard.Load() != 0 {
		t.Fatalf("err %v, local heard %d", err, local.heard.Load())
	}
}

func TestHearFallsBackWithoutWorkers(t *testing.T) {
	pool, _ := api(t)
	local := &fakeSpeech{}
	h := Hearer{Pool: pool, Local: local}
	if !h.Ready(context.Background()) {
		t.Fatal("not ready with a local engine and no workers")
	}
	if err := h.Hear(context.Background(), hear.Request{Path: "/x.mkv"}, hear.Sink{Word: func(langfilter.Heard) {}}); err != nil || local.heard.Load() != 1 {
		t.Fatalf("err %v, local heard %d", err, local.heard.Load())
	}
}

func TestPresentIsFalseWithoutAnyEngine(t *testing.T) {
	pool, _ := api(t)
	if (Hearer{Pool: pool}).Present(context.Background()) {
		t.Fatal("present with no worker and no local engine")
	}
}

func TestVideoStopsSpeech(t *testing.T) {
	pool, srv := api(t)
	sp := &fakeSpeech{hold: true}
	joinSpeech(t, pool, srv.URL, "gar", &fakeEngine{id: "s"}, sp)
	h := Hearer{Pool: pool}
	done := make(chan error, 1)
	go func() {
		done <- h.Hear(context.Background(), hear.Request{Path: "/x.mkv"}, hear.Sink{Word: func(langfilter.Heard) {}})
	}()
	waitFor(t, func() bool { return sp.heard.Load() == 1 })
	if _, err := NewRouter(pool, nil).Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, hear.ErrMoved) {
			t.Fatalf("stopped with %v, want the title to wait", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("speech kept running after a video started")
	}
	if h.Ready(context.Background()) {
		t.Fatal("the worker takes speech again at once")
	}
}
