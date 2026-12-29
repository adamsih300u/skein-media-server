package cluster

import (
	"context"
	"errors"
	"sort"
	"time"
)

// analysisPause is how long a worker stays free of analysis after a video
// starts on it. The worker's own count of videos reaches the api process later.
const analysisPause = PollEvery + 2*time.Second

// What holds a worker's analysis slot. The admin sees these names.
const (
	TaskConvert = "convert" // a file conversion (ADR 0074)
	TaskMarkers = "markers" // intro and credit detection
	TaskSpeech  = "speech"  // language filter listening
)

// maxConversions is how many files a worker converts at once, whatever its
// background job limit (ADR 0096).
const maxConversions = 1

var (
	errBusy    = errors.New("the worker is busy")
	errYielded = errors.New("a video started on the worker")
)

// analysts lists the connected workers that pass offers, and which of them
// are free for task now. AMD64 workers come first, then others, then by name.
func (p *Pool) analysts(task string, offers func(*member) bool) (free []*member, any bool) {
	var all []*member
	for _, m := range p.live() {
		if offers(m) {
			all = append(all, m)
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i].load().Arch == "amd64", all[j].load().Arch == "amd64"
		if a != b {
			return a
		}
		return all[i].name < all[j].name
	})
	for _, m := range all {
		if m.freeFor(task) {
			free = append(free, m)
		}
	}
	return free, len(all) > 0
}

// enabled reports whether the admin has left the worker on.
func (m *member) enabled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return !m.override.Disabled
}

// background is one piece of work holding one of a worker's slots.
type background struct {
	task string // a Task constant
	stop context.CancelFunc
}

// slots is how many background jobs the worker runs at once: its own limit,
// else the server's, never less than 1 (ADR 0083). The caller holds m.mu.
func (m *member) slots() int { return max(m.limits.BackgroundJobs, 1) }

// taskLocked names what the worker is busy with. A conversion is named first.
// The caller holds m.mu.
func (m *member) taskLocked() string {
	name := ""
	for _, j := range m.running {
		if j.task == TaskConvert {
			return j.task
		}
		if name == "" || j.task < name {
			name = j.task
		}
	}
	return name
}

// freeFor reports whether the worker can take a background job of this kind.
func (m *member) freeFor(task string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.freeLocked(task)
}

// freeLocked is freeFor for a caller that holds m.mu: no video, a slot free,
// and for a conversion, no other conversion.
func (m *member) freeLocked(task string) bool {
	if m.status.Active > 0 || len(m.running) >= m.slots() || !time.Now().After(m.analysisAfter) {
		return false
	}
	return task != TaskConvert || m.countLocked(TaskConvert) < maxConversions
}

// countLocked is how many jobs of this kind run on the worker. The caller
// holds m.mu.
func (m *member) countLocked(task string) int {
	n := 0
	for _, j := range m.running {
		if j.task == task {
			n++
		}
	}
	return n
}

// yieldAnalysis stops all background work, because a video is about to start
// on the worker. Videos come first.
func (m *member) yieldAnalysis() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.analysisAfter = time.Now().Add(analysisPause)
	for _, j := range m.running {
		j.stop()
	}
}

// occupy runs work in a free slot of the worker. It returns errBusy when the
// worker cannot take the task now, and errYielded when a video stopped the work.
func (m *member) occupy(parent context.Context, task string, work func(context.Context) error) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()
	m.mu.Lock()
	if !m.freeLocked(task) {
		m.mu.Unlock()
		return errBusy
	}
	if m.running == nil {
		m.running = map[int]background{}
	}
	id := m.nextJob
	m.nextJob++
	m.running[id] = background{task: task, stop: stop}
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.running, id)
		m.mu.Unlock()
	}()
	err := work(ctx)
	if parent.Err() == nil && ctx.Err() != nil {
		return errYielded
	}
	return err
}
