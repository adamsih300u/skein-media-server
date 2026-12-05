package catalog

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func names(ps []Recipient) map[string]bool {
	out := map[string]bool{}
	for _, p := range ps {
		out[p.Name] = true
	}
	return out
}

// TestRecommendScoped covers who can be recommended what, and who can see
// a recommendation, under row-level security.
func TestRecommendScoped(t *testing.T) {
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
	movie := func(lib uuid.UUID, name string, tags ...string) uuid.UUID {
		id := uuid.New()
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, path, container, tags)
			VALUES ($1, $2, 'movie', $1::uuid::text, $3, $3, '/m/' || $3 || '.mkv', 'mkv', $4)`, id, lib, name, append([]string{}, tags...))
		return id
	}
	heat, adult, hidden := movie(open, "Heat"), movie(open, "Adult", "adult"), movie(secret, "Hidden")

	q := dbq.New(pool)
	mk := func(name string) uuid.UUID {
		id := uuid.New()
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: id, Name: name, PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	alice, bob, carol, dave, erin := mk("alice"), mk("bob"), mk("carol"), mk("dave"), mk("erin")
	exec(`UPDATE users SET all_libraries = false WHERE id = $1`, bob)
	exec(`INSERT INTO user_library_access (user_id, library_id) VALUES ($1, $2)`, bob, open)
	exec(`UPDATE users SET block_tags = '{adult}' WHERE id = $1`, carol)
	exec(`UPDATE users SET accept_recommendations = false WHERE id = $1`, dave)
	exec(`UPDATE users SET disabled = true WHERE id = $1`, erin)

	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, AllLibraries: true})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, Libraries: []uuid.UUID{open}})
	carolCtx := db.WithScope(ctx, db.Scope{UserID: carol, AllLibraries: true, BlockTags: []string{"adult"}})

	// The picker lists only users who can see the item and accept.
	for _, c := range []struct {
		name string
		item uuid.UUID
		want []string
		not  []string
	}{
		{"open movie", heat, []string{"bob", "carol"}, []string{"alice", "dave", "erin"}},
		{"tagged movie", adult, []string{"bob"}, []string{"carol"}},
		{"hidden library", hidden, []string{"carol"}, []string{"bob"}},
	} {
		got, err := s.RecommendTargets(aliceCtx, c.item)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		have := names(got.Candidates)
		for _, w := range c.want {
			if !have[w] {
				t.Errorf("%s: %s missing from picker %v", c.name, w, have)
			}
		}
		for _, n := range c.not {
			if have[n] {
				t.Errorf("%s: %s must not be in the picker", c.name, n)
			}
		}
	}
	// A caller who can't see the item can't ask who may get it.
	if _, err := s.RecommendTargets(bobCtx, hidden); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob picker for hidden item: %v, want ErrNotFound", err)
	}
	if _, err := s.RecommendTargets(ctx, heat); !errors.Is(err, db.ErrNoScope) {
		t.Errorf("unscoped picker: %v, want ErrNoScope", err)
	}

	// Recipients who can't have the item look the same as a missing one.
	for name, c := range map[string]struct{ item, to uuid.UUID }{
		"hidden item to bob": {hidden, bob}, "tagged item to carol": {adult, carol},
		"opted out": {heat, dave}, "disabled": {heat, erin}, "self": {heat, alice}, "unknown user": {heat, uuid.New()},
	} {
		if err := s.Recommend(aliceCtx, c.item, c.to, ""); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v, want ErrNotFound", name, err)
		}
	}
	if err := s.Recommend(bobCtx, hidden, carol, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob recommending a hidden item: %v, want ErrNotFound", err)
	}
	if err := s.Recommend(aliceCtx, heat, bob, string(make([]rune, MaxNoteLen+1))); !errors.Is(err, ErrNoteTooLong) {
		t.Errorf("long note: %v, want ErrNoteTooLong", err)
	}

	// Alice sends Heat to bob and carol. Only the recipient sees it, with the sender's name.
	if err := s.Recommend(aliceCtx, heat, bob, "you'll like this"); err != nil {
		t.Fatal(err)
	}
	if err := s.Recommend(aliceCtx, heat, carol, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.Recommend(aliceCtx, heat, bob, "really"); err != nil { // resend updates the note
		t.Fatal(err)
	}
	inbox, err := s.Recommendations(bobCtx, 10)
	if err != nil || len(inbox.Items) != 1 || inbox.Items[0].From != "alice" || inbox.Items[0].Note != "really" || inbox.Items[0].Item.ID != heat {
		t.Fatalf("bob inbox = %+v, %v", inbox.Items, err)
	}
	if got, _ := s.Recommendations(aliceCtx, 10); len(got.Items) != 0 {
		t.Errorf("alice sees %d items in an inbox she was never sent", len(got.Items))
	}
	sent, err := s.RecommendTargets(aliceCtx, heat)
	if err != nil || len(sent.Sent) != 2 {
		t.Fatalf("alice sent = %+v, %v", sent.Sent, err)
	}

	// A third user can neither dismiss nor withdraw someone else's row.
	stranger := db.WithScope(ctx, db.Scope{UserID: dave, AllLibraries: true})
	for _, r := range sent.Sent {
		if err := s.Unrecommend(stranger, r.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("stranger ending %s: %v, want ErrNotFound", r.To.Name, err)
		}
	}

	// Hiding the library from bob hides the recommendation, no cleanup needed.
	noLibs := db.WithScope(ctx, db.Scope{UserID: bob})
	if got, _ := s.Recommendations(noLibs, 10); len(got.Items) != 0 {
		t.Errorf("recommendation survived the library being hidden: %d", len(got.Items))
	}

	// Watching it clears it.
	if _, err := s.SetPlayed(bobCtx, heat, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Recommendations(bobCtx, 10); len(got.Items) != 0 {
		t.Errorf("watched title still recommended: %d", len(got.Items))
	}

	// Dismissing sticks: a resend doesn't bring it back.
	cin, _ := s.Recommendations(carolCtx, 10)
	if len(cin.Items) != 1 {
		t.Fatalf("carol inbox = %d, want 1", len(cin.Items))
	}
	if err := s.Unrecommend(carolCtx, cin.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Recommend(aliceCtx, heat, carol, "again"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Recommendations(carolCtx, 10); len(got.Items) != 0 {
		t.Errorf("dismissed recommendation came back: %d", len(got.Items))
	}

	// A sender can withdraw.
	if err := s.Recommend(aliceCtx, adult, bob, ""); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Recommendations(bobCtx, 10)
	if len(got.Items) != 1 {
		t.Fatalf("bob inbox = %d, want 1", len(got.Items))
	}
	if err := s.Unrecommend(aliceCtx, got.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Recommendations(bobCtx, 10); len(got.Items) != 0 {
		t.Errorf("withdrawn recommendation still shown: %d", len(got.Items))
	}

	// The daily cap.
	var capped error
	for i := 0; i < DailyRecommendLimit+2 && capped == nil; i++ {
		capped = s.Recommend(aliceCtx, movie(open, fmt.Sprintf("Filler %d", i)), bob, "")
	}
	if !errors.Is(capped, ErrRateLimited) {
		t.Errorf("sending past the cap: %v, want ErrRateLimited", capped)
	}
}
