package podcast

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

const audioBody = "not-really-mp3-bytes"

// feedServer serves a two-episode feed and its audio on a loopback address.
func feedServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var base string
	mux.HandleFunc("/feed.xml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		fmt.Fprintf(w, `<rss xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>Show</title>
			<item><title>New</title><guid>n</guid><pubDate>Tue, 03 Nov 2026 08:00:00 +0000</pubDate><itunes:duration>100</itunes:duration>
			<enclosure url="%[1]s/n.mp3" type="audio/mpeg"/></item>
			<item><title>Old</title><guid>o</guid><pubDate>Mon, 02 Nov 2026 08:00:00 +0000</pubDate>
			<enclosure url="%[1]s/o.mp3" type="audio/mpeg"/></item></channel></rss>`, base)
	})
	mux.HandleFunc("/home", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<html><body>not a feed</body></html>")
	})
	mux.HandleFunc("/n.mp3", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		fmt.Fprint(w, audioBody)
	})
	s := httptest.NewServer(mux)
	base = s.URL
	t.Cleanup(s.Close)
	return s
}

// TestPodcastsPerUser checks the switch that turns podcasts on per user, that
// a feed is visible only to those who follow it, that progress is per user,
// and that audio is fetched, cached and served only to followers.
func TestPodcastsPerUser(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	svc := New(pool, t.TempDir(), func() bool { return true }) // the test server is on loopback
	srv := feedServer(t)

	q := dbq.New(pool)
	mk := func(enabled bool) context.Context {
		id := uuid.New()
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: id, Name: id.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `UPDATE users SET podcasts_enabled = $2 WHERE id = $1`, id, enabled); err != nil {
			t.Fatal(err)
		}
		return db.WithScope(ctx, db.Scope{UserID: id, AllLibraries: true})
	}
	off, alice, bob := mk(false), mk(true), mk(true)

	if _, err := svc.Subscribe(off, srv.URL+"/feed.xml", 0); !errors.Is(err, ErrDisabled) {
		t.Fatalf("a user without podcasts followed a feed: %v", err)
	}
	if _, err := svc.Podcasts(off); !errors.Is(err, ErrDisabled) {
		t.Errorf("a user without podcasts listed feeds: %v", err)
	}
	if _, err := svc.Subscribe(alice, srv.URL+"/home", 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a web page followed as a feed: %v", err)
	}
	var feeds int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM podcast_feeds`).Scan(&feeds)
	if feeds != 0 {
		t.Errorf("a refused feed left %d rows behind", feeds)
	}

	p, err := svc.Subscribe(alice, srv.URL+"/feed.xml", 0)
	if err != nil || p.Title != "Show" || p.KeepLatest != DefaultKeep || p.Unplayed != 2 {
		t.Fatalf("subscribe = %+v, %v", p, err)
	}
	eps, err := svc.Episodes(alice, p.ID, 0, 0)
	if err != nil || len(eps) != 2 || eps[0].Title != "New" || eps[1].Title != "Old" {
		t.Fatalf("episodes = %+v, %v", eps, err)
	}

	if _, err := svc.Podcast(bob, p.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob sees a feed he does not follow: %v", err)
	}
	if _, err := svc.Episodes(bob, p.ID, 0, 0); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob lists episodes of a feed he does not follow: %v", err)
	}
	if err := svc.SetProgress(bob, eps[0].ID, 5000, false); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob saved progress on an episode he can't see: %v", err)
	}
	if err := svc.Serve(bob, httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil), eps[0].ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob was served an episode of a feed he does not follow: %v", err)
	}

	if err := svc.SetProgress(alice, eps[0].ID, 96_000, false); err != nil { // 96 of 100 seconds
		t.Fatal(err)
	}
	if err := svc.SetProgress(alice, eps[1].ID, 7000, false); err != nil {
		t.Fatal(err)
	}
	eps, _ = svc.Episodes(alice, p.ID, 0, 0)
	if !eps[0].Played || eps[1].Played || eps[1].PositionMs != 7000 {
		t.Errorf("progress: %+v", eps)
	}
	if got, _ := svc.Podcast(alice, p.ID); got.Unplayed != 1 {
		t.Errorf("unplayed = %d, want 1", got.Unplayed)
	}

	rec := httptest.NewRecorder()
	if err := svc.Serve(alice, rec, httptest.NewRequest(http.MethodGet, "/", nil), eps[0].ID); err != nil {
		t.Fatal(err)
	}
	if body, _ := io.ReadAll(rec.Body); string(body) != audioBody || rec.Header().Get("Content-Type") != "audio/mpeg" {
		t.Errorf("audio = %q (%s)", body, rec.Header().Get("Content-Type"))
	}
	if eps, _ = svc.Episodes(alice, p.ID, 0, 0); !eps[0].Downloaded {
		t.Error("a served episode is not marked downloaded")
	}

	// Keep-latest is the caller's own setting and stays within bounds.
	if got, err := svc.SetKeep(alice, p.ID, 25); err != nil || got.KeepLatest != 25 {
		t.Errorf("set keep = %+v, %v", got, err)
	}
	if _, err := svc.SetKeep(alice, p.ID, 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("keep 0: %v", err)
	}
	if _, err := svc.SetKeep(bob, p.ID, 5); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob changed a feed he does not follow: %v", err)
	}

	// A second follower shares the feed and its file; unfollowing hides it again.
	if _, err := svc.Subscribe(bob, srv.URL+"/feed.xml", 3); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.Episodes(bob, p.ID, 0, 0); len(got) != 2 || got[0].Played {
		t.Errorf("bob's view: %+v (alice's progress must not show)", got)
	}
	if err := svc.Unsubscribe(bob, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Podcast(bob, p.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unfollowed feed is still visible: %v", err)
	}
	if err := svc.Unsubscribe(bob, p.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("unfollowing twice: %v", err)
	}
}
