package catalog

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestInviteToRoom covers an invite as a recommendation with a room (ADR 0065).
func TestInviteToRoom(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, heat := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Open', 'movies', '{/a}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, path, container, tags)
		VALUES ($1, $2, 'movie', $1::uuid::text, 'Heat', 'Heat', '/m/heat.mkv', 'mkv', '{}')`, heat, lib)
	q := dbq.New(pool)
	mk := func(name string) uuid.UUID {
		id := uuid.New()
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: id, Name: name, PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	alice, bob := mk("alice"), mk("bob")
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, AllLibraries: true})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, AllLibraries: true})
	room := func(id string) { exec(`INSERT INTO parties (id, item_id) VALUES ($1, $2)`, id, heat) }
	inbox := func() []Recommendation {
		t.Helper()
		got, err := s.Recommendations(bobCtx, 10)
		if err != nil {
			t.Fatal(err)
		}
		return got.Items
	}

	// An invite to a room that exists shows with its room.
	room("r1")
	if err := s.Invite(aliceCtx, heat, bob, "come on", "r1"); err != nil {
		t.Fatal(err)
	}
	if got := inbox(); len(got) != 1 || got[0].PartyID != "r1" || got[0].Item.ID != heat {
		t.Fatalf("inbox = %+v, want one invite to r1", got)
	}

	// Watching the title does not clear an invite.
	if _, err := s.SetPlayed(bobCtx, heat, true); err != nil {
		t.Fatal(err)
	}
	if got := inbox(); len(got) != 1 {
		t.Fatalf("watched title cleared the invite: %d", len(got))
	}

	// The invite goes when its room does.
	exec(`DELETE FROM parties WHERE id = 'r1'`)
	if got := inbox(); len(got) != 0 {
		t.Fatalf("invite to a gone room still shows: %d", len(got))
	}

	// A dismissed invite stays dismissed for the same room, and a new room reaches bob.
	room("r2")
	if err := s.Invite(aliceCtx, heat, bob, "", "r2"); err != nil {
		t.Fatal(err)
	}
	got := inbox()
	if len(got) != 1 || got[0].PartyID != "r2" {
		t.Fatalf("inbox = %+v, want one invite to r2", got)
	}
	if err := s.Unrecommend(bobCtx, got[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Invite(aliceCtx, heat, bob, "again", "r2"); err != nil {
		t.Fatal(err)
	}
	if got := inbox(); len(got) != 0 {
		t.Errorf("dismissed invite came back for the same room: %d", len(got))
	}
	room("r3")
	if err := s.Invite(aliceCtx, heat, bob, "new room", "r3"); err != nil {
		t.Fatal(err)
	}
	if got := inbox(); len(got) != 1 || got[0].PartyID != "r3" {
		t.Errorf("inbox = %+v, want one invite to r3", got)
	}
}
