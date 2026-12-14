package cluster

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/tcconfig"
	"github.com/adamsih300u/skein/internal/transcode"
)

// ErrOnline means the worker is connected, so it cannot be forgotten.
var ErrOnline = errors.New("the worker is connected")

// Seen is a worker as the admin sees it: connected now, or known from before.
type Seen struct {
	ID          string
	Name        string
	Online      bool
	Status      Status
	ConnectedAt time.Time     // when it connected; zero when offline
	SeenAt      time.Time     // when it last connected
	KeyID       uuid.UUID     // the worker key it last connected with; Nil once revoked
	Report      *hwenc.Report // nil until the worker has probed
	Override    Override
	Task        string        // what holds the analysis slot now; empty when free
}

// Roster is what the admin sees and changes.
type Roster interface {
	// List returns connected workers, then workers seen before.
	List(ctx context.Context) ([]Seen, error)
	// Save sets a worker's override. It reaches a connected worker within PollEvery.
	Save(ctx context.Context, id string, o Override) error
	// Forget drops a worker seen before; ErrOnline when it is connected.
	Forget(ctx context.Context, id string) error
}

// All lists the connected workers.
func (p *Pool) All() []Seen {
	var out []Seen
	for _, m := range p.live() {
		out = append(out, m.seen())
	}
	return out
}

// List implements Roster.
func (p *Pool) List(ctx context.Context) ([]Seen, error) {
	out := p.All()
	if p.Overrides == nil {
		return out, nil
	}
	rows, err := p.Overrides.List(ctx)
	if err != nil {
		return nil, err
	}
	on := map[string]bool{}
	for _, s := range out {
		on[s.ID] = true
	}
	var off []Seen
	for _, r := range rows {
		if !on[r.ID] {
			off = append(off, Seen{ID: r.ID, Name: r.Name, SeenAt: r.SeenAt, KeyID: r.KeyID, Override: r.Override})
		}
	}
	sort.Slice(off, func(i, j int) bool { return off[i].Name < off[j].Name })
	return append(out, off...), nil
}

// Save implements Roster.
func (p *Pool) Save(ctx context.Context, id string, o Override) error {
	if err := o.Validate(); err != nil {
		return err
	}
	if p.Overrides == nil {
		return ErrUnknownWorker
	}
	if m := p.byID(id); m != nil {
		if err := m.allows(o.Encoder); err != nil {
			return err
		}
	}
	if err := p.Overrides.Save(ctx, id, o); err != nil {
		return err
	}
	if m := p.byID(id); m != nil {
		m.setOverride(o) // routing follows at once; the worker hears within PollEvery
	}
	return nil
}

// Forget implements Roster.
func (p *Pool) Forget(ctx context.Context, id string) error {
	if p.byID(id) != nil {
		return ErrOnline
	}
	if p.Overrides == nil {
		return ErrUnknownWorker
	}
	return p.Overrides.Delete(ctx, id)
}

// allows reports an error when the worker's own probe shows it cannot run the
// encoder. A worker that has not probed yet gets the benefit of the doubt.
func (m *member) allows(encoder string) error {
	if encoder == "" || encoder == tcconfig.Auto || encoder == tcconfig.Software {
		return nil
	}
	m.mu.Lock()
	rep := m.report
	m.mu.Unlock()
	if rep == nil {
		return nil
	}
	for _, c := range rep.Codecs {
		for _, e := range c.Encoders {
			if c.Codec == "h264" && e.Name == encoder && e.Hardware() && e.Status == hwenc.Ready {
				return nil
			}
		}
	}
	return fmt.Errorf("%w: %s has no working %s encoder", tcconfig.ErrInvalid, m.name, encoder)
}

// eligible reports whether the router may give this worker a new video.
func (m *member) eligible() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	live := m.limits.LiveTranscodes
	return !m.override.Disabled && (live == 0 || m.status.Active < live)
}

// hardware reports whether the worker is encoding on dedicated silicon.
func (m *member) hardware() bool {
	e := m.load().Encoder
	return e != "" && e != transcode.Software
}

// eligible lists the connected workers that may take a new video, least busy first.
func (p *Pool) eligible() []*member {
	var out []*member
	for _, m := range p.live() {
		if m.eligible() {
			out = append(out, m)
		}
	}
	return out
}

// atLimit reports whether a connected, enabled worker is turned away only by
// its live transcode limit.
func (p *Pool) atLimit() bool {
	for _, m := range p.live() {
		m.mu.Lock()
		full := !m.override.Disabled && m.limits.LiveTranscodes > 0 && m.status.Active >= m.limits.LiveTranscodes
		m.mu.Unlock()
		if full {
			return true
		}
	}
	return false
}
