// Package cluster lets one Skein process hand HLS sessions to transcode
// workers on other machines (ADR 0044). A worker dials out to the api process
// with an admin-made key and holds one WebSocket open. The api process sends
// its requests back down that connection, so a worker needs no open port, no
// database and no address the api process can reach.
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

	// NameHeader carries the name a worker asks to be listed under.
	NameHeader = "X-Skein-Worker"

	userHeader = "X-Skein-User"
	itemHeader = "X-Skein-Item"
)

// PollEvery is how often the api process asks a worker for its load. A
// worker that fails to answer is dropped.
const PollEvery = 5 * time.Second

// Config is what the api process tells a worker to run with. The admin's
// transcode settings reach a worker this way.
type Config struct {
	AheadSeconds int    `json:"aheadSeconds"`
	Encoder      string `json:"encoder"`
}

// Status is a worker's load.
type Status struct {
	Encoder string `json:"encoder"`
	Active  int    `json:"active"` // sessions it holds now
}

// Seen is a connected worker as the admin sees it.
type Seen struct {
	ID          string
	Status      Status
	ConnectedAt time.Time
}

// Roster lists the connected workers.
type Roster interface {
	All() []Seen
}

// bearer returns the key in an Authorization header.
func bearer(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}
