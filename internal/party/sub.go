package party

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Sub is one member's connection to a room. Read states from C, call Beat
// every few seconds, and Leave when the connection ends.
type Sub struct {
	C    chan Snapshot
	hub  *Hub
	conn dbq.SeePartyConnParams
	rev  int64 // newest sent, guarded by hub.mu
	once sync.Once
}

// Join adds a member to a room. The same person may join from several tabs;
// they count once. The first state arrives on C at once.
func (h *Hub) Join(ctx context.Context, id string, user uuid.UUID, name string) (*Sub, error) {
	s := &Sub{
		C: make(chan Snapshot, 4), hub: h,
		conn: dbq.SeePartyConnParams{ConnID: uuid.New(), PartyID: id, UserID: user, Name: name},
	}
	h.mu.Lock()
	if h.subs[id] == nil {
		h.subs[id] = map[*Sub]struct{}{}
	}
	h.subs[id][s] = struct{}{}
	h.mu.Unlock()

	err := h.change(ctx, id, func(q *dbq.Queries) error {
		if err := q.FreezeParties(ctx, &id); err != nil {
			return err
		}
		rows, err := q.PartyMembers(ctx, id)
		if err != nil {
			return err
		}
		in := slices.ContainsFunc(rows, func(r dbq.PartyMembersRow) bool { return r.UserID == user })
		if !in && len(rows) >= maxMembers {
			return ErrFull
		}
		if err := q.SeePartyConn(ctx, s.conn); err != nil {
			return err
		}
		return q.TouchParty(ctx, id)
	})
	if err != nil {
		h.forget(s)
		return nil, err
	}
	snap, err := h.Current(ctx, id)
	if err != nil {
		s.Leave()
		return nil, err
	}
	h.mu.Lock()
	s.send(snap)
	h.mu.Unlock()
	return s, nil
}

// send queues a state unless a newer one went already. A member who is
// behind loses the oldest: each snapshot is complete. Callers hold hub.mu.
func (s *Sub) send(snap Snapshot) {
	if snap.Rev < s.rev {
		return
	}
	s.rev = snap.Rev
	for {
		select {
		case s.C <- snap:
			return
		default:
		}
		select {
		case <-s.C:
		default:
		}
	}
}

// Beat says this connection is alive and returns the room as it is now.
func (s *Sub) Beat(ctx context.Context) (Snapshot, error) {
	if err := dbq.New(s.hub.pool).SeePartyConn(ctx, s.conn); err != nil {
		return Snapshot{}, err
	}
	return s.hub.Current(ctx, s.conn.PartyID)
}

func (h *Hub) forget(s *Sub) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := s.conn.PartyID
	delete(h.subs[id], s)
	if len(h.subs[id]) == 0 {
		delete(h.subs, id)
	}
}

// Leave ends this connection. The member leaves the room with their last one.
// It works after the request that joined has been cancelled.
func (s *Sub) Leave() {
	s.once.Do(func() {
		s.hub.forget(s)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		id := s.conn.PartyID
		err := s.hub.change(ctx, id, func(q *dbq.Queries) error {
			if err := q.DropPartyConn(ctx, s.conn.ConnID); err != nil {
				return err
			}
			rows, err := q.PartyMembers(ctx, id)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				return q.EmptyParty(ctx, id)
			}
			return q.TouchParty(ctx, id)
		})
		if err != nil {
			slog.Warn("leave watch-together room", "err", err) // the row ages out
		}
	})
}
