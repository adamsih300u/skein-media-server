package cluster

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
)

// Hearer hears files for the language filter (ADR 0049). It sends the work to
// a worker with a speech engine and falls back to this server's own engine
// only when no such worker is connected.
type Hearer struct {
	Pool  *Pool
	Local hear.Engine // nil when this server has no engine
}

// speakers lists the connected workers that offer speech, and which of them
// are free now.
func (p *Pool) speakers() (free []*member, any bool) {
	return p.analysts(TaskSpeech, (*member).offersSpeech)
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

// offersSpeech reports whether the worker has an engine and may be used.
func (m *member) offersSpeech() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status.Speech && !m.override.Disabled
}

// hear runs one file on the worker. It returns hear.ErrMoved when the worker
// stops for a reason that is not the file's.
func (m *member) hear(parent context.Context, req hear.Request, sink hear.Sink) error {
	err := m.occupy(parent, TaskSpeech, func(ctx context.Context) error { return m.stream(ctx, req, sink) })
	if errors.Is(err, errYielded) {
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
