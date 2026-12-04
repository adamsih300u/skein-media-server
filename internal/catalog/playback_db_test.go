package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

const hour = 3600_000 // ms

// TestPlaybackScoped covers file lookup, progress and the resume list under
// row-level security: hidden libraries are not found, and one user's
// progress never shows up for another.
func TestPlaybackScoped(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	open, secret := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Open', 'movies', '{/a}'), ($2, 'Secret', 'movies', '{/b}')`, open, secret)
	movie := func(lib uuid.UUID, name string) uuid.UUID {
		id := uuid.New()
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, path, container, duration_ms)
			VALUES ($1, $2, 'movie', $1::uuid::text, $3, $3, '/m/' || $3 || '.mkv', 'mkv', $4)`, id, lib, name, int64(hour))
		return id
	}
	heat, ronin, hidden := movie(open, "Heat"), movie(open, "Ronin"), movie(secret, "Hidden")
	series, trailer, hiddenTrailer := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'series', $1::uuid::text, 'Show', 'Show')`, series, open)
	exec(`INSERT INTO extras (id, library_id, parent_id, kind, key, path, name, container) VALUES ($1, $2, $3, 'trailer', $1::uuid::text, '/x/t.mp4', 'Trailer', 'mp4')`, trailer, open, heat)
	exec(`INSERT INTO extras (id, library_id, parent_id, kind, key, path, name) VALUES ($1, $2, $3, 'trailer', $1::uuid::text, '/x/h.mp4', 'Trailer')`, hiddenTrailer, secret, hidden)

	q := dbq.New(pool)
	alice, bob := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{alice, bob} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, AllLibraries: true})

	// File lookup: items, extras, and what must not be playable or visible.
	if _, err := s.File(ctx, heat); !errors.Is(err, db.ErrNoScope) {
		t.Errorf("unscoped File: %v, want ErrNoScope", err)
	}
	if f, err := s.File(aliceCtx, heat); err != nil || f.Path != "/m/Heat.mkv" || f.Extra || f.DurationMs != hour {
		t.Errorf("alice File(Heat) = %+v, %v", f, err)
	}
	if f, err := s.File(aliceCtx, trailer); err != nil || !f.Extra || f.Path != "/x/t.mp4" {
		t.Errorf("alice File(trailer) = %+v, %v", f, err)
	}
	for name, id := range map[string]uuid.UUID{"hidden movie": hidden, "hidden extra": hiddenTrailer, "series": series, "unknown": uuid.New()} {
		if _, err := s.File(aliceCtx, id); !errors.Is(err, ErrNotFound) {
			t.Errorf("alice File(%s) = %v, want ErrNotFound", name, err)
		}
	}
	if _, err := s.File(bobCtx, hidden); err != nil {
		t.Errorf("bob File(hidden movie): %v", err)
	}

	// A stop in the first seconds is not progress.
	if _, err := s.ReportProgress(aliceCtx, heat, 10_000); err != nil {
		t.Fatal(err)
	}
	if page, _ := s.Resume(aliceCtx, 10); page.Total != 0 {
		t.Errorf("resume after a 10s stop: %d items, want 0", page.Total)
	}
	// Heat at 20 minutes, then Ronin at 5: newest first, and only for alice.
	for _, p := range []struct {
		id  uuid.UUID
		pos int64
	}{{heat, 1_200_000}, {ronin, 300_000}} {
		if d, err := s.ReportProgress(aliceCtx, p.id, p.pos); err != nil || d.PositionMs != p.pos || d.Played {
			t.Fatalf("alice progress %d: %+v, %v", p.pos, d, err)
		}
	}
	page, err := s.Resume(aliceCtx, 10)
	if err != nil || page.Total != 2 || page.Items[0].ID != ronin || page.Items[1].ID != heat {
		t.Fatalf("alice resume = %+v, %v", page, err)
	}
	if f, _ := s.File(aliceCtx, heat); f.ResumeMs != 1_200_000 {
		t.Errorf("alice resume position = %d", f.ResumeMs)
	}
	if page, _ := s.Resume(bobCtx, 10); page.Total != 0 {
		t.Errorf("bob sees alice's resume list: %d items", page.Total)
	}
	if f, _ := s.File(bobCtx, heat); f.ResumeMs != 0 {
		t.Errorf("bob sees alice's resume position: %d", f.ResumeMs)
	}

	// Finishing: watched once, resume cleared, play count not bumped again.
	for i := 0; i < 2; i++ {
		d, err := s.ReportProgress(aliceCtx, heat, 95*hour/100)
		if err != nil || !d.Played || d.PositionMs != 0 || d.PlayCount != 1 {
			t.Fatalf("alice finishes Heat (report %d): %+v, %v", i+1, d, err)
		}
	}
	if page, _ := s.Resume(aliceCtx, 10); page.Total != 1 || page.Items[0].ID != ronin {
		t.Errorf("resume after finishing Heat: %+v", page.Items)
	}

	// Hidden items are not found; extras are accepted but keep no state.
	if _, err := s.ReportProgress(aliceCtx, hidden, 1_200_000); !errors.Is(err, ErrNotFound) {
		t.Errorf("alice progress on a hidden movie: %v, want ErrNotFound", err)
	}
	if _, err := s.ReportProgress(aliceCtx, trailer, 60_000); err != nil {
		t.Errorf("alice progress on an extra: %v", err)
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM user_item_data WHERE item_id = $1 OR item_id = $2`, trailer, hidden).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("rows for extra/hidden = %d, %v; want 0", rows, err)
	}
}
