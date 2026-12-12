package party

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// await reads states until one satisfies ok.
func await(t *testing.T, s *Sub, what string, ok func(Snapshot) bool) Snapshot {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case snap := <-s.C:
			if ok(snap) {
				return snap
			}
		case <-deadline:
			t.Fatalf("never saw %s", what)
		}
	}
}

func users(t *testing.T, pool *pgxpool.Pool, n int) []uuid.UUID {
	t.Helper()
	ids := make([]uuid.UUID, n)
	for i := range ids {
		ids[i] = uuid.New()
		if _, err := pool.Exec(context.Background(),
			"INSERT INTO users (id, name, password_hash) VALUES ($1, $2, '')", ids[i], ids[i].String()); err != nil {
			t.Fatal(err)
		}
	}
	return ids
}

// Two hubs stand for two api processes sharing one database.
func TestRoomAcrossProcesses(t *testing.T) {
	pool := dbtest.Fresh(t, 8)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	one, two := NewHub(pool), NewHub(pool)
	go one.Run(ctx)
	go two.Run(ctx)
	u := users(t, pool, 3)
	ann, bob, stranger := u[0], u[1], u[2]
	item := uuid.New()
	id, err := one.Create(ctx, item)
	if err != nil {
		t.Fatal(err)
	}
	a, err := one.Join(ctx, id, ann, "Ann")
	if err != nil {
		t.Fatal(err)
	}
	b, err := two.Join(ctx, id, bob, "Bob")
	if err != nil {
		t.Fatal(err)
	}
	await(t, a, "Bob arriving", func(s Snapshot) bool { return len(s.Members) == 2 })

	if err := two.Do(ctx, id, bob, Command{Play, 10_000}); err != nil {
		t.Fatal(err)
	}
	await(t, a, "Bob's play", func(s Snapshot) bool { return s.Playing && s.PositionMs >= 10_000 && s.ItemID == item })
	if _, err := pool.Exec(ctx, "UPDATE parties SET changed_at = changed_at - interval '3 seconds'"); err != nil {
		t.Fatal(err)
	}
	if s, _ := one.Current(ctx, id); s.PositionMs < 13_000 || s.PositionMs > 18_000 {
		t.Errorf("a playing room moves on: %d", s.PositionMs)
	}
	if err := one.Do(ctx, id, ann, Command{Pause, 13_500}); err != nil {
		t.Fatal(err)
	}
	await(t, b, "Ann's pause", func(s Snapshot) bool { return !s.Playing && s.PositionMs == 13_500 })
	if err := one.Do(ctx, id, ann, Command{Seek, 60_000}); err != nil {
		t.Fatal(err)
	}
	await(t, b, "a seek that keeps the pause", func(s Snapshot) bool { return !s.Playing && s.PositionMs == 60_000 })

	for name, c := range map[string]struct {
		user uuid.UUID
		cmd  Command
		want error
	}{
		"a non-member":      {stranger, Command{Play, 0}, ErrNotFound},
		"a negative place":  {ann, Command{Seek, -1}, ErrInvalid},
		"an unknown action": {ann, Command{"rewind", 0}, ErrInvalid},
	} {
		if err := one.Do(ctx, id, c.user, c.cmd); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := one.Join(ctx, "nope", ann, "Ann"); !errors.Is(err, ErrNotFound) {
		t.Errorf("joined a missing room: %v", err)
	}

	b.Leave()
	b.Leave() // harmless
	await(t, a, "Bob leaving", func(s Snapshot) bool { return len(s.Members) == 1 })
	if err := two.Do(ctx, id, bob, Command{Play, 5}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a member who left steered the room: %v", err)
	}
}

func TestRoomAgesOut(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	h := NewHub(pool)
	ann := users(t, pool, 1)[0]
	id, _ := h.Create(ctx, uuid.New())
	if _, err := h.Join(ctx, id, ann, "Ann"); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string) {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	// The process holding Ann died: no more beats.
	exec("UPDATE party_members SET seen_at = seen_at - interval '1 minute'")
	if s, _ := h.Current(ctx, id); len(s.Members) != 0 {
		t.Errorf("a silent connection still counts: %v", s.Members)
	}
	if _, err := h.Create(ctx, uuid.New()); err != nil {
		t.Fatal(err)
	}
	exec("UPDATE parties SET empty_since = empty_since - interval '31 minutes'")
	if _, err := h.Create(ctx, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Current(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("an empty room outlived its timeout: %v", err)
	}
}

// A room whose process died does not play on without anyone.
func TestRoomStopsWhereItWasLeft(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	h := NewHub(pool)
	ann := users(t, pool, 1)[0]
	id, _ := h.Create(ctx, uuid.New())
	if _, err := h.Join(ctx, id, ann, "Ann"); err != nil {
		t.Fatal(err)
	}
	if err := h.Do(ctx, id, ann, Command{Play, 10_000}); err != nil {
		t.Fatal(err)
	}
	// An hour ago: played for 20 seconds, then silence.
	for _, sql := range []string{
		"UPDATE parties SET changed_at = changed_at - interval '1 hour'",
		"UPDATE party_members SET seen_at = seen_at - interval '1 hour' + interval '20 seconds'",
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	s, err := h.Join(ctx, id, ann, "Ann")
	if err != nil {
		t.Fatal(err)
	}
	got := await(t, s, "the room on return", func(Snapshot) bool { return true })
	if got.Playing || got.PositionMs < 29_000 || got.PositionMs > 35_000 {
		t.Errorf("playing=%v at %d, want paused near 30000", got.Playing, got.PositionMs)
	}
}

func TestRoomFull(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	h := NewHub(pool)
	u := users(t, pool, maxMembers+1)
	id, _ := h.Create(ctx, uuid.New())
	for _, user := range u[:maxMembers] {
		if _, err := h.Join(ctx, id, user, "x"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.Join(ctx, id, u[maxMembers], "late"); !errors.Is(err, ErrFull) {
		t.Errorf("a full room admitted another: %v", err)
	}
	if _, err := h.Join(ctx, id, u[0], "x"); err != nil {
		t.Errorf("a second tab was refused: %v", err)
	}
}

// A client that polls joins once, stays in for as long as it polls, and
// leaves on request (ADR 0065).
func TestPollJoinsOnce(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	hub := NewHub(pool)
	ann := users(t, pool, 1)[0]
	id, err := hub.Create(ctx, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	first, err := hub.Poll(ctx, id, ann, "Ann")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Members) != 1 || first.Members[0] != "Ann" {
		t.Fatalf("members after first poll = %v", first.Members)
	}
	second, err := hub.Poll(ctx, id, ann, "Ann")
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Members) != 1 || second.Rev != first.Rev {
		t.Errorf("second poll: members %v, rev %d, want one member and rev %d", second.Members, second.Rev, first.Rev)
	}
	if _, err := hub.Poll(ctx, "nope", ann, "Ann"); !errors.Is(err, ErrNotFound) {
		t.Errorf("poll of a missing room: %v, want ErrNotFound", err)
	}
	if err := hub.Quit(ctx, id, ann); err != nil {
		t.Fatal(err)
	}
	left, err := hub.Current(ctx, id)
	if err != nil || len(left.Members) != 0 {
		t.Errorf("after leaving: %+v, %v", left.Members, err)
	}
}
