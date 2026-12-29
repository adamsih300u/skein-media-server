package cluster

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/adamsih300u/skein/internal/markers"
)

// analyseGrace is how long past its own limit a worker has to answer.
const analyseGrace = time.Minute

// Analyser runs marker operations (ADR 0057). It sends each file to a free
// worker, AMD64 first, and uses this server's own FFmpeg only when no worker
// is connected.
type Analyser struct {
	Pool  *Pool
	Local markers.Engine // nil when this server has no FFmpeg
}

// Ready implements markers.Engine. A busy worker makes the file wait.
func (a Analyser) Ready(ctx context.Context) bool {
	free, any := a.Pool.analysts(TaskMarkers, (*member).enabled)
	if len(free) > 0 {
		return true
	}
	return !any && a.Local != nil && a.Local.Ready(ctx)
}

// Analyse implements markers.Engine.
func (a Analyser) Analyse(ctx context.Context, req markers.Request) (markers.Reply, error) {
	free, any := a.Pool.analysts(TaskMarkers, (*member).enabled)
	for _, m := range free {
		rep, err := m.analyse(ctx, req)
		if !errors.Is(err, errBusy) {
			return rep, err
		}
	}
	if any || a.Local == nil {
		return markers.Reply{}, markers.ErrMoved
	}
	return a.Local.Analyse(ctx, req)
}

// analyseReply is the worker's answer: a reply or an error.
type analyseReply struct {
	markers.Reply
	Error string `json:"error,omitempty"`
}

func (m *member) analyse(parent context.Context, req markers.Request) (markers.Reply, error) {
	var rep analyseReply
	err := m.occupy(parent, TaskMarkers, func(ctx context.Context) error {
		if req.Started != nil {
			req.Started(m.name)
		}
		return m.sendWithin(ctx, req.Limit()+analyseGrace, http.MethodPost, AnalysePath, req, &rep)
	})
	switch {
	case errors.Is(err, errYielded):
		return markers.Reply{}, markers.ErrMoved // a video started here
	case errors.Is(err, errBusy):
		return markers.Reply{}, err
	case err != nil:
		return markers.Reply{}, fmt.Errorf("%w: worker %s: %v", markers.ErrMoved, m.name, err)
	case rep.Error != "":
		return markers.Reply{}, fmt.Errorf("worker %s: %s", m.name, rep.Error)
	}
	rep.Node = m.name
	return rep.Reply, nil
}

// serveAnalyse is the worker side of ADR 0057: read the file from this
// worker's mount and answer with what is found.
func serveAnalyse(e markers.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req markers.Request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.Path == "" {
			http.Error(w, "bad analysis request", http.StatusBadRequest)
			return
		}
		if e == nil {
			http.Error(w, "this worker does not analyse files", http.StatusServiceUnavailable)
			return
		}
		rep, err := e.Analyse(r.Context(), req)
		if err != nil {
			writeJSON(w, analyseReply{Error: err.Error()})
			return
		}
		writeJSON(w, analyseReply{Reply: rep})
	}
}
