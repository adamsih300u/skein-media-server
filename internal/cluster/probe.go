package cluster

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"github.com/adamsih300u/skein/internal/probe"
)

// Prober reads files for the scanner (ADR 0055). It sends each file to an idle
// worker and falls back to this server's own ffprobe when none is idle.
type Prober struct {
	Pool  *Pool
	Local probe.Engine
}

// Probe implements probe.Engine.
func (p Prober) Probe(ctx context.Context, path string) (probe.Result, error) {
	if m := p.Pool.prober(); m != nil {
		r, err := m.probe(ctx, path)
		if err == nil || ctx.Err() != nil {
			return r, err
		}
	}
	return p.Local.Probe(ctx, path)
}

// prober picks the enabled worker that holds no video and has the fewest probes
// in flight, or nil when there is none.
func (p *Pool) prober() *member {
	var best *member
	bestN := 0
	live := p.live()
	sort.SliceStable(live, func(i, j int) bool { return live[i].name < live[j].name })
	for _, m := range live {
		m.mu.Lock()
		ok, n := !m.override.Disabled && m.status.Active == 0, m.probing
		m.mu.Unlock()
		if ok && (best == nil || n < bestN) {
			best, bestN = m, n
		}
	}
	return best
}

// ProbeRequest is one file for a worker to read.
type ProbeRequest struct {
	Path string `json:"path"`
}

// probeReply is the worker's answer: a result or an error.
type probeReply struct {
	Result *probe.Result `json:"result,omitempty"`
	Error  string        `json:"error,omitempty"`
}

func (m *member) probe(ctx context.Context, path string) (probe.Result, error) {
	m.mu.Lock()
	m.probing++
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.probing--
		m.mu.Unlock()
	}()
	body, err := json.Marshal(ProbeRequest{Path: path})
	if err != nil {
		return probe.Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ProbePath, bytes.NewReader(body))
	if err != nil {
		return probe.Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.do(req)
	if err != nil {
		return probe.Result{}, fmt.Errorf("worker %s: %w", m.name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return probe.Result{}, fmt.Errorf("worker %s answered %d to the probe request", m.name, resp.StatusCode)
	}
	var rep probeReply
	if err := json.NewDecoder(resp.Body).Decode(&rep); err != nil {
		return probe.Result{}, fmt.Errorf("worker %s: %w", m.name, err)
	}
	if rep.Error != "" || rep.Result == nil {
		return probe.Result{}, fmt.Errorf("worker %s: %s", m.name, rep.Error)
	}
	return *rep.Result, nil
}

// serveProbe is the worker side of ADR 0055: read the file from this worker's
// mount and answer with the result.
func serveProbe(e probe.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req ProbeRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.Path == "" {
			http.Error(w, "bad probe request", http.StatusBadRequest)
			return
		}
		res, err := e.Probe(r.Context(), req.Path)
		if err != nil {
			writeJSON(w, probeReply{Error: err.Error()})
			return
		}
		writeJSON(w, probeReply{Result: &res})
	}
}
