package budget

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC)

func TestCredit(t *testing.T) {
	for _, c := range []struct {
		name string
		gap  time.Duration
		prev int64
		pos  int64
		want int
	}{
		{"playing", 10 * time.Second, 60_000, 70_000, 10},
		{"paused, same position", 10 * time.Second, 60_000, 60_000, 0},
		{"seek back", 10 * time.Second, 60_000, 20_000, 0},
		{"seek forward credits only wall time", 10 * time.Second, 60_000, 3_600_000, 10},
		{"slow motion credits position", 10 * time.Second, 60_000, 65_000, 5},
		{"long silence starts over", 5 * time.Minute, 60_000, 360_000, 0},
		{"same instant", 0, 60_000, 70_000, 0},
	} {
		if got := Credit(t0, c.prev, t0.Add(c.gap), c.pos); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestEvaluate(t *testing.T) {
	lim := &Limit{Minutes: 60, Hours: 24} // 3600 s per day
	at := func(h int) time.Time { return t0.Add(-time.Duration(h) * time.Hour) }
	now := t0

	if st := Evaluate(nil, []Bucket{{at(1), 99999}}, now); st.Limit != nil || st.Exhausted() {
		t.Errorf("no limit must be unlimited: %+v", st)
	}

	st := Evaluate(lim, []Bucket{{at(2), 1200}, {at(1), 600}}, now)
	if st.Exhausted() || st.UsedSeconds != 1800 || st.LeftSeconds() != 1800 || st.NextAt != nil {
		t.Errorf("under limit: %+v", st)
	}

	// Viewing older than the window no longer counts.
	if st := Evaluate(lim, []Bucket{{at(25), 3000}, {at(1), 600}}, now); st.UsedSeconds != 600 {
		t.Errorf("aged-out viewing counted: %+v", st)
	}

	// Exhausted: the oldest bucket frees enough once it ages out.
	st = Evaluate(lim, []Bucket{{at(20), 1800}, {at(10), 1800}, {at(1), 600}}, now)
	if !st.Exhausted() || st.LeftSeconds() != 0 || st.NextAt == nil {
		t.Fatalf("expected exhausted with a next time: %+v", st)
	}
	if want := at(20).Add(24 * time.Hour); !st.NextAt.Equal(want) {
		t.Errorf("next slot %v, want %v", st.NextAt, want)
	}

	// A big recent chunk needs more than one bucket to age out.
	st = Evaluate(lim, []Bucket{{at(20), 600}, {at(3), 3600}}, now)
	if want := at(3).Add(24 * time.Hour); st.NextAt == nil || !st.NextAt.Equal(want) {
		t.Errorf("next slot %v, want %v", st.NextAt, want)
	}
}

func TestValid(t *testing.T) {
	for l, want := range map[Limit]bool{
		{60, 24}: true, {1, 1}: true, {MaxMinutes, MaxWindowHours}: true,
		{0, 24}: false, {60, 0}: false, {MaxMinutes + 1, 24}: false, {60, MaxWindowHours + 1}: false,
	} {
		if l.Valid() != want {
			t.Errorf("%+v valid = %v, want %v", l, l.Valid(), want)
		}
	}
}
