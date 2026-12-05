package catalog

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestWatchBudget covers crediting viewing time from progress reports, the
// rolling window, and that nobody sees or spends anyone else's allowance.
func TestWatchBudget(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, movie := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Films', 'movies', '{/a}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, path, container, duration_ms)
		VALUES ($1, $2, 'movie', 'm', 'Heat', 'Heat', '/m/heat.mkv', 'mkv', 7200000)`, movie, lib)

	q := dbq.New(pool)
	mk := func(name string) context.Context {
		id := uuid.New()
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: id, Name: name, PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
		exec(`INSERT INTO watch_budgets (user_id, max_minutes, window_hours) VALUES ($1, 10, 24)`, id)
		return db.WithScope(ctx, db.Scope{UserID: id, AllLibraries: true})
	}
	alice, bob := mk("alice"), mk("bob")
	sc, _ := db.ScopeFrom(alice)
	aliceID := sc.UserID
	status := func(c context.Context, exempt bool) (used int, exhausted bool, next *time.Time) {
		t.Helper()
		st, err := s.Budget(c, exempt)
		if err != nil {
			t.Fatal(err)
		}
		return st.UsedSeconds, st.Exhausted(), st.NextAt
	}
	logAt := func(ago time.Duration, secs int) {
		exec(`INSERT INTO watch_log (user_id, minute, seconds) VALUES ($1, date_trunc('minute', now() - make_interval(secs => $2::float8)), $3)
			ON CONFLICT (user_id, minute) DO UPDATE SET seconds = watch_log.seconds + EXCLUDED.seconds`,
			aliceID, ago.Seconds(), secs)
	}

	// A user with no budget row is unlimited.
	exec(`DELETE FROM watch_budgets WHERE user_id = $1`, aliceID)
	logAt(time.Hour, 9999)
	if st, _ := s.Budget(alice, false); st.Limit != nil || st.Exhausted() {
		t.Fatalf("no budget set must mean unlimited: %+v", st)
	}
	exec(`DELETE FROM watch_log`)
	exec(`INSERT INTO watch_budgets (user_id, max_minutes, window_hours) VALUES ($1, 10, 24)`, aliceID)

	// Viewing outside the window doesn't count; inside it does.
	logAt(25*time.Hour, 600)
	logAt(2*time.Hour, 300)
	if used, ex, _ := status(alice, false); used != 300 || ex {
		t.Fatalf("used = %d exhausted = %v, want 300 false", used, ex)
	}

	// Two reports ten seconds apart credit about ten seconds.
	exec(`INSERT INTO watch_cursor (user_id, item_id, at, position_ms) VALUES ($1, $2, now() - interval '10 seconds', 60000)`, aliceID, movie)
	if _, err := s.ReportProgress(alice, movie, 70_000); err != nil {
		t.Fatal(err)
	}
	if used, _, _ := status(alice, false); used < 308 || used > 312 {
		t.Fatalf("after a 10 s report used = %d, want about 310", used)
	}

	// A paused report (same position) credits nothing.
	before, _, _ := status(alice, false)
	exec(`UPDATE watch_cursor SET at = now() - interval '10 seconds' WHERE user_id = $1`, aliceID)
	if _, err := s.ReportProgress(alice, movie, 70_000); err != nil {
		t.Fatal(err)
	}
	if after, _, _ := status(alice, false); after != before {
		t.Fatalf("a paused report credited %d s", after-before)
	}

	// Spending the rest exhausts the budget; the next slot is when the
	// oldest viewing in the window ages out.
	logAt(time.Hour, 300)
	used, ex, next := status(alice, false)
	if !ex || next == nil {
		t.Fatalf("used = %d exhausted = %v next = %v, want exhausted with a next time", used, ex, next)
	}
	if want := time.Now().Add(22 * time.Hour); next.Before(want.Add(-2*time.Minute)) || next.After(want.Add(2*time.Minute)) {
		t.Errorf("next slot %v, want about %v", next, want)
	}

	// Admins are exempt, and bob sees nothing of alice's viewing.
	if _, ex, _ := status(alice, true); ex {
		t.Error("an exempt caller was refused")
	}
	if used, ex, _ := status(bob, false); used != 0 || ex {
		t.Errorf("bob sees used = %d exhausted = %v, want 0 false", used, ex)
	}
}
