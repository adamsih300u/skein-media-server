// Package cluster lets one Skein process hand HLS sessions to transcode
// workers on other machines (ADR 0042). Workers share the media shares and
// report to the api process over HTTP, so they need no database (ADR 0043).
// The api process forwards session requests to the worker that owns the
// session.
package cluster

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"
	"time"
)

// Paths of the worker's internal API.
const (
	SessionsPath = "/cluster/v1/sessions"
	userHeader   = "X-Skein-User"
	itemHeader   = "X-Skein-Item"
)

// LiveFor is how long a worker stays eligible after its last heartbeat.
const LiveFor = 30 * time.Second

// HeartbeatEvery is how often a worker reports in.
const HeartbeatEvery = 10 * time.Second

// Worker is one transcode process that api processes may use.
type Worker struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Encoder string `json:"encoder"`
	Active  int    `json:"active"` // sessions it holds now
}

// Directory records workers and which worker holds which session.
type Directory interface {
	// Report upserts the worker's heartbeat.
	Report(ctx context.Context, w Worker) error
	// Live lists workers that reported within LiveFor.
	Live(ctx context.Context) ([]Worker, error)
	// Bind records that worker holds session id.
	Bind(ctx context.Context, session, worker string) error
	// Holder returns the worker that holds session id, if any.
	Holder(ctx context.Context, session string) (Worker, bool, error)
}

// authorized reports whether r carries the cluster secret.
func authorized(r *http.Request, secret string) bool {
	got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	return secret != "" && subtle.ConstantTimeCompare([]byte(got), []byte(secret)) == 1
}
