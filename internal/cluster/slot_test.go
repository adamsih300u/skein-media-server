package cluster

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func memberWith(limit int) *member {
	return &member{limits: Config{BackgroundJobs: limit}}
}

func TestSlotsRunAsManyJobsAsTheLimit(t *testing.T) {
	m := memberWith(2)
	started, release := make(chan struct{}), make(chan struct{})
	for range 2 {
		go m.occupy(context.Background(), TaskSpeech, func(context.Context) error {
			started <- struct{}{}
			<-release
			return nil
		})
	}
	<-started
	<-started
	if m.freeFor(TaskMarkers) {
		t.Error("a full worker reports a free slot")
	}
	err := m.occupy(context.Background(), TaskMarkers, func(context.Context) error { return nil })
	if !errors.Is(err, errBusy) {
		t.Errorf("a third job got %v", err)
	}
	m.mu.Lock()
	task := m.taskLocked()
	m.mu.Unlock()
	if task != TaskSpeech {
		t.Errorf("task = %q", task)
	}
	close(release)
}

func TestAWorkerConvertsOneFileAtATime(t *testing.T) {
	m := memberWith(4)
	started, release, ended := make(chan struct{}), make(chan struct{}), make(chan error)
	go func() {
		ended <- m.occupy(context.Background(), TaskConvert, func(context.Context) error {
			close(started)
			<-release
			return nil
		})
	}()
	<-started
	none := func(context.Context) error { return nil }
	if m.freeFor(TaskConvert) {
		t.Error("a converting worker offers to convert another file")
	}
	if err := m.occupy(context.Background(), TaskConvert, none); !errors.Is(err, errBusy) {
		t.Errorf("a second conversion got %v", err)
	}
	if err := m.occupy(context.Background(), TaskMarkers, none); err != nil {
		t.Errorf("an analysis beside the conversion got %v", err)
	}
	close(release)
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	if !m.freeFor(TaskConvert) {
		t.Error("the worker stays closed after its conversion ended")
	}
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

func TestTheWorkerWithTheFewestJobsComesFirst(t *testing.T) {
	pool := NewPool(nil, nil)
	busy := func(n int) map[int]background {
		jobs := map[int]background{}
		for i := range n {
			jobs[i] = background{task: TaskMarkers}
		}
		return jobs
	}
	limits := Config{BackgroundJobs: 4}
	pool.members["1"] = &member{name: "wkr01", limits: limits, running: busy(2)}
	pool.members["2"] = &member{name: "wkr02", limits: limits, running: busy(1)}
	pool.members["3"] = &member{name: "wkr03", limits: limits}
	pool.members["4"] = &member{name: "wkr04", limits: limits, running: busy(4)}
	free, _ := pool.analysts(TaskMarkers, (*member).enabled)
	if got := nameList(free); !slices.Equal(got, []string{"wkr03", "wkr02", "wkr01"}) {
		t.Fatalf("order %v", got)
	}
}
