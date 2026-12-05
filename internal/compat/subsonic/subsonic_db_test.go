package subsonic

import (
	"context"
	"crypto/md5" //nolint:gosec // Subsonic's token scheme
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/services"
)

// envelope is the part of a JSON answer these tests read.
type answer struct {
	Status string `json:"status"`
	Error  *struct {
		Code int `json:"code"`
	} `json:"error"`
	Artists *struct {
		Index []struct {
			Artist []struct {
				Name string `json:"name"`
			} `json:"artist"`
		} `json:"index"`
	} `json:"artists"`
	AlbumList2 *struct {
		Album []struct {
			Name string `json:"name"`
		} `json:"album"`
	} `json:"albumList2"`
	SearchResult3 *struct {
		Song []struct {
			Title string `json:"title"`
		} `json:"song"`
	} `json:"searchResult3"`
}

type rig struct {
	h                  http.Handler
	kid, adult         string // app passwords
	shown, hidden      uuid.UUID
	hiddenSong, public uuid.UUID
}

func newRig(t *testing.T) rig {
	t.Helper()
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	r := rig{shown: uuid.New(), hidden: uuid.New(), hiddenSong: uuid.New(), public: uuid.New()}
	lib, shownAlbum, hiddenAlbum := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Music', 'music', '{/m}')`, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, tags) VALUES
		($1, $3, 'artist', 'artist:shown', 'Shown Band', 'Shown Band', '{}'),
		($2, $3, 'artist', 'artist:hidden', 'Hidden Band', 'Hidden Band', '{explicit}')`, r.shown, r.hidden, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, series_id, parent_id, tags) VALUES
		($1, $5, 'album', 'album:shown', 'Shown LP', 'Shown LP', $3, $3, '{}'),
		($2, $5, 'album', 'album:hidden', 'Hidden LP', 'Hidden LP', $4, $4, '{explicit}')`, shownAlbum, hiddenAlbum, r.shown, r.hidden, lib)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, series_id, parent_id, path, tags) VALUES
		($1, $5, 'track', '/m/a.flac', 'Public Song', 'Public Song', $3, $6, '/m/a.flac', '{}'),
		($2, $5, 'track', '/m/b.flac', 'Hidden Song', 'Hidden Song', $4, $7, '/m/b.flac', '{explicit}')`,
		r.public, r.hiddenSong, r.shown, r.hidden, lib, shownAlbum, hiddenAlbum)

	svc := auth.NewService(pool, t.TempDir())
	if _, err := svc.CreateUser(ctx, auth.NewUser{Name: "root", Password: "password-root", IsAdmin: true, AllLibraries: true}); err != nil {
		t.Fatal(err)
	}
	block := []string{"explicit"}
	mk := func(name string, blocked bool) string {
		u, err := svc.CreateUser(ctx, auth.NewUser{Name: name, Password: "password-" + name, AllLibraries: true})
		if err != nil {
			t.Fatal(err)
		}
		if blocked {
			if _, err := svc.UpdateUser(ctx, u.ID, auth.UserPatch{BlockTags: &block}); err != nil {
				t.Fatal(err)
			}
		}
		secret, err := svc.SubsonicSecret(ctx, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return secret
	}
	r.kid, r.adult = mk("kid", true), mk("adult", false)
	mux := http.NewServeMux()
	Register(mux, services.Services{Auth: svc, Catalog: catalog.NewStore(pool)})
	r.h = mux
	return r
}

// get calls a method as user with the app password secret, by token.
func (r rig) get(t *testing.T, method, user, secret string, extra url.Values) answer {
	t.Helper()
	sum := md5.Sum([]byte(secret + "salt1")) //nolint:gosec // see import
	q := url.Values{"u": {user}, "t": {hex.EncodeToString(sum[:])}, "s": {"salt1"}, "f": {"json"}, "c": {"test"}, "v": {"1.16.1"}}
	for k, v := range extra {
		q[k] = v
	}
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rest/"+strings.ToLower(method)+"?"+q.Encode(), nil))
	var out struct {
		R answer `json:"subsonic-response"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s: %v\n%s", method, err, w.Body.String())
	}
	return out.R
}

func artistNames(a answer) []string {
	var names []string
	if a.Artists != nil {
		for _, ix := range a.Artists.Index {
			for _, ar := range ix.Artist {
				names = append(names, ar.Name)
			}
		}
	}
	return names
}

// TestSubsonicSeesOnlyEntitledMusic is the core promise: a user whose limits
// block a tag sees none of that artist's albums or tracks through Subsonic.
func TestSubsonicSeesOnlyEntitledMusic(t *testing.T) {
	r := newRig(t)

	if got := artistNames(r.get(t, "getArtists", "adult", r.adult, nil)); len(got) != 2 {
		t.Errorf("adult artists = %v, want both", got)
	}
	if got := artistNames(r.get(t, "getArtists", "kid", r.kid, nil)); len(got) != 1 || got[0] != "Shown Band" {
		t.Errorf("kid artists = %v, want only Shown Band", got)
	}

	list := r.get(t, "getAlbumList2", "kid", r.kid, url.Values{"type": {"newest"}, "size": {"50"}})
	if list.AlbumList2 == nil || len(list.AlbumList2.Album) != 1 || list.AlbumList2.Album[0].Name != "Shown LP" {
		t.Errorf("kid albums = %+v", list.AlbumList2)
	}
	found := r.get(t, "search3", "kid", r.kid, url.Values{"query": {""}})
	if found.SearchResult3 == nil || len(found.SearchResult3.Song) != 1 || found.SearchResult3.Song[0].Title != "Public Song" {
		t.Errorf("kid songs = %+v", found.SearchResult3)
	}

	// A hidden item answers exactly like a missing one.
	for _, m := range []string{"getArtist", "getAlbum", "getSong", "stream", "getCoverArt"} {
		for _, id := range []uuid.UUID{r.hidden, r.hiddenSong} {
			a := r.get(t, m, "kid", r.kid, url.Values{"id": {id.String()}})
			if a.Status != "failed" || a.Error == nil || a.Error.Code != codeNotFound {
				t.Errorf("kid %s on a hidden id = %+v", m, a)
			}
		}
	}
}

func TestSubsonicRejectsBadLogins(t *testing.T) {
	r := newRig(t)
	if a := r.get(t, "ping", "adult", r.adult, nil); a.Status != "ok" {
		t.Errorf("ping = %+v", a)
	}
	for name, secret := range map[string]string{"wrong secret": "nope", "another user's secret": r.kid} {
		if a := r.get(t, "ping", "adult", secret, nil); a.Status != "failed" || a.Error == nil || a.Error.Code != codeBadAuth {
			t.Errorf("%s: %+v", name, a)
		}
	}
	if a := r.get(t, "ping", "ghost", r.adult, nil); a.Error == nil || a.Error.Code != codeBadAuth {
		t.Errorf("unknown user: %+v", a)
	}
}
