package cluster

import (
	"context"
	"errors"
	"testing"
)

func memberWith(limit int) *member {
	return &member{limits: Config{BackgroundJobs: limit}}
}

func TestSlotsRunAsManyJobsAsTheLimit(t *testing.T) {
	m := memberWith(2)
	started, release := make(chan struct{}), make(chan struct{})
	for range 2 {
		go m.occupy(context.Background(), TaskConvert, func(context.Context) error {
			started <- struct{}{}
			<-release
			return nil
		})
	}
	<-started
	<-started
	if m.freeForAnalysis() {
		t.Error("a full worker reports a free slot")
	}
	err := m.occupy(context.Background(), TaskMarkers, func(context.Context) error { return nil })
	if !errors.Is(err, errBusy) {
		t.Errorf("a third job got %v", err)
	}
	m.mu.Lock()
	task := m.taskLocked()
	m.mu.Unlock()
	if task != TaskConvert {
		t.Errorf("task = %q", task)
	}
	close(release)
}

func TestAVideoStopsEveryBackgroundJob(t *testing.T) {
	m := memberWith(2)
	started := make(chan struct{})
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			errs <- m.occupy(context.Background(), TaskSpeech, func(ctx context.Context) error {
				started <- struct{}{}
				<-ctx.Done()
				return ctx.Err()
			})
		}()
	}
	<-started
	<-started
	m.yieldAnalysis()
	for range 2 {
		if err := <-errs; !errors.Is(err, errYielded) {
			t.Errorf("got %v", err)
		}
	}
}

func TestOneSlotIsTheDefault(t *testing.T) {
	m := memberWith(0)
	m.mu.Lock()
	n := m.slots()
	m.mu.Unlock()
	if n != 1 {
		t.Errorf("slots = %d", n)
	}
}

func TestLiveLimitComesFromTheServerOrTheOverride(t *testing.T) {
	m := &member{limits: Override{MaxSessions: 3}.Apply(Config{LiveTranscodes: 5})}
	m.status.Active = 3
	if m.eligible() {
		t.Error("a worker at its override limit takes a video")
	}
	m = &member{limits: Override{}.Apply(Config{LiveTranscodes: 2})}
	m.status.Active = 1
	if !m.eligible() {
		t.Error("a worker under the server limit refuses a video")
	}
	m.status.Active = 2
	if m.eligible() {
		t.Error("a worker at the server limit takes a video")
	}
}
