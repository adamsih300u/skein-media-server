package cluster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"

	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// ErrNoWorker means no process can run the session.
var ErrNoWorker = errors.New("no transcode worker is available: start one, or give this server the transcode role")

// Local is this process's own transcoder.
type Local interface {
	transcode.Engine
	Active() int
}

// Router is the api side. It starts each session on the least busy worker
// and sends that session's file requests to the same worker.
type Router struct {
	Dir    Directory
	Local  Local // nil when this process has no transcode role
	Secret string
	Client *http.Client

	mu     sync.Mutex
	owners map[string]Worker // session -> worker, so a segment costs no query
}

// NewRouter returns a Router with a client that has no overall timeout:
// segment waits are bounded by the request.
func NewRouter(dir Directory, local Local, secret string) *Router {
	return &Router{Dir: dir, Local: local, Secret: secret, Client: &http.Client{}, owners: map[string]Worker{}}
}

// target is a place to run a session; a nil worker means this process.
type target struct {
	worker *Worker
	active int
}

// order lists where to try a session: least busy first. This process goes
// after a worker with equal load, so a worker takes the work when it can.
func order(local *int, workers []Worker) []target {
	out := make([]target, 0, len(workers)+1)
	for i := range workers {
		out = append(out, target{worker: &workers[i], active: workers[i].Active})
	}
	if local != nil {
		out = append(out, target{active: *local})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].active < out[j].active })
	return out
}

// Begin starts a session on the first target that accepts it.
func (r *Router) Begin(ctx context.Context, o transcode.Owner, src transcode.Source, plan playback.Plan, startSec float64) (string, error) {
	workers, err := r.Dir.Live(ctx)
	if err != nil {
		slog.Warn("worker list failed; using this process", "err", err)
	}
	var local *int
	if r.Local != nil {
		n := r.Local.Active()
		local = &n
	}
	var last error = ErrNoWorker
	for _, t := range order(local, workers) {
		if t.worker == nil {
			return r.Local.Begin(ctx, o, src, plan, startSec)
		}
		id, err := r.begin(ctx, *t.worker, o, src, plan, startSec)
		if err == nil {
			return id, nil
		}
		slog.Warn("worker refused session", "worker", t.worker.ID, "err", err)
		last = err
	}
	return "", last
}

func (r *Router) begin(ctx context.Context, w Worker, o transcode.Owner, src transcode.Source, plan playback.Plan, startSec float64) (string, error) {
	body, err := json.Marshal(beginRequest{Owner: o, Source: src, Plan: plan, StartSec: startSec})
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.URL+SessionsPath, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+r.Secret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("worker %s answered %d: %s", w.ID, resp.StatusCode, bytes.TrimSpace(msg))
	}
	var out beginResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || out.ID == "" {
		return "", fmt.Errorf("worker %s sent no session id", w.ID)
	}
	if err := r.Dir.Bind(ctx, out.ID, w.ID); err != nil {
		return "", err
	}
	r.mu.Lock()
	r.owners[out.ID] = w
	r.mu.Unlock()
	return out.ID, nil
}

// holder finds the worker for a session; false means this process holds it.
func (r *Router) holder(ctx context.Context, id string) (Worker, bool) {
	r.mu.Lock()
	w, ok := r.owners[id]
	r.mu.Unlock()
	if ok {
		return w, true
	}
	w, ok, err := r.Dir.Holder(ctx, id)
	if err != nil || !ok {
		return Worker{}, false
	}
	r.mu.Lock()
	r.owners[id] = w
	r.mu.Unlock()
	return w, true
}

// forwarded request headers a segment fetch needs.
var passHeaders = []string{"Range", "If-Range", "If-None-Match", "If-Modified-Since"}

// answered response headers the player needs.
var returnHeaders = []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Cache-Control", "Last-Modified", "ETag"}

// Serve sends the file from the worker that holds the session, or from this
// process when it holds it. A worker that is down is a 502: the player asks
// for a new session, which goes to another worker.
func (r *Router) Serve(w http.ResponseWriter, req *http.Request, o transcode.Owner, id, name string) {
	worker, remote := r.holder(req.Context(), id)
	if !remote {
		if r.Local == nil {
			http.NotFound(w, req)
			return
		}
		r.Local.Serve(w, req, o, id, name)
		return
	}
	target := worker.URL + SessionsPath + "/" + url.PathEscape(id) + "/" + url.PathEscape(name)
	out, err := http.NewRequestWithContext(req.Context(), http.MethodGet, target, nil)
	if err != nil {
		http.NotFound(w, req)
		return
	}
	for _, h := range passHeaders {
		if v := req.Header.Get(h); v != "" {
			out.Header.Set(h, v)
		}
	}
	out.Header.Set("Authorization", "Bearer "+r.Secret)
	out.Header.Set(userHeader, o.User)
	out.Header.Set(itemHeader, o.Item)
	resp, err := r.Client.Do(out)
	if err != nil {
		if req.Context().Err() == nil {
			slog.Warn("worker unreachable", "worker", worker.ID, "err", err)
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
