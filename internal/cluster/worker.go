package cluster

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"runtime"

	"github.com/adamsih300u/skein/internal/convert"
	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/markers"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/probe"
	"github.com/adamsih300u/skein/internal/transcode"
	"github.com/adamsih300u/skein/internal/version"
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

// Load reports how busy a worker is.
type Load interface {
	Active() int
	Encoder() string
}

// ReportFunc returns the worker's encoder report: what its ffmpeg can encode
// and whether the hardware encoders work here.
type ReportFunc func(context.Context) (hwenc.Report, error)

// Engines are the analysis a worker offers besides transcoding. A nil engine
// is not offered.
type Engines struct {
	Speech  hear.Engine    // the speech engine beside the worker (ADR 0049)
	Probe   probe.Engine   // ffprobe for the scanner (ADR 0055)
	Markers markers.Engine // intro and credit analysis (ADR 0057)
	Convert convert.Engine // file conversion (ADR 0074)
}

// Handler is the worker side. It is served only over the connection to the
// api process, which authenticated when it was opened.
func Handler(e transcode.Engine, load Load, eng Engines, report ReportFunc, onConfig func(Config)) http.Handler {
	speech := eng.Speech
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+SessionsPath, func(w http.ResponseWriter, r *http.Request) {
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
		writeJSON(w, beginResponse{ID: id})
	})
	mux.HandleFunc("GET "+SessionsPath+"/{id}/{name}", func(w http.ResponseWriter, r *http.Request) {
		o := transcode.Owner{User: r.Header.Get(userHeader), Item: r.Header.Get(itemHeader)}
		e.Serve(w, r, o, r.PathValue("id"), r.PathValue("name"))
	})
	mux.HandleFunc("GET "+StatusPath, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, Status{
			Encoder: load.Encoder(), Active: load.Active(), Arch: runtime.GOARCH, Version: version.Version,
			Speech: speech != nil && speech.Ready(r.Context()),
		})
	})
	mux.HandleFunc("POST "+HearPath, serveHear(speech))
	mux.HandleFunc("POST "+ProbePath, serveProbe(eng.Probe))
	mux.HandleFunc("POST "+AnalysePath, serveAnalyse(eng.Markers))
	mux.HandleFunc("POST "+ConvertPath, serveConvert(eng.Convert))
	mux.HandleFunc("GET "+ReportPath, func(w http.ResponseWriter, r *http.Request) {
		if report == nil {
			http.NotFound(w, r)
			return
		}
		rep, err := report(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, rep)
	})
	mux.HandleFunc("PUT "+ConfigPath, func(w http.ResponseWriter, r *http.Request) {
		var c Config
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c); err != nil {
			http.Error(w, "bad settings", http.StatusBadRequest)
			return
		}
		onConfig(c)
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
