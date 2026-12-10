package nowplaying

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/playback"
)

// TestNowPlaying checks the rules of ADR 0014: one entry per device, joined
// to how the file is delivered, and a guess never replaces the player's word.
func TestNowPlaying(t *testing.T) {
	pool := dbtest.Fresh(t, 3)
	ctx := context.Background()
	s := New(pool, nil)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, artist, album, one, two := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'artist', 'a', 'Abba', 'abba')`, artist, lib)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name) VALUES ($1, $2, $3, $3, 'album', 'b', 'Arrival', 'arrival')`, album, lib, artist)
	for id, name := range map[uuid.UUID]string{one: "Tiger", two: "Money"} {
		exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, path, name, sort_name, duration_ms) VALUES ($1, $2, $3, $4, 'track', $5, $5, $5, $5, 200000)`,
			id, lib, album, artist, name)
	}
	user := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: user, Name: "kim", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	p := auth.Principal{UserID: user, Device: auth.Device{ID: "d1", Name: "Kitchen", Client: "Subsonic"}}
	only := func() Active {
		t.Helper()
		list, err := s.List(ctx)
		if err != nil || len(list) != 1 {
			t.Fatalf("List = %+v, %v; want one entry", list, err)
		}
		return list[0]
	}

	s.Delivering(ctx, p, one, playback.Plan{Mode: playback.Transcode, Video: playback.None, Audio: playback.Encode}, playback.Placement{Node: "gar-01", Encoder: "h264_vaapi"})
	s.Playing(ctx, p, nil, State{Media: one, Kind: Item, PositionMs: 5000})
	got := only()
	if got.User != "kim" || got.Title != "Tiger" || got.Subtitle != "Abba · Arrival" || got.DurationMs != 200000 || *got.Art != album {
		t.Errorf("entry = %+v", got)
	}
	if d := got.Delivery; d == nil || d.Label != "Converting audio" || d.Encoder != "" || d.Where() != "gar-01" {
		t.Errorf("delivery = %+v", d)
	}

	// The next song fetched early is only a guess, so the player's word stands.
	s.Playing(ctx, p, nil, State{Media: two, Kind: Item, DurationMs: 200000, Inferred: true})
	if got := only(); got.Title != "Tiger" {
		t.Errorf("a guess replaced the report: %s", got.Title)
	}
	// Audio-only planners leave actions unsaid; clients must get real values.
	s.Delivering(ctx, p, one, playback.Plan{Mode: playback.Direct}, playback.Placement{})
	if d := only().Delivery; d.Video != playback.None || d.Audio != playback.Copy {
		t.Errorf("unsaid actions = %+v", d)
	}
	// A late stop for something else clears nothing.
	s.Stopped(ctx, p, two)
	only()
	s.Stopped(ctx, p, one)
	s.Playing(ctx, p, nil, State{Media: two, Kind: Item, DurationMs: 200000, Inferred: true})
	if got := only(); got.Title != "Money" || got.Delivery != nil {
		t.Errorf("after stop = %+v", got)
	}
	exec(`UPDATE now_playing SET expires_at = clock_timestamp()`)
	if list, err := s.List(ctx); err != nil || len(list) != 0 {
		t.Errorf("lapsed entries still listed: %+v, %v", list, err)
	}
}
