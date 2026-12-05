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

// musicFixture is one music library with a plain track and an explicit one,
// and three users: an owner, a viewer who blocks "explicit", and a stranger.
type musicFixture struct {
	s                     *Store
	plain, explicit       uuid.UUID
	owner, viewer, other  context.Context
	viewerID, otherID     uuid.UUID
	ownerID               uuid.UUID
}

func newMusicFixture(t *testing.T) musicFixture {
	t.Helper()
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, plain, explicit := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, duration_ms, tags) VALUES
		($1, $3, 'track', '/m/a.flac', 'A', 'A', 1000, '{}'), ($2, $3, 'track', '/m/b.flac', 'B', 'B', 2000, '{explicit}')`, plain, explicit, lib)
	f := musicFixture{s: NewStore(pool), plain: plain, explicit: explicit, ownerID: uuid.New(), viewerID: uuid.New(), otherID: uuid.New()}
	for _, u := range []uuid.UUID{f.ownerID, f.viewerID, f.otherID} {
		if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String()[:8], PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	f.owner = db.WithScope(ctx, db.Scope{UserID: f.ownerID, AllLibraries: true})
	f.viewer = db.WithScope(ctx, db.Scope{UserID: f.viewerID, AllLibraries: true, BlockTags: []string{"explicit"}})
	f.other = db.WithScope(ctx, db.Scope{UserID: f.otherID, AllLibraries: true})
	return f
}

// TestPlaylistVisibility checks the playlist rules: a private list is
// invisible to others, a shared one shows each viewer only the tracks they
// may see (counts included), and only owners and editors may change it.
func TestPlaylistVisibility(t *testing.T) {
	f := newMusicFixture(t)
	p, err := f.s.CreatePlaylist(f.owner, "Mix", "", []uuid.UUID{f.plain, f.explicit})
	if err != nil || p.TrackCount != 2 || p.DurationMs != 3000 {
		t.Fatalf("create = %+v, %v", p, err)
	}
	if _, err := f.s.PlaylistByID(f.viewer, p.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("private playlist seen by another user: %v", err)
	}
	if list, err := f.s.Playlists(f.viewer); err != nil || len(list) != 0 {
		t.Errorf("another user lists %v, %v", list, err)
	}

	share := "all"
	if _, err := f.s.UpdatePlaylist(f.viewer, p.ID, nil, nil, &share); !errors.Is(err, ErrNotFound) {
		t.Errorf("stranger shares someone else's playlist: %v", err)
	}
	if _, err := f.s.UpdatePlaylist(f.owner, p.ID, nil, nil, &share); err != nil {
		t.Fatal(err)
	}
	v, err := f.s.PlaylistByID(f.viewer, p.ID)
	if err != nil || len(v.Tracks) != 1 || v.Tracks[0].Item.ID != f.plain || v.TrackCount != 1 || v.DurationMs != 1000 {
		t.Fatalf("viewer sees %d tracks, count %d, %d ms: %v", len(v.Tracks), v.TrackCount, v.DurationMs, err)
	}
	if v, err := f.s.PlaylistByID(f.owner, p.ID); err != nil || len(v.Tracks) != 2 {
		t.Errorf("owner sees %d tracks: %v", len(v.Tracks), err)
	}
	if _, err := f.s.AddToPlaylist(f.viewer, p.ID, []uuid.UUID{f.plain}); !errors.Is(err, ErrReadOnly) {
		t.Errorf("viewer adds to a shared playlist: %v, want ErrReadOnly", err)
	}
	if err := f.s.DeletePlaylist(f.viewer, p.ID); !errors.Is(err, ErrReadOnly) {
		t.Errorf("viewer deletes a shared playlist: %v, want ErrReadOnly", err)
	}
	if _, err := f.s.PlaylistShares(f.viewer, p.ID); !errors.Is(err, ErrReadOnly) {
		t.Errorf("viewer reads the share list: %v, want ErrReadOnly", err)
	}
}

// TestPlaylistEditorShare checks that sharing with a user as editor lets
// them add and remove, that they can't see tracks hidden from them, and that
// unsharing takes the playlist away again.
func TestPlaylistEditorShare(t *testing.T) {
	f := newMusicFixture(t)
	p, err := f.s.CreatePlaylist(f.owner, "Shared", "", []uuid.UUID{f.plain})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.s.SetPlaylistShares(f.owner, p.ID, []Share{{UserID: f.viewerID, CanEdit: true}, {UserID: uuid.New()}}); err != nil {
		t.Fatal(err)
	}
	if shares, err := f.s.PlaylistShares(f.owner, p.ID); err != nil || len(shares) != 1 || !shares[0].CanEdit {
		t.Fatalf("shares = %v, %v (an unknown user must be ignored)", shares, err)
	}
	n, err := f.s.AddToPlaylist(f.viewer, p.ID, []uuid.UUID{f.plain, f.explicit})
	if err != nil || n != 1 {
		t.Errorf("editor added %d tracks, %v; the hidden track must not be added", n, err)
	}
	if _, err := f.s.PlaylistByID(f.other, p.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("unshared user sees the playlist: %v", err)
	}
	v, _ := f.s.PlaylistByID(f.viewer, p.ID)
	if len(v.Tracks) != 2 {
		t.Fatalf("editor sees %d tracks, want 2", len(v.Tracks))
	}
	if err := f.s.RemoveFromPlaylist(f.viewer, p.ID, v.Tracks[1].EntryID); err != nil {
		t.Errorf("editor removes an entry: %v", err)
	}
	if err := f.s.SetPlaylistShares(f.owner, p.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.PlaylistByID(f.viewer, p.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("after unsharing: %v, want ErrNotFound", err)
	}
}

// TestRadioVisibility checks that a personal station is private to its
// owner, and that a shared station follows the tag rules.
func TestRadioVisibility(t *testing.T) {
	f := newMusicFixture(t)
	mine, err := f.s.CreateStation(f.owner, StationInput{Name: "Mine", StreamURL: "http://radio.example.com/a"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CreateStation(f.owner, StationInput{Name: "Bad", StreamURL: "file:///etc/passwd"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("a file URL: %v, want ErrInvalid", err)
	}
	if _, err := f.s.Station(f.other, mine.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("another user's station: %v, want ErrNotFound", err)
	}
	if err := f.s.DeleteStation(f.other, mine.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting another user's station: %v, want ErrNotFound", err)
	}
	open, err := f.s.CreateSharedStation(f.owner, StationInput{Name: "Open", StreamURL: "https://radio.example.com/open"})
	if err != nil {
		t.Fatal(err)
	}
	adult, err := f.s.CreateSharedStation(f.owner, StationInput{Name: "Adult", StreamURL: "https://radio.example.com/x", Tags: []string{"Explicit"}})
	if err != nil {
		t.Fatal(err)
	}
	seen := func(ctx context.Context) map[uuid.UUID]bool {
		list, err := f.s.Stations(ctx)
		if err != nil {
			t.Fatal(err)
		}
		m := map[uuid.UUID]bool{}
		for _, st := range list {
			m[st.ID] = true
		}
		return m
	}
	if m := seen(f.viewer); !m[open] || m[adult] || m[mine.ID] {
		t.Errorf("viewer who blocks explicit sees %v", m)
	}
	if m := seen(f.owner); !m[open] || !m[adult] || !m[mine.ID] {
		t.Errorf("owner sees %v", m)
	}
}
