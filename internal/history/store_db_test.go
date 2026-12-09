package history_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/history"
)

// An account's history holds its own finished and unfinished titles, newest
// first, and signing in records when.
func TestListAndSignInTimes(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	svc := auth.NewService(pool, t.TempDir())
	kid, err := svc.CreateUser(ctx, auth.NewUser{Name: "kid", Password: "password-kid", AllLibraries: true})
	if err != nil {
		t.Fatal(err)
	}
	other, err := svc.CreateUser(ctx, auth.NewUser{Name: "other", Password: "password-other", AllLibraries: true})
	if err != nil {
		t.Fatal(err)
	}
	if kid.LastSignInAt != nil || kid.LastActiveAt != nil {
		t.Error("a new account has activity")
	}

	lib, done, half := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', '{/m}')`, lib)
	for id, name := range map[uuid.UUID]string{done: "Heat", half: "Ronin"} {
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, path, mtime, duration_ms)
			VALUES ($1, $2, 'movie', $3, $3, $3, $3, now(), 6000000)`, id, lib, name)
	}
	exec(`INSERT INTO user_item_data (user_id, item_id, played, play_count, last_played_at)
		VALUES ($1, $2, true, 1, '2026-01-01T00:00:00Z')`, kid.ID, done)
	exec(`INSERT INTO user_item_data (user_id, item_id, position_ms, last_played_at)
		VALUES ($1, $2, 90000, '2026-02-01T00:00:00Z')`, kid.ID, half)

	store := history.New(pool)
	page, err := store.List(ctx, kid.ID, history.Movies, 0)
	if err != nil {
		t.Fatal(err)
	}
	e := page.Entries
	if len(e) != 2 || e[0].Title != "Ronin" || e[0].Finished || e[0].PositionMs != 90000 ||
		e[1].Title != "Heat" || !e[1].Finished || page.Next != 0 {
		t.Errorf("history: %+v", page)
	}
	for _, c := range []struct {
		user  uuid.UUID
		group history.Group
	}{{other.ID, history.Movies}, {kid.ID, history.Music}, {kid.ID, history.Videos}} {
		if p, err := store.List(ctx, c.user, c.group, 0); err != nil || len(p.Entries) != 0 {
			t.Errorf("%s: %+v %v, want nothing", c.group, p, err)
		}
	}

	if _, err := svc.Login(ctx, auth.Credentials{Name: "kid", Password: "password-kid"}); err != nil {
		t.Fatal(err)
	}
	after, err := svc.User(ctx, kid.ID)
	if err != nil || after.LastSignInAt == nil || after.LastActiveAt == nil {
		t.Errorf("after sign-in: %+v %v", after, err)
	}
}
