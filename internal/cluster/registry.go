package cluster

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/net/http2"
)

// sessionKeep is how long the api process remembers which worker holds a
// session. A video runs for hours at most.
const sessionKeep = 12 * time.Hour

// member is one connected worker.
type member struct {
	name  string
	since time.Time
	cc    *http2.ClientConn
	stop  context.CancelFunc

	mu     sync.Mutex
	status Status
}

func (m *member) load() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

// do sends a request down the worker's connection.
func (m *member) do(req *http.Request) (*http.Response, error) {
	req.URL.Scheme, req.URL.Host = "http", "worker"
	req.Host = "worker"
	return m.cc.RoundTrip(req)
}

type binding struct {
	m  *member
	at time.Time
}

// Pool is the api side: the workers connected to this process and the
// sessions they hold. Sessions are tied to the connection, so a worker that
// drops loses them and the player starts the video again.
type Pool struct {
	// Validate checks a worker key.
	Validate func(ctx context.Context, key string) error
	// Settings returns the admin's transcode settings, sent to each worker.
	Settings func(ctx context.Context) (Config, error)

	mu       sync.Mutex
	members  map[string]*member
	sessions map[string]binding
}

// NewPool returns an empty Pool.
func NewPool(validate func(context.Context, string) error, settings func(context.Context) (Config, error)) *Pool {
	return &Pool{Validate: validate, Settings: settings, members: map[string]*member{}, sessions: map[string]binding{}}
}

// ServeHTTP accepts a worker's connection at ConnectPath and holds it until
// it drops.
func (p *Pool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := p.Validate(r.Context(), bearer(r)); err != nil {
		http.Error(w, "the worker key is missing, wrong or revoked: create one in Admin > Workers", http.StatusUnauthorized)
		return
	}
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept has answered
	}
	defer c.CloseNow()
	c.SetReadLimit(-1)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	cc, err := (&http2.Transport{AllowHTTP: true}).NewClientConn(websocket.NetConn(ctx, c, websocket.MessageBinary))
	if err != nil {
		slog.Warn("worker handshake failed", "err", err)
		return
	}
	m := p.add(r.Header.Get(NameHeader), cc, stop)
	defer p.remove(m)
	slog.Info("worker joined", "worker", m.name)
	p.watch(ctx, m)
	slog.Info("worker left", "worker", m.name)
}

// watch keeps a worker's settings and load current until it stops answering.
func (p *Pool) watch(ctx context.Context, m *member) {
	var sent Config
	var pushed bool
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for tick := 0; ; tick++ {
		if m.cc.State().Closed {
			return
		}
		if tick%int(PollEvery/time.Second) != 0 {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
			continue
		}
		if cfg, err := p.Settings(ctx); err == nil && (!pushed || cfg != sent) {
			if err := m.send(ctx, http.MethodPut, ConfigPath, cfg, nil); err != nil {
				slog.Warn("worker settings failed", "worker", m.name, "err", err)
				return
			}
			sent, pushed = cfg, true
		}
		var st Status
		if err := m.send(ctx, http.MethodGet, StatusPath, nil, &st); err != nil {
			slog.Warn("worker not answering", "worker", m.name, "err", err)
			return
		}
		m.mu.Lock()
		m.status = st
		m.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// send makes one JSON call to the worker, with a timeout.
func (m *member) send(ctx context.Context, method, path string, in, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, path, body)
	if err != nil {
		return err
	}
	resp, err := m.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("worker answered %d", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// add lists a worker. A name already in use gets a number after it.
func (p *Pool) add(name string, cc *http2.ClientConn, stop context.CancelFunc) *member {
	if name == "" {
		name = "worker"
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	unique := name
	for i := 2; p.members[unique] != nil; i++ {
		unique = name + "-" + strconv.Itoa(i)
	}
	m := &member{name: unique, since: time.Now(), cc: cc, stop: stop}
	p.members[unique] = m
	return m
}

func (p *Pool) remove(m *member) {
	p.mu.Lock()
	delete(p.members, m.name)
	p.mu.Unlock()
}

// live lists connected workers, least busy first.
func (p *Pool) live() []*member {
	p.mu.Lock()
	out := make([]*member, 0, len(p.members))
	for _, m := range p.members {
		out = append(out, m)
	}
	p.mu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].load().Active, out[j].load().Active
		return a < b || (a == b && out[i].name < out[j].name)
	})
	return out
}

// All lists the connected workers for the admin.
func (p *Pool) All() []Seen {
	var out []Seen
	for _, m := range p.live() {
		out = append(out, Seen{ID: m.name, Status: m.load(), ConnectedAt: m.since})
	}
	return out
}

func (p *Pool) bind(session string, m *member) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for id, b := range p.sessions {
		if time.Since(b.at) > sessionKeep {
			delete(p.sessions, id)
		}
	}
	p.sessions[session] = binding{m: m, at: time.Now()}
}

// holder returns the worker that holds a session. The worker may have left
// since: its do then fails.
func (p *Pool) holder(session string) (*member, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	b, ok := p.sessions[session]
	return b.m, ok
}
