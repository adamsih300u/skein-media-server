package cluster

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
)

// speechPause is how long a worker stays free of speech after a video starts
// on it. The worker's own count of videos reaches the api process later.
const speechPause = PollEvery + 2*time.Second

// Hearer hears files for the language filter (ADR 0049). It sends the work to
// a worker with a speech engine and falls back to this server's own engine
// only when no such worker is connected.
type Hearer struct {
	Pool  *Pool
	Local hear.Engine // nil when this server has no engine
}

// speakers lists the connected workers that offer speech, and which of them
// are free now. AMD64 workers come first, then others, then by name.
func (p *Pool) speakers() (free []*member, any bool) {
	var all []*member
	for _, m := range p.live() {
		if m.offersSpeech() {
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
		if m.freeForSpeech() {
			free = append(free, m)
		}
	}
	return free, len(all) > 0
}

// Ready implements hear.Engine. A busy worker with speech makes the title
// wait: the server's own engine is the fallback for a cluster with none.
func (h Hearer) Ready(ctx context.Context) bool {
	free, any := h.Pool.speakers()
	if len(free) > 0 {
		return true
	}
	return !any && h.Local != nil && h.Local.Ready(ctx)
}

// Present implements hear.Presence: a worker with speech is connected, busy or
// free, or this server's own engine answers.
func (h Hearer) Present(ctx context.Context) bool {
	if _, any := h.Pool.speakers(); any {
		return true
	}
	return h.Local != nil && h.Local.Ready(ctx)
}

// Hear implements hear.Engine.
func (h Hearer) Hear(ctx context.Context, req hear.Request, sink hear.Sink) error {
	free, any := h.Pool.speakers()
	for _, m := range free {
		err := m.hear(ctx, req, sink)
		if !errors.Is(err, errBusy) {
			return err
		}
	}
	if any || h.Local == nil {
		return hear.ErrMoved
	}
	return h.Local.Hear(ctx, req, sink)
}

var errBusy = errors.New("the worker is busy")

// offersSpeech reports whether the worker has an engine and may be used.
func (m *member) offersSpeech() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status.Speech && !m.override.Disabled
}

// freeForSpeech reports whether the worker is idle: no video, and no title
// being heard.
func (m *member) freeForSpeech() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status.Active == 0 && !m.hearing && time.Now().After(m.speechAfter)
}

// yieldSpeech stops a title being heard on the worker, because a video is
// about to start there. Videos come first.
func (m *member) yieldSpeech() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.speechAfter = time.Now().Add(speechPause)
	if m.stopHearing != nil {
		m.stopHearing()
	}
}

// hear runs one file on the worker. It returns hear.ErrMoved when the worker
// stops for a reason that is not the file's.
func (m *member) hear(parent context.Context, req hear.Request, sink hear.Sink) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()
	m.mu.Lock()
	if m.hearing || m.status.Active > 0 || time.Now().Before(m.speechAfter) {
		m.mu.Unlock()
		return errBusy
	}
	m.hearing, m.stopHearing = true, stop
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.hearing, m.stopHearing = false, nil
		m.mu.Unlock()
	}()

	err := m.stream(ctx, req, sink)
	if err != nil && parent.Err() == nil && errors.Is(err, hear.ErrMoved) {
		return err
	}
	if parent.Err() == nil && ctx.Err() != nil {
		return hear.ErrMoved // a video started here
	}
	return err
}

// hearReply is one line the worker sends back.
type hearReply struct {
	langfilter.Heard
	Done  bool   `json:"done"`
	Error string `json:"error"`
}

func (m *member) stream(ctx context.Context, req hear.Request, sink hear.Sink) error {
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	out, err := http.NewRequestWithContext(ctx, http.MethodPost, HearPath, bytes.NewReader(body))
	if err != nil {
		return err
	}
	out.Header.Set("Content-Type", "application/json")
	resp, err := m.do(out)
	if err != nil {
		return fmt.Errorf("%w: %v", hear.ErrMoved, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusServiceUnavailable:
		return fmt.Errorf("%w: %s has no speech engine that answers", hear.ErrMoved, m.name)
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("worker %s answered %d to the speech request", m.name, resp.StatusCode)
	}
	if sink.Start != nil {
		sink.Start(m.name)
	}
	lines := bufio.NewScanner(resp.Body)
	for lines.Scan() {
		var r hearReply
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			return fmt.Errorf("worker %s: %w", m.name, err)
		}
		switch {
		case r.Error != "":
			return fmt.Errorf("worker %s: %s", m.name, r.Error)
		case r.Done:
			return nil
		default:
			sink.Word(r.Heard)
		}
	}
	return fmt.Errorf("%w: worker %s stopped before the end", hear.ErrMoved, m.name)
}
