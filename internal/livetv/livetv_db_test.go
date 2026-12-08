package livetv

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestFeedsAndGuide reads a playlist and a guide from files and checks the
// match, the admin's overrides surviving a refresh, and who may watch.
func TestFeedsAndGuide(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := New(pool)
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	list := write("a.m3u", "#EXTM3U\n#EXTINF:-1 tvg-id=\"one\",One\nhttp://10.0.0.5/1\n#EXTINF:-1,Two\nhttp://10.0.0.5/2\n")
	now := time.Now().UTC()
	stamp := func(d time.Duration) string { return now.Add(d).Format("20060102150405") + " +0000" }
	guide := write("g.xml", fmt.Sprintf(`<tv><channel id="one"><display-name>Uno</display-name><icon src="http://10.0.0.5/i.png"/></channel>
		<programme start="%s" stop="%s" channel="one"><title>On Now</title></programme></tv>`, stamp(-time.Hour), stamp(time.Hour)))

	for _, in := range []FeedInput{{Kind: M3U, Name: "list", URL: list, Tuners: 1}, {Kind: XMLTV, Name: "guide", URL: guide}} {
		if _, err := s.CreateFeed(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.CreateFeed(ctx, FeedInput{Kind: M3U, Name: "bad", URL: "file:///etc/passwd"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("file URL: %v", err)
	}
	refresh := func() {
		t.Helper()
		if err := s.RefreshAll(ctx); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			f, err := s.q.ClaimLiveFeed(ctx)
			if err != nil {
				t.Fatal(err)
			}
			s.Refresh(ctx, f)
		}
	}
	refresh()
	channels, on, err := s.Guide(ctx, now, now.Add(time.Hour))
	if err != nil || len(channels) != 2 {
		t.Fatalf("channels: %v %v", channels, err)
	}
	one, two := channels[0], channels[1]
	if len(on[one.ID]) != 1 || on[one.ID][0].Title != "On Now" || one.Logo == "" || len(on[two.ID]) != 0 {
		t.Fatalf("guide match: %+v %+v", one, on)
	}
	if end := s.ProgramEnd(ctx, one.ID); end.Sub(now) < 59*time.Minute || end.Sub(now) > 61*time.Minute {
		t.Fatalf("programme end %v", end)
	}

	hidden, none := true, ""
	if err := s.UpdateChannel(ctx, one.ID, ChannelPatch{Guide: &none}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateChannel(ctx, two.ID, ChannelPatch{Hidden: &hidden}); err != nil {
		t.Fatal(err)
	}
	refresh()
	channels, on, err = s.Guide(ctx, now, now.Add(time.Hour))
	if err != nil || len(channels) != 1 || channels[0].ID != one.ID || len(on[one.ID]) != 0 {
		t.Fatalf("choices must survive a refresh: %v %v %v", channels, on, err)
	}

	q := dbq.New(pool)
	kid, admin := uuid.New(), uuid.New()
	for id, isAdmin := range map[uuid.UUID]bool{kid: false, admin: true} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: id, Name: id.String(), PasswordHash: "x", IsAdmin: isAdmin}); err != nil {
			t.Fatal(err)
		}
	}
	if ok, err := s.Allowed(ctx, kid); !ok || err != nil {
		t.Fatalf("all libraries includes Live TV: %v %v", ok, err)
	}
	narrow := func(granted bool) {
		if _, err := pool.Exec(ctx, "UPDATE users SET all_libraries = false, live_tv_enabled = $2 WHERE id = $1", kid, granted); err != nil {
			t.Fatal(err)
		}
		if ok, err := s.Allowed(ctx, kid); ok != granted || err != nil {
			t.Fatalf("picked libraries, Live TV %v: %v %v", granted, ok, err)
		}
	}
	narrow(false)
	narrow(true)
	if ok, err := s.Allowed(ctx, admin); !ok || err != nil {
		t.Fatalf("admins may: %v %v", ok, err)
	}
}

// fakeFFmpeg writes a playlist with two segments and then waits.
func fakeFFmpeg(ctx context.Context, args []string) *exec.Cmd {
	list := args[len(args)-1]
	return exec.CommandContext(ctx, "sh", "-c",
		`printf '#EXTM3U\n#EXTINF:4,\nseg0.ts\n#EXTINF:4,\nseg1.ts\n' > "$0"; exec sleep 60`, list)
}

func TestTunersAndSharing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := NewStreams(ctx, filepath.Join(t.TempDir(), "live"), fakeFFmpeg, func() string { return "" })
	feed, chanA, chanB := uuid.New(), uuid.New(), uuid.New()
	alice, bob := uuid.New(), uuid.New()
	tune := func(user, channel uuid.UUID) (string, error) {
		return s.Watch(ctx, Tune{Channel: channel, Feed: feed, User: user, URL: "http://10.0.0.5/x", Tuners: 1})
	}
	a, err := tune(alice, chanA)
	if err != nil {
		t.Fatal(err)
	}
	b, err := tune(bob, chanA)
	if err != nil || len(s.running) != 1 {
		t.Fatalf("one channel, one stream: %v %d", err, len(s.running))
	}
	if _, err := tune(bob, chanB); !errors.Is(err, ErrBusy) {
		t.Fatalf("one tuner: %v", err)
	}
	if _, _, _, ok := s.File(a, bob, "index.m3u8"); ok {
		t.Fatal("another user's session")
	}
	if _, _, _, ok := s.File(a, alice, "../x"); ok {
		t.Fatal("path escape")
	}
	if _, _, count, ok := s.File(a, alice, "seg0.ts"); !ok || !count {
		t.Fatal("first segment counts")
	}
	if _, _, count, _ := s.File(a, alice, "seg1.ts"); count {
		t.Fatal("counted again too soon")
	}
	s.Stop(a, alice)
	if len(s.running) != 1 {
		t.Fatal("bob is still watching")
	}
	s.Stop(b, bob)
	if len(s.running) != 0 {
		t.Fatal("nobody left: the tuner must be free")
	}
	if _, err := tune(bob, chanB); err != nil {
		t.Fatal(err)
	}
}
