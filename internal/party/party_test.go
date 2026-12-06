package party

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestHub() (*Hub, *clock) {
	c := &clock{t: time.Date(2026, 12, 5, 20, 0, 0, 0, time.UTC)}
	h := NewHub()
	h.now = c.now
	return h, c
}

func last(s *Sub) Snapshot {
	var snap Snapshot
	for {
		select {
		case snap = <-s.C:
		default:
			return snap
		}
	}
}

func TestRoomKeepsOneClock(t *testing.T) {
	h, clk := newTestHub()
	item := uuid.New()
	id, err := h.Create(item)
	if err != nil {
		t.Fatal(err)
	}
	ann, bob := uuid.New(), uuid.New()
	a, err := h.Join(id, ann, "Ann")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := h.Join(id, bob, "Bob")

	if err := h.Do(id, ann, Command{Play, 10_000}); err != nil {
		t.Fatal(err)
	}
	clk.advance(3 * time.Second)
	if s := last(b); !s.Playing || s.PositionMs != 10_000 || len(s.Members) != 2 || s.ItemID != item {
		t.Errorf("bob at play: %+v", s)
	}
	if cur, _ := h.Current(id); cur.PositionMs != 13_000 {
		t.Errorf("a playing room moves on: %d, want 13000", cur.PositionMs)
	}
	if err := h.Do(id, bob, Command{Pause, 13_500}); err != nil {
		t.Fatal(err)
	}
	clk.advance(10 * time.Second)
	if s := last(a); s.Playing || s.PositionMs != 13_500 {
		t.Errorf("a paused room holds still: %+v", s)
	}
	if err := h.Do(id, ann, Command{Seek, 60_000}); err != nil {
		t.Fatal(err)
	}
	if s := last(b); s.Playing || s.PositionMs != 60_000 {
		t.Errorf("seek keeps pause: %+v", s)
	}
}

func TestRoomRules(t *testing.T) {
	h, clk := newTestHub()
	id, _ := h.Create(uuid.New())
	ann, stranger := uuid.New(), uuid.New()
	a, _ := h.Join(id, ann, "Ann")

	if err := h.Do(id, stranger, Command{Play, 0}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a non-member steered the room: %v", err)
	}
	if err := h.Do(id, ann, Command{Seek, -1}); !errors.Is(err, ErrInvalid) {
		t.Errorf("negative position: %v", err)
	}
	if err := h.Do(id, ann, Command{"rewind", 0}); !errors.Is(err, ErrInvalid) {
		t.Errorf("unknown action: %v", err)
	}
	if _, err := h.Join("nope", ann, "Ann"); !errors.Is(err, ErrNotFound) {
		t.Errorf("joined a missing room: %v", err)
	}

	// Two tabs are one member, who stays until the last tab closes.
	a2, _ := h.Join(id, ann, "Ann")
	if s := last(a2); len(s.Members) != 1 {
		t.Errorf("one person in two tabs: %v", s.Members)
	}
	a.Leave()
	if err := h.Do(id, ann, Command{Play, 5}); err != nil {
		t.Errorf("a member with a tab left was dropped: %v", err)
	}
	a2.Leave()
	a2.Leave() // leaving twice is harmless
	if err := h.Do(id, ann, Command{Play, 5}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a member who left steered the room: %v", err)
	}

	// An empty room is dropped after a while, a used one is not.
	clk.advance(emptyTimeout + time.Minute)
	if _, err := h.Create(uuid.New()); err != nil {
		t.Fatal(err)
	}
	if _, ok := h.Item(id); ok {
		t.Error("an empty room outlived its timeout")
	}
}

func TestRoomFull(t *testing.T) {
	h, _ := newTestHub()
	id, _ := h.Create(uuid.New())
	for range maxMembers {
		if _, err := h.Join(id, uuid.New(), "x"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.Join(id, uuid.New(), "late"); !errors.Is(err, ErrFull) {
		t.Errorf("a full room admitted another: %v", err)
	}
}
