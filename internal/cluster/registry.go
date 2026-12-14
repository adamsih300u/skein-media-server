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

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/coder/websocket"
	"github.com/google/uuid"
	"golang.org/x/net/http2"
)

// sessionKeep is how long the api process remembers which worker holds a
// session. A video runs for hours at most.
const sessionKeep = 12 * time.Hour

// member is one connected worker.
type member struct {
	id    string
	name  string
	key   uuid.UUID // the worker key it connected with
	since time.Time
	cc    *http2.ClientConn
	stop  context.CancelFunc

	mu       sync.Mutex
	status   Status
	report   *hwenc.Report
	override Override

	running       map[int]background // background work holding a slot (ADR 0057, 0083)
	nextJob       int
	global        Config    // the server's settings, as last read
	limits        Config    // what is in force here: global with the override on top
	analysisAfter time.Time // no background work before this: a video just started
	probing       int       // files being probed here (ADR 0055)
}

func (m *member) load() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

func (m *member) setOverride(o Override) {
	m.mu.Lock()
	m.override = o
	m.limits = o.Apply(m.global)
	m.mu.Unlock()
}

func (m *member) seen() Seen {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Seen{ID: m.id, Name: m.name, Online: true, KeyID: m.key, Status: m.status, ConnectedAt: m.since, SeenAt: m.since, Report: m.report, Override: m.override, Task: m.taskLocked()}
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
	// Validate checks a worker key and returns its ID.
	Validate func(ctx context.Context, key string) (uuid.UUID, error)
	// Settings returns the admin's transcode settings, sent to each worker.
	Settings func(ctx context.Context) (Config, error)
	// Overrides keeps per-worker overrides. Nil means none.
	Overrides Overrides

	mu       sync.Mutex
	members  map[string]*member
	sessions map[string]binding
}

// NewPool returns an empty Pool.
func NewPool(validate func(context.Context, string) (uuid.UUID, error), settings func(context.Context) (Config, error)) *Pool {
	return &Pool{Validate: validate, Settings: settings, members: map[string]*member{}, sessions: map[string]binding{}}
}

// ServeHTTP accepts a worker's connection at ConnectPath and holds it until
// it drops.
func (p *Pool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key, err := p.Validate(r.Context(), bearer(r))
	if err != nil {
		http.Error(w, "the worker key is missing, wrong or revoked: create one in Admin > API keys", http.StatusUnauthorized)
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
	m := p.add(r.Header.Get(IDHeader), r.Header.Get(NameHeader), key, cc, stop)
	defer p.remove(m)
	if p.Overrides != nil {
		if err := p.Overrides.Touch(ctx, m.id, m.name, m.key); err != nil {
			slog.Warn("worker not recorded", "worker", m.name, "err", err)
		}
	}
	slog.Info("worker joined", "worker", m.name, "id", m.id)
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
		if tick%int(reportEvery/time.Second) == 0 {
			go p.fetchReport(ctx, m)
		}
		if p.Overrides != nil {
			if o, err := p.Overrides.Get(ctx, m.id); err == nil {
				m.setOverride(o)
			}
		}
		if cfg, err := p.Settings(ctx); err == nil {
			m.mu.Lock()
			m.global = cfg
			cfg = m.override.Apply(cfg)
			m.limits = cfg
			m.mu.Unlock()
			if pushed && cfg == sent {
				goto status
			}
			if err := m.send(ctx, http.MethodPut, ConfigPath, cfg, nil); err != nil {
				slog.Warn("worker settings failed", "worker", m.name, "err", err)
				return
			}
			sent, pushed = cfg, true
		}
	status:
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
	return m.sendWithin(ctx, 10*time.Second, method, path, in, out)
}

// fetchReport asks the worker what its encoders can do. A failure keeps the
// last report.
func (p *Pool) fetchReport(ctx context.Context, m *member) {
	var rep hwenc.Report
	if err := m.sendWithin(ctx, reportWait, http.MethodGet, ReportPath, nil, &rep); err != nil {
		if ctx.Err() == nil {
			slog.Warn("worker report failed", "worker", m.name, "err", err)
		}
		return
	}
	m.mu.Lock()
	m.report = &rep
	m.mu.Unlock()
}

// sendWithin makes one JSON call to the worker.
func (m *member) sendWithin(ctx context.Context, wait time.Duration, method, path string, in, out any) error {
	ctx, cancel := context.WithTimeout(ctx, wait)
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
func (p *Pool) add(id, name string, key uuid.UUID, cc *http2.ClientConn, stop context.CancelFunc) *member {
	if name == "" {
		name = "worker"
	}
	if id == "" {
		id = name
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for key, old := range p.members { // the same machine is back: its old connection is stale
		if old.id == id {
			old.stop()
			delete(p.members, key)
		}
	}
	unique := name
	for i := 2; p.members[unique] != nil; i++ {
		unique = name + "-" + strconv.Itoa(i)
	}
	m := &member{id: id, name: unique, key: key, since: time.Now(), cc: cc, stop: stop}
	p.members[unique] = m
	return m
}

func (p *Pool) remove(m *member) {
	p.mu.Lock()
	if p.members[m.name] == m {
		delete(p.members, m.name)
	}
	p.mu.Unlock()
}

// byID returns the connected worker with that ID, or nil.
func (p *Pool) byID(id string) *member {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, m := range p.members {
		if m.id == id {
			return m
		}
	}
	return nil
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
		if a != b {
			return a < b
		}
		if ha, hb := out[i].hardware(), out[j].hardware(); ha != hb {
			return ha // hardware first on equal load
		}
		return out[i].name < out[j].name
	})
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
