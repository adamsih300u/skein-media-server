package catalog

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func ids(items []Item) []uuid.UUID {
	out := make([]uuid.UUID, len(items))
	for i, it := range items {
		out[i] = it.ID
	}
	return out
}

// TestMixes checks that mixes follow what the caller plays, hold still for the
// day, skip what was just heard, spread across artists, and never reach music
// the caller cannot see.
func TestMixes(t *testing.T) {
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
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}'), ($2, 'Hidden', 'music', '{/h}')`, open, secret)

	artists := map[string]uuid.UUID{"a": uuid.New(), "b": uuid.New(), "h": uuid.New()}
	libOf := map[string]uuid.UUID{"a": open, "b": open, "h": secret}
	var rock, hidden []uuid.UUID
	for name, artist := range artists {
		lib := libOf[name]
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'artist', $3, $3, $3)`, artist, lib, name)
		for i := range 6 {
			id := uuid.New()
			exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, duration_ms)
				VALUES ($1, $2, $3, $3, 'track', $4, $4, $4, 180000)`, id, lib, artist, name+string(rune('0'+i)))
			exec(`INSERT INTO music_info (item_id, library_id, artist, genres) VALUES ($1, $2, $3, '{Rock}')`, id, lib, name)
			if name == "h" {
				hidden = append(hidden, id)
			} else {
				rock = append(rock, id)
			}
		}
	}

	q := dbq.New(pool)
	alice, bob := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{alice, bob} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	aliceCtx := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{open}})
	bobCtx := db.WithScope(ctx, db.Scope{UserID: bob, Libraries: []uuid.UUID{open}})
	seeAll := db.WithScope(ctx, db.Scope{UserID: bob, Libraries: []uuid.UUID{open, secret}})

	// With no history, the library's biggest genre starts the first mix.
	if list, err := s.Mixes(bobCtx); err != nil || len(list) != 3 || list[0].Name != "Daily Mix 1: Rock" || list[1].ID != "rediscover" {
		t.Fatalf("a new listener's mixes = %+v, %v", list, err)
	}

	heard := rock[:2]
	for _, id := range heard {
		if _, err := s.Scrobble(aliceCtx, id); err != nil {
			t.Fatal(err)
		}
	}
	mix, err := s.Mix(aliceCtx, "daily-1")
	if err != nil {
		t.Fatal(err)
	}
	perArtist := map[uuid.UUID]int{}
	for _, it := range mix.Tracks {
		perArtist[*it.SeriesID]++
		for _, id := range append(append([]uuid.UUID{}, heard...), hidden...) {
			if it.ID == id {
				t.Errorf("mix holds a track just heard or hidden: %v", id)
			}
		}
	}
	if len(mix.Tracks) != 6 || perArtist[artists["a"]] != 3 || perArtist[artists["b"]] != 3 {
		t.Errorf("daily mix: %d tracks, per artist %v; want 3 from each of two artists", len(mix.Tracks), perArtist)
	}
	again, _ := s.Mix(aliceCtx, "daily-1")
	if a, b := ids(mix.Tracks), ids(again.Tracks); len(a) != len(b) || (len(a) > 0 && a[0] != b[0]) {
		t.Errorf("a daily mix changed between calls:\n%v\n%v", a, b)
	}
	if _, err := s.Mix(aliceCtx, "daily-9"); err == nil {
		t.Error("an unknown mix was drawn")
	}

	// Radio from a track: not the seed, nothing hidden.
	radio, err := s.Radio(aliceCtx, rock[2])
	if err != nil || len(radio.Tracks) == 0 {
		t.Fatalf("radio = %+v, %v", radio, err)
	}
	for _, it := range radio.Tracks {
		if it.ID == rock[2] || it.LibraryID == secret {
			t.Errorf("radio holds the seed or hidden music: %v", it.ID)
		}
	}
	if _, err := s.Radio(aliceCtx, hidden[0]); err == nil {
		t.Error("radio started from a hidden track")
	}
	if r, err := s.Radio(seeAll, hidden[0]); err != nil || len(r.Tracks) == 0 {
		t.Errorf("a user who may see it gets radio: %+v, %v", r, err)
	}
}
