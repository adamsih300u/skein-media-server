// Package cluster lets one Skein process hand HLS sessions to transcode
// workers on other machines (ADR 0044). A worker dials out to the api process
// with an admin-made key and holds one WebSocket open. The api process sends
// its requests back down that connection, so a worker needs no open port, no
// database and no address the api process can reach.
//
// A worker has a stable ID, reports what its hardware can encode, and takes
// per-worker overrides from the admin (ADR 0045).
package cluster

import (
	"net/http"
	"strings"
	"time"
)

// Paths. ConnectPath is on the api process; the rest are served by a worker
// over its connection and are not reachable any other way.
const (
	ConnectPath  = "/cluster/v1/connect"
	SessionsPath = "/cluster/v1/sessions"
	StatusPath   = "/cluster/v1/status"
	ConfigPath   = "/cluster/v1/config"
	ReportPath   = "/cluster/v1/report"
	ProbePath    = "/cluster/v1/probe"   // ffprobe for the scanner (ADR 0055)
	HearPath     = "/cluster/v1/hear"    // speech analysis for the language filter (ADR 0049)
	AnalysePath  = "/cluster/v1/analyse" // intro and credit analysis (ADR 0057)
	ConvertPath  = "/cluster/v1/convert" // file conversion (ADR 0074)

	// NameHeader carries the name a worker asks to be listed under.
	NameHeader = "X-Skein-Worker"
	// IDHeader carries the worker's stable ID.
	IDHeader = "X-Skein-Worker-Id"

	userHeader = "X-Skein-User"
	itemHeader = "X-Skein-Item"
)

// PollEvery is how often the api process asks a worker for its load. A
// worker that fails to answer is dropped.
const PollEvery = 5 * time.Second

// reportEvery is how often the api process asks a worker for its encoder
// report. The worker caches its report, so a repeat is cheap.
const reportEvery = 5 * time.Minute

// reportWait is how long a worker gets to probe its encoders. The probe runs
// real encodes.
const reportWait = 2 * time.Minute

// Config is what the api process tells a worker to run with. The admin's
// transcode settings, with the worker's override on top, reach a worker this way.
type Config struct {
	AheadSeconds int    `json:"aheadSeconds"`
	Encoder      string `json:"encoder"`

	// The server-wide limits (ADR 0083). The api process applies them; a
	// worker is never sent them.
	BackgroundJobs int `json:"-"`
	LiveTranscodes int `json:"-"`
}

// Status is a worker's load.
type Status struct {
	Encoder string `json:"encoder"`
	Active  int    `json:"active"` // sessions it holds now
	Arch    string `json:"arch"`   // CPU architecture, such as amd64
	Speech  bool   `json:"speech"` // a speech engine answers beside the worker
	Version string `json:"version"` // server version the worker runs (ADR 0062)
}

// bearer returns the key in an Authorization header.
func bearer(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}
