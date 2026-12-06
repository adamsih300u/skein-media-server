// Package party keeps watch-together rooms. A room holds one item and one
// shared play state. The server is the clock: every change is stamped when it
// arrives, and members are sent the position as of the moment of sending, so
// no member's clock matters.
//
// Rooms live in this process. Who may join is decided by the caller (the
// item must be visible to them) and by the room's unguessable id.
package party

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Limits on rooms.
const (
	maxParties   = 500
	maxMembers   = 20
	maxPosition  = int64(7 * 24 * time.Hour / time.Millisecond)
	emptyTimeout = 30 * time.Minute
)

var (
	ErrNotFound = errors.New("no such room")
	ErrFull     = errors.New("the room is full")
	ErrInvalid  = errors.New("invalid command")
	ErrBusy     = errors.New("too many rooms")
)

// Action is what a member asks the room to do.
type Action string

const (
	Play  Action = "play"
	Pause Action = "pause"
	Seek  Action = "seek"
)

// Command is one request to change the shared state.
type Command struct {
	Action     Action
	PositionMs int64
}

// Snapshot is the room as it is at one moment.
type Snapshot struct {
	ID         string
	ItemID     uuid.UUID
	Playing    bool
	PositionMs int64
	Members    []string
	Rev        int64 // goes up with every change
}

type member struct {
	name  string
	conns int
}

type party struct {
	item       uuid.UUID
	playing    bool
	base       int64 // position when `at` happened
	at         time.Time
	rev        int64
	members    map[uuid.UUID]*member
	subs       map[*Sub]struct{}
	emptySince time.Time
}

// Hub holds the rooms of one process.
type Hub struct {
	mu      sync.Mutex
	now     func() time.Time
	parties map[string]*party
}

// NewHub returns an empty hub.
func NewHub() *Hub { return &Hub{now: time.Now, parties: map[string]*party{}} }

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand does not fail on supported platforms
	return base64.RawURLEncoding.EncodeToString(b)
}

// sweep drops rooms that have been empty for a while. Callers hold h.mu.
func (h *Hub) sweep() {
	for id, p := range h.parties {
		if len(p.members) == 0 && h.now().Sub(p.emptySince) > emptyTimeout {
			delete(h.parties, id)
		}
	}
}

// Create opens a room for an item and returns its id.
func (h *Hub) Create(item uuid.UUID) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sweep()
	if len(h.parties) >= maxParties {
		return "", ErrBusy
	}
	id := newID()
	h.parties[id] = &party{item: item, at: h.now(), emptySince: h.now(), members: map[uuid.UUID]*member{}, subs: map[*Sub]struct{}{}}
	return id, nil
}

// Item is the item a room plays.
func (h *Hub) Item(id string) (uuid.UUID, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	p, ok := h.parties[id]
	if !ok {
		return uuid.Nil, false
	}
	return p.item, true
}

// snapshot reads the room at this moment. Callers hold h.mu.
func (h *Hub) snapshot(id string, p *party) Snapshot {
	pos := p.base
	if p.playing {
		pos += h.now().Sub(p.at).Milliseconds()
	}
	names := make([]string, 0, len(p.members))
	for _, m := range p.members {
		names = append(names, m.name)
	}
	slices.Sort(names)
	return Snapshot{ID: id, ItemID: p.item, Playing: p.playing, PositionMs: pos, Members: names, Rev: p.rev}
}

// Current is the room as it is now.
func (h *Hub) Current(id string) (Snapshot, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	p, ok := h.parties[id]
	if !ok {
		return Snapshot{}, false
	}
	return h.snapshot(id, p), true
}

// broadcast sends the room's state to every member. A member who is behind
// loses the older state: each snapshot is complete. Callers hold h.mu.
func (h *Hub) broadcast(id string, p *party) {
	p.rev++
	snap := h.snapshot(id, p)
	for s := range p.subs {
		select {
		case s.C <- snap:
		default:
			select {
			case <-s.C:
			default:
			}
			s.C <- snap
		}
	}
}

// Do applies a member's command and tells everyone.
func (h *Hub) Do(id string, user uuid.UUID, c Command) error {
	if c.PositionMs < 0 || c.PositionMs > maxPosition {
		return ErrInvalid
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	p, ok := h.parties[id]
	if !ok || p.members[user] == nil {
		return ErrNotFound
	}
	switch c.Action {
	case Play:
		p.playing = true
	case Pause:
		p.playing = false
	case Seek:
	default:
		return ErrInvalid
	}
	p.base, p.at = c.PositionMs, h.now()
	h.broadcast(id, p)
	return nil
}
