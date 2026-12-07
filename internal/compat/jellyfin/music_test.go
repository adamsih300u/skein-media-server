package jellyfin

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/services"
)

func flacFile() catalog.File {
	return catalog.File{
		Kind: media.Track, Container: "flac",
		Streams: media.Streams{{Index: 0, Type: media.Audio, Codec: "flac", BitRate: 900_000}},
	}
}

func TestTrackRoute(t *testing.T) {
	a := &api{}
	f := flacFile()
	for _, tc := range []struct {
		name      string
		universal bool
		query     string
		mode      playback.Mode
		target    string
	}{
		{"static is the file", false, "Static=true", playback.Direct, ""},
		{"plain stream is the file", false, "", playback.Direct, ""},
		{"stream asking for its own codec", false, "AudioCodec=flac", playback.Direct, ""},
		{"stream asking for aac", false, "AudioCodec=aac", playback.Transcode, playback.TargetAAC},
		{"universal with no list is the file", true, "", playback.Direct, ""},
		{"universal that plays flac", true, "Container=mp3,flac", playback.Direct, ""},
		{"universal that plays only m4a aac", true, "Container=m4a|aac,mp3", playback.Transcode, playback.TargetAAC},
		{"universal over the bitrate limit", true, "Container=flac&MaxStreamingBitrate=320000", playback.Transcode, playback.TargetAAC},
		{"our own transcode url", true, "TranscodingTarget=flac", playback.Transcode, playback.TargetFLAC},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/Audio/x/universal?"+tc.query, nil)
			p := a.trackRoute(tc.universal, readParams(r), f, f.Source(0))
			if p.Mode != tc.mode || p.Target != tc.target {
				t.Errorf("mode %q target %q, want %q %q", p.Mode, p.Target, tc.mode, tc.target)
			}
		})
	}
}

func TestAudioCapsFromProfile(t *testing.T) {
	f := flacFile()
	p := &DeviceProfile{DirectPlayProfiles: []DirectPlayProfile{
		{Type: "Video", Container: "mkv"},
		{Type: "Audio", Container: "mp3,aac", AudioCodec: "mp3,aac"},
	}}
	plan := playback.DecideAudio(playback.Source{Container: f.Container, Streams: f.Streams}, p.audioCaps(f.Streams, f.Container))
	if plan.Mode != playback.Transcode || plan.Target != playback.TargetAAC {
		t.Errorf("flac for a client that plays mp3 and aac: %q %q", plan.Mode, plan.Target)
	}
	var none *DeviceProfile
	if plan := playback.DecideAudio(playback.Source{Container: f.Container, Streams: f.Streams}, none.audioCaps(f.Streams, f.Container)); plan.Mode != playback.Direct {
		t.Errorf("no profile means the file as it is, got %q", plan.Mode)
	}
}

func TestMusicScope(t *testing.T) {
	artist := uuid.New()
	albums := catalog.Query{Kinds: []media.ItemKind{media.Album}}
	musicScope(&albums, readParams(httptest.NewRequest("GET", "/Items?ArtistIds="+formatID(artist), nil)))
	if albums.ParentID == nil || *albums.ParentID != artist {
		t.Errorf("albums of an artist: parent %v", albums.ParentID)
	}
	tracks := catalog.Query{Kinds: []media.ItemKind{media.Track}}
	musicScope(&tracks, readParams(httptest.NewRequest("GET", "/Items?albumartistids="+formatID(artist), nil)))
	if tracks.SeriesID == nil || *tracks.SeriesID != artist {
		t.Errorf("tracks of an artist: series %v", tracks.SeriesID)
	}
}

// TestBlockedTagHidesMusicOnJellyfin checks the adapter end to end: a user
// who blocks a tag the admin put on an artist gets none of that artist's
// albums or tracks, nor the artist.
func TestBlockedTagHidesMusicOnJellyfin(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	lib, ok, hid := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, tags) VALUES
		($1, $3, 'artist', 'a:ok', 'Fine', 'Fine', '{}'), ($2, $3, 'artist', 'a:hid', 'Hidden', 'Hidden', '{explicit}')`, ok, hid, lib)
	for _, a := range []struct{ id, artist uuid.UUID }{{uuid.New(), ok}, {uuid.New(), hid}} {
		tags := "{}"
		if a.artist == hid {
			tags = "{explicit}"
		}
		exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, tags) VALUES ($1, $2, $3, $3, 'album', $5, 'Album', 'Album', $4)`, a.id, lib, a.artist, tags, a.id.String())
		exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, tags) VALUES ($1, $2, $3, $4, 'track', $6, 'Song', 'Song', $5)`, uuid.New(), lib, a.id, a.artist, tags, a.id.String()+"-t")
	}
	user := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: user, Name: "u", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	a := &api{services.Services{Catalog: catalog.NewStore(pool)}}
	count := func(scope db.Scope, query string) int {
		t.Helper()
		scope.UserID, scope.AllLibraries = user, true
		r := httptest.NewRequest("GET", "/Items?Recursive=true&"+query, nil).WithContext(db.WithScope(ctx, scope))
		w := httptest.NewRecorder()
		a.items(w, r, auth.Principal{})
		var res QueryResult[BaseItemDto]
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatalf("%s: %v (%s)", query, err, w.Body)
		}
		return len(res.Items)
	}
	blocker := db.Scope{BlockTags: []string{"explicit"}}
	for _, kind := range []string{"MusicArtist", "MusicAlbum", "Audio"} {
		if got := count(db.Scope{}, "IncludeItemTypes="+kind); got != 2 {
			t.Errorf("%s for an unrestricted user: %d, want 2", kind, got)
		}
		if got := count(blocker, "IncludeItemTypes="+kind); got != 1 {
			t.Errorf("%s for a user who blocks the tag: %d, want 1", kind, got)
		}
	}
	if got := count(blocker, "IncludeItemTypes=Audio&ArtistIds="+formatID(hid)); got != 0 {
		t.Errorf("tracks of the blocked artist: %d, want 0", got)
	}
}
