package cluster

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"

	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// ErrNoWorker means no process can run the session.
var ErrNoWorker = errors.New("no transcode worker is available: start one, or give this server the transcode role")

// ErrAtLimit means every transcoder is at its live transcode limit (ADR 0083).
var ErrAtLimit = errors.New("every transcoder is at its limit of live transcodes: try again in a few minutes, or raise the limit in Admin > Transcode")

// Local is this process's own transcoder.
type Local interface {
	transcode.Engine
	Active() int
	Encoder() string
}

// Router is the api side. It starts each session on the least busy worker
// and sends that session's file requests to the same worker.
type Router struct {
	Pool  *Pool
	Local Local // nil when this process has no transcode role
	// LiveLimit is the most videos this process transcodes at once. Nil or 0
	// means no limit.
	LiveLimit func() int
}

// NewRouter returns a Router over pool and this process's own transcoder.
func NewRouter(pool *Pool, local Local) *Router { return &Router{Pool: pool, Local: local} }

// target is a place to run a session; a nil worker means this process.
type target struct {
	worker *member
	active int
}

// order lists where to try a session: least busy first. This process goes
// after a worker with equal load, so a worker takes the work when it can.
func order(local *int, workers []*member) []target {
	out := make([]target, 0, len(workers)+1)
	for _, w := range workers {
		out = append(out, target{worker: w, active: w.load().Active})
	}
	if local != nil {
		out = append(out, target{active: *local})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].active < out[j].active })
	return out
}

// Begin starts a session on the first target that accepts it.
func (r *Router) Begin(ctx context.Context, o transcode.Owner, src transcode.Source, plan playback.Plan, startSec float64) (string, error) {
	var local *int
	if r.Local != nil {
		n := r.Local.Active()
		local = &n
	}
	var last error = ErrNoWorker
	capped := r.Pool.atLimit()
	if local != nil && r.LiveLimit != nil {
		if lim := r.LiveLimit(); lim > 0 && *local >= lim {
			local, capped = nil, true
		}
	}
	targets := preferDecode(order(local, r.Pool.eligible()), decodeStream(src, plan))
	if len(targets) == 0 && capped {
		return "", ErrAtLimit
	}
	for _, t := range targets {
		if t.worker == nil {
			return r.Local.Begin(ctx, o, src, plan, startSec)
		}
		id, err := r.begin(ctx, t.worker, o, src, plan, startSec)
		if err == nil {
			return id, nil
		}
		slog.Warn("worker refused session", "worker", t.worker.name, "err", err)
		last = err
	}
	return "", last
}

// Place says which node holds a session and the encoder that node uses.
func (r *Router) Place(session string) (playback.Placement, bool) {
	if m, ok := r.Pool.holder(session); ok {
		return playback.Placement{Node: m.name, Encoder: m.load().Encoder}, true
	}
	if r.Local == nil {
		return playback.Placement{}, false
	}
	return playback.Placement{Node: playback.ThisServer, Encoder: r.Local.Encoder()}, true
}

func (r *Router) begin(ctx context.Context, m *member, o transcode.Owner, src transcode.Source, plan playback.Plan, startSec float64) (string, error) {
	m.yieldAnalysis() // a video comes before any analysis
	var out beginResponse
	err := m.send(ctx, http.MethodPost, SessionsPath, beginRequest{Owner: o, Source: src, Plan: plan, StartSec: startSec}, &out)
	if err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("worker %s sent no session id", m.name)
	}
	r.Pool.bind(out.ID, m)
	return out.ID, nil
}

// forwarded request headers a segment fetch needs.
var passHeaders = []string{"Range", "If-Range", "If-None-Match", "If-Modified-Since"}

// answered response headers the player needs.
var returnHeaders = []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Cache-Control", "Last-Modified", "ETag"}

// Serve sends the file from the worker that holds the session, or from this
// process when it holds it. A worker that is down is a 502: the player asks
// for a new session, which goes to another worker.
func (r *Router) Serve(w http.ResponseWriter, req *http.Request, o transcode.Owner, id, name string) {
	worker, remote := r.Pool.holder(id)
	if !remote {
		if r.Local == nil {
			http.NotFound(w, req)
			return
		}
		r.Local.Serve(w, req, o, id, name)
		return
	}
	out, err := http.NewRequestWithContext(req.Context(), http.MethodGet, SessionsPath+"/"+url.PathEscape(id)+"/"+url.PathEscape(name), nil)
	if err != nil {
		http.NotFound(w, req)
		return
	}
	for _, h := range passHeaders {
		if v := req.Header.Get(h); v != "" {
			out.Header.Set(h, v)
		}
	}
	out.Header.Set(userHeader, o.User)
	out.Header.Set(itemHeader, o.Item)
	resp, err := worker.do(out)
	if err != nil {
		if req.Context().Err() == nil {
			slog.Warn("worker unreachable", "worker", worker.name, "err", err)
		}
		http.Error(w, "the transcode worker is not answering; start the video again", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for _, h := range returnHeaders {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
