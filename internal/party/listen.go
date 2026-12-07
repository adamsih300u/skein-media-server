package party

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"time"
)

const retryAfter = 2 * time.Second

// Run delivers room changes, from any process, to this process's
// connections until ctx ends. It holds one database connection of its own,
// which must reach Postgres directly: a transaction pooler drops LISTEN.
func (h *Hub) Run(ctx context.Context) {
	for ctx.Err() == nil {
		if err := h.listen(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("watch-together updates interrupted", "err", err)
			select {
			case <-ctx.Done():
			case <-time.After(retryAfter):
			}
		}
	}
}

func (h *Hub) listen(ctx context.Context) error {
	pooled, err := h.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	conn := pooled.Hijack() // not one of the request pool's
	defer func() { _ = conn.Close(context.Background()) }()
	if _, err := conn.Exec(ctx, "LISTEN skein_party"); err != nil {
		return err
	}
	// Whatever changed while nobody was listening.
	h.mu.Lock()
	rooms := slices.Collect(maps.Keys(h.subs))
	h.mu.Unlock()
	for _, id := range rooms {
		h.deliver(ctx, id)
	}
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		h.deliver(ctx, n.Payload)
	}
}

// deliver sends a room's state to the connections held here, if any.
func (h *Hub) deliver(ctx context.Context, id string) {
	h.mu.Lock()
	here := len(h.subs[id])
	h.mu.Unlock()
	if here == 0 {
		return
	}
	snap, err := h.Current(ctx, id)
	if err != nil {
		slog.Warn("watch-together state", "err", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs[id] {
		s.send(snap)
	}
}
