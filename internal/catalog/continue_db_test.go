package catalog

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestContinue covers the combined row: an unfinished episode beats the next
// one, the look-back drops old titles, a dismissal lasts until the caller
// watches again, and nobody dismisses what they can't see.
func TestContinue(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	library, show, movie := uuid.New(), uuid.New(), uuid.New()
	e1, e2, e3 := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Mixed', 'shows', '{/tv}')`, library)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'series', 's', 'Show', 'show')`, show, library)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, path, container, duration_ms)
		VALUES ($1, $2, 'movie', 'm', 'Heat', 'heat', '/m/heat.mkv', 'mkv', $3)`, movie, library, int64(hour))
	exec(`INSERT INTO items (id, library_id, series_id, kind, key, name, sort_name, parent_index_number, index_number, path, container, duration_ms) VALUES
		($1, $4, $5, 'episode', 'a', 'One', 'one', 1, 1, '/tv/1.mkv', 'mkv', $6),
		($2, $4, $5, 'episode', 'b', 'Two', 'two', 1, 2, '/tv/2.mkv', 'mkv', $6),
		($3, $4, $5, 'episode', 'c', 'Three', 'three', 1, 3, '/tv/3.mkv', 'mkv', $6)`, e1, e2, e3, library, show, int64(hour))

	alice, bob := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{alice, bob} {
		if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	mine := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{library}})
	blind := db.WithScope(ctx, db.Scope{UserID: bob})
	ids := func(c context.Context, days int) []uuid.UUID {
		t.Helper()
		page, err := s.Continue(c, days, 10)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]uuid.UUID, len(page.Items))
		for i, it := range page.Items {
			out[i] = it.ID
		}
		return out
	}
	want := func(label string, got []uuid.UUID, wantIDs ...uuid.UUID) {
		t.Helper()
		if len(got) != len(wantIDs) {
			t.Fatalf("%s: got %v, want %v", label, got, wantIDs)
		}
		for i := range got {
			if got[i] != wantIDs[i] {
				t.Fatalf("%s: got %v, want %v", label, got, wantIDs)
			}
		}
	}

	// A watched episode three days ago makes episode two the next one up.
	when := time.Now().Add(-72 * time.Hour)
	if _, err := s.SetPlayedAt(mine, e1, true, &when); err != nil {
		t.Fatal(err)
	}
	want("next up", ids(mine, 14), e2)

	// A half-watched movie is newer, so it comes first.
	if _, err := s.ReportProgress(mine, movie, 1_200_000); err != nil {
		t.Fatal(err)
	}
	want("movie and next up", ids(mine, 14), movie, e2)

	// Half-watching episode two replaces the next-up card: the show shows once.
	if _, err := s.ReportProgress(mine, e2, 1_200_000); err != nil {
		t.Fatal(err)
	}
	want("show once", ids(mine, 14), e2, movie)

	// The look-back drops a title last watched a month ago; any time keeps it.
	exec(`UPDATE user_item_data SET last_played_at = now() - interval '30 days' WHERE item_id = $1`, movie)
	want("14 days", ids(mine, 14), e2)
	want("90 days", ids(mine, 90), e2, movie)
	want("any time", ids(mine, 0), e2, movie)

	// Dismissing an episode sets its whole show aside, until it is watched again.
	if err := s.DismissContinue(mine, e2); err != nil {
		t.Fatal(err)
	}
	want("dismissed", ids(mine, 0), movie)
	if _, err := s.ReportProgress(mine, e2, 1_500_000); err != nil {
		t.Fatal(err)
	}
	want("watched again", ids(mine, 0), e2, movie)

	// Hidden or unsupported items are not found, and nothing leaks across users.
	if err := s.DismissContinue(blind, e2); !errors.Is(err, ErrNotFound) {
		t.Errorf("dismiss a hidden episode: %v, want ErrNotFound", err)
	}
	if err := s.DismissContinue(mine, show); !errors.Is(err, ErrNotFound) {
		t.Errorf("dismiss a series: %v, want ErrNotFound", err)
	}
	want("another user", ids(db.WithScope(ctx, db.Scope{UserID: bob, AllLibraries: true}), 0))
}
