package cluster

import (
	"encoding/json"
	"net/http"

	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
)

// serveHear is the worker side of speech analysis (ADR 0049). The answer is
// one JSON line per word, then {"done":true} or {"error":"..."}. A connection
// that ends first means the server stopped the job.
func serveHear(speech hear.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if speech == nil || !speech.Ready(r.Context()) {
			http.Error(w, "this worker has no speech engine that answers", http.StatusServiceUnavailable)
			return
		}
		var req hear.Request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.Path == "" {
			http.Error(w, "bad speech request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		enc := json.NewEncoder(w)
		send := func(v any) {
			_ = enc.Encode(v)
			if flusher != nil {
				flusher.Flush()
			}
		}
		err := speech.Hear(r.Context(), req, hear.Sink{Word: func(h langfilter.Heard) { send(h) }})
		switch {
		case err == nil:
			send(map[string]bool{"done": true})
		case r.Context().Err() == nil:
			send(map[string]string{"error": err.Error()})
		}
	}
}
