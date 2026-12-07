// Package party keeps watch-together rooms. A room holds one item and one
// shared play state. The database is the clock: every change is stamped when
// it arrives, and members are sent the position as of the moment of reading,
// so no member's clock matters and members may be connected to different
// processes (ADR 0011).
//
// Who may join is decided by the caller (the item must be visible to them)
// and by the room's unguessable id.
package party

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Limits on rooms.
const (
	maxParties  = 500
	maxMembers  = 20
	maxPosition = int64(7 * 24 * time.Hour / time.Millisecond)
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

// Hub is one process's view of the rooms: the database, and the connections
// it is holding open.
type Hub struct {
	pool *pgxpool.Pool

	mu   sync.Mutex
	subs map[string]map[*Sub]struct{} // by room id
}

// NewHub returns a hub over pool. Run delivers changes to its connections.
func NewHub(pool *pgxpool.Pool) *Hub {
	return &Hub{pool: pool, subs: map[string]map[*Sub]struct{}{}}
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand does not fail on supported platforms
	return base64.RawURLEncoding.EncodeToString(b)
}

// Create opens a room for an item and returns its id.
func (h *Hub) Create(ctx context.Context, item uuid.UUID) (string, error) {
	q := dbq.New(h.pool)
	if err := q.FreezeParties(ctx, nil); err != nil { // before the sweep drops who was last seen
		return "", err
	}
	if err := q.SweepParties(ctx); err != nil {
		return "", err
	}
	n, err := q.CountParties(ctx)
	if err != nil {
		return "", err
	}
	if n >= maxParties {
		return "", ErrBusy
	}
	id := newID()
	return id, q.InsertParty(ctx, dbq.InsertPartyParams{ID: id, ItemID: item})
}

// Current is the room as it is now.
func (h *Hub) Current(ctx context.Context, id string) (Snapshot, error) {
	q := dbq.New(h.pool)
	p, err := q.GetParty(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Snapshot{}, ErrNotFound
	}
	if err != nil {
		return Snapshot{}, err
	}
	rows, err := q.PartyMembers(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	names := make([]string, len(rows))
	for i, r := range rows {
		names[i] = r.Name
	}
	slices.Sort(names)
	return Snapshot{ID: id, ItemID: p.ItemID, Playing: p.Playing, PositionMs: p.NowMs, Members: names, Rev: p.Rev}, nil
}

// change runs fn with the room locked, then tells every process.
func (h *Hub) change(ctx context.Context, id string, fn func(q *dbq.Queries) error) error {
	return pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		q := dbq.New(tx)
		if _, err := q.LockParty(ctx, id); errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if err := fn(q); err != nil {
			return err
		}
		return q.NotifyParty(ctx, id)
	})
}

// Do applies a member's command and tells everyone.
func (h *Hub) Do(ctx context.Context, id string, user uuid.UUID, c Command) error {
	if c.PositionMs < 0 || c.PositionMs > maxPosition {
		return ErrInvalid
	}
	var playing *bool
	switch c.Action {
	case Play, Pause:
		v := c.Action == Play
		playing = &v
	case Seek:
	default:
		return ErrInvalid
	}
	return h.change(ctx, id, func(q *dbq.Queries) error {
		rows, err := q.PartyMembers(ctx, id)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(rows, func(r dbq.PartyMembersRow) bool { return r.UserID == user }) {
			return ErrNotFound
		}
		return q.SteerParty(ctx, dbq.SteerPartyParams{ID: id, Playing: playing, PositionMs: c.PositionMs})
	})
}
