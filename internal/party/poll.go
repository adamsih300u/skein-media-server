package party

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// pollNS makes the connection id of a polling member: one per room and user,
// so every poll from the same person refreshes the same row (ADR 0065).
var pollNS = uuid.MustParse("6f0c1b52-5a3e-4d0f-9a47-0b7c2e1d8f31")

func pollConn(id string, user uuid.UUID, name string) dbq.SeePartyConnParams {
	return dbq.SeePartyConnParams{
		ConnID: uuid.NewSHA1(pollNS, []byte(id+"/"+user.String())), PartyID: id, UserID: user, Name: name,
	}
}

// Poll is for a client that cannot hold a stream open. It keeps the caller in
// the room for 30 seconds and returns the room as it is now. The first call
// joins; the room's rev goes up then and on no other poll.
func (h *Hub) Poll(ctx context.Context, id string, user uuid.UUID, name string) (Snapshot, error) {
	conn := pollConn(id, user, name)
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
		if err := q.SeePartyConn(ctx, conn); err != nil {
			return err
		}
		if in {
			return nil
		}
		return q.TouchParty(ctx, id)
	})
	if err != nil {
		return Snapshot{}, err
	}
	return h.Current(ctx, id)
}

// Quit ends a polling member's stay. The room stops where it was when the
// last member leaves.
func (h *Hub) Quit(ctx context.Context, id string, user uuid.UUID) error {
	conn := pollConn(id, user, "")
	err := h.change(ctx, id, func(q *dbq.Queries) error {
		if err := q.DropPartyConn(ctx, conn.ConnID); err != nil {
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
	if err == ErrNotFound {
		return nil // already gone: nothing to leave
	}
	return err
}
