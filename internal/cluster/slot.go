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

var (
	errBusy    = errors.New("the worker is busy")
	errYielded = errors.New("a video started on the worker")
)

// analysts lists the connected workers that pass offers, and which of them
// are free now. AMD64 workers come first, then others, then by name.
func (p *Pool) analysts(offers func(*member) bool) (free []*member, any bool) {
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
		if m.freeForAnalysis() {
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

// freeForAnalysis reports whether the worker is idle: no video and nothing in
// its analysis slot.
func (m *member) freeForAnalysis() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status.Active == 0 && !m.analysing && time.Now().After(m.analysisAfter)
}

// yieldAnalysis stops the analysis in the slot, because a video is about to
// start on the worker. Videos come first.
func (m *member) yieldAnalysis() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.analysisAfter = time.Now().Add(analysisPause)
	if m.stopAnalysis != nil {
		m.stopAnalysis()
	}
}

// occupy runs work in the worker's one analysis slot. It returns errBusy when
// the slot or the worker is taken, and errYielded when a video stopped the work.
func (m *member) occupy(parent context.Context, task string, work func(context.Context) error) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()
	m.mu.Lock()
	if m.analysing || m.status.Active > 0 || time.Now().Before(m.analysisAfter) {
		m.mu.Unlock()
		return errBusy
	}
	m.analysing, m.stopAnalysis, m.task = true, stop, task
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.analysing, m.stopAnalysis, m.task = false, nil, ""
		m.mu.Unlock()
	}()
	err := work(ctx)
	if parent.Err() == nil && ctx.Err() != nil {
		return errYielded
	}
	return err
}
