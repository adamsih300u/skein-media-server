package cluster

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// WorkersPath is where a worker reports to the api process (ADR 0043).
const WorkersPath = "/cluster/v1/workers"

// Config is what the api process tells a worker to run with. The admin's
// transcode settings reach a worker this way, so it needs no database.
type Config struct {
	AheadSeconds int    `json:"aheadSeconds"`
	Encoder      string `json:"encoder"`
}

// Seen is a worker as the admin sees it: live or silent.
type Seen struct {
	Worker
	SeenAt time.Time `json:"seenAt"`
	Live   bool      `json:"live"`
}

// Roster lists every worker that ever reported and lets the admin forget one.
type Roster interface {
	All(ctx context.Context) ([]Seen, error)
	Forget(ctx context.Context, id string) error
}

// Registry is the api side of a heartbeat: it records the worker and answers
// with the settings it should run with.
func Registry(dir Directory, secret string, config func(context.Context) (Config, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		if !authorized(r, secret) {
			http.Error(w, "cluster secret missing or wrong", http.StatusUnauthorized)
			return
		}
		var wk Worker
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&wk); err != nil || wk.ID == "" {
			http.Error(w, "bad worker report", http.StatusBadRequest)
			return
		}
		if u, err := url.Parse(wk.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			http.Error(w, "worker url must be http or https", http.StatusBadRequest)
			return
		}
		if err := dir.Report(r.Context(), wk); err != nil {
			slog.Error("worker report", "worker", wk.ID, "err", err)
			http.Error(w, "could not record the worker", http.StatusInternalServerError)
			return
		}
		cfg, err := config(r.Context())
		if err != nil {
			slog.Warn("worker config", "err", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(cfg)
	})
}
