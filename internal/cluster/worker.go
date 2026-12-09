package cluster

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// beginRequest is the body of POST SessionsPath.
type beginRequest struct {
	Owner    transcode.Owner  `json:"owner"`
	Source   transcode.Source `json:"source"`
	Plan     playback.Plan    `json:"plan"`
	StartSec float64          `json:"startSec"`
}

type beginResponse struct {
	ID string `json:"id"`
}

// Handler is the worker side: it runs sessions for api processes that hold
// the cluster secret.
func Handler(e transcode.Engine, secret string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+SessionsPath, func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r, secret) {
			http.Error(w, "cluster secret missing or wrong", http.StatusUnauthorized)
			return
		}
		var req beginRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "bad session request", http.StatusBadRequest)
			return
		}
		id, err := e.Begin(r.Context(), req.Owner, req.Source, req.Plan, req.StartSec)
		if err != nil {
			slog.Error("worker session", "err", err)
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(beginResponse{ID: id})
	})
	mux.HandleFunc("GET "+SessionsPath+"/{id}/{name}", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r, secret) {
			http.Error(w, "cluster secret missing or wrong", http.StatusUnauthorized)
			return
		}
		o := transcode.Owner{User: r.Header.Get(userHeader), Item: r.Header.Get(itemHeader)}
		e.Serve(w, r, o, r.PathValue("id"), r.PathValue("name"))
	})
	return mux
}

// Announce reports the worker's state through send until ctx ends.
func Announce(ctx context.Context, send func(context.Context, Worker) error, self Worker, active func() int, encoder func() string) {
	report := func() {
		self.Active, self.Encoder = active(), encoder()
		if err := send(ctx, self); err != nil && ctx.Err() == nil {
			slog.Warn("worker heartbeat failed", "err", err)
		}
	}
	report()
	t := time.NewTicker(HeartbeatEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			report()
		}
	}
}
