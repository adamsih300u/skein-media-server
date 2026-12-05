package catalog

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestAdminTagsHideMusic checks the tag editor end to end: a tag set on an
// artist hides its albums and tracks from a user who blocks it, and their
// tag info with them, and removing the tag brings them back.
func TestAdminTagsHideMusic(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, artist, album, track, movie := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'artist', 'artist:x', 'X', 'X')`, artist, lib)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name) VALUES ($1, $2, $3, $3, 'album', 'album:x', 'XA', 'XA')`, album, lib, artist)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name) VALUES ($1, $2, $3, $4, 'track', '/m/x.flac', 'T', 'T')`, track, lib, album, artist)
	exec(`INSERT INTO music_info (item_id, library_id, artist, rg_track_gain) VALUES ($1, $2, 'X', -6.5)`, track, lib)
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Films', 'movies', '{/f}')`, uuid.New())
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) SELECT $1, id, 'movie', 'm', 'M', 'M' FROM libraries WHERE kind = 'movies'`, movie)

	user := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: user, Name: "u", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	blocked := db.WithScope(ctx, db.Scope{UserID: user, AllLibraries: true, BlockTags: []string{"explicit"}})

	if _, err := s.SetAdminTags(ctx, movie, []string{"x"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("tags on a movie: %v, want ErrInvalid", err)
	}
	got, err := s.SetAdminTags(ctx, artist, []string{" Explicit ", "explicit", "Rock"})
	if err != nil || !slices.Equal(got, []string{"explicit", "rock"}) {
		t.Fatalf("SetAdminTags = %v, %v", got, err)
	}
	if _, err := s.Item(blocked, track); !errors.Is(err, ErrNotFound) {
		t.Errorf("blocked user sees the track: %v", err)
	}
	if info, err := s.MusicInfo(blocked, []Item{{ID: track, Kind: "track"}}); err != nil || len(info) != 0 {
		t.Errorf("blocked user music info = %v, %v", info, err)
	}
	if _, err := s.Scrobble(blocked, track); !errors.Is(err, ErrNotFound) {
		t.Errorf("scrobble of a hidden track: %v, want ErrNotFound", err)
	}
	if _, err := s.File(blocked, track); !errors.Is(err, ErrNotFound) {
		t.Errorf("file of a hidden track: %v, want ErrNotFound", err)
	}
	if _, err := s.SetAdminTags(ctx, artist, nil); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := s.Scrobble(blocked, track); err != nil {
			t.Fatalf("scrobble: %v", err)
		}
	}
	if ud, err := s.Scrobble(blocked, movie); !errors.Is(err, ErrNotFound) {
		t.Errorf("scrobble of a movie: %v %v, want ErrNotFound", ud, err)
	}
	it, err := s.Item(blocked, track)
	if err != nil {
		t.Fatalf("after clearing: %v", err)
	}
	info, err := s.MusicInfo(blocked, []Item{it})
	if err != nil || info[track].RgTrackGain == nil || *info[track].RgTrackGain != -6.5 {
		t.Errorf("music info after clearing = %v, %v", info[track], err)
	}
}
