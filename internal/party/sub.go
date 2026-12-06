package party

import (
	"sync"

	"github.com/google/uuid"
)

// Sub is one member's connection to a room. Read states from C; call Leave
// when the connection ends.
type Sub struct {
	C    chan Snapshot
	hub  *Hub
	id   string
	user uuid.UUID
	once sync.Once
}

// Join adds a member to a room. The same person may join from several tabs;
// they count once. The first state arrives on C at once.
func (h *Hub) Join(id string, user uuid.UUID, name string) (*Sub, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	p, ok := h.parties[id]
	if !ok {
		return nil, ErrNotFound
	}
	m := p.members[user]
	if m == nil {
		if len(p.members) >= maxMembers {
			return nil, ErrFull
		}
		m = &member{name: name}
		p.members[user] = m
	}
	m.conns++
	s := &Sub{C: make(chan Snapshot, 4), hub: h, id: id, user: user}
	p.subs[s] = struct{}{}
	h.broadcast(id, p)
	return s, nil
}

// Leave ends this connection. The member leaves the room with their last one.
func (s *Sub) Leave() {
	s.once.Do(func() {
		h := s.hub
		h.mu.Lock()
		defer h.mu.Unlock()
		p, ok := h.parties[s.id]
		if !ok {
			return
		}
		delete(p.subs, s)
		if m := p.members[s.user]; m != nil {
			if m.conns--; m.conns <= 0 {
				delete(p.members, s.user)
			}
		}
		if len(p.members) == 0 {
			p.emptySince = h.now()
			p.playing = false
		}
		h.broadcast(s.id, p)
	})
}
