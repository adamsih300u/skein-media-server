package transcode

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/playback"
)

func TestSessionPathAllowsOnlyOutputFiles(t *testing.T) {
	s := &Session{Dir: "/s/a"}
	for _, ok := range []string{"index.m3u8", "init.mp4", "seg00012.m4s"} {
		if _, err := s.Path(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"../etc/passwd", "seg1.m4s", "a/index.m3u8", "", "index.m3u8.tmp"} {
		if _, err := s.Path(bad); !errors.Is(err, ErrBadName) {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestDirectPlanStartsNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := NewManager(ctx, t.TempDir(), FFmpeg("false"), time.Second)
	_, err := m.Begin(ctx, Owner{}, Source{}, playback.Plan{Mode: playback.Direct}, 0)
	if !errors.Is(err, ErrDirect) {
		t.Errorf("err = %v, want ErrDirect", err)
	}
}

func TestIdleSessionFreesDiskButCanResume(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := NewManager(ctx, t.TempDir(), FFmpeg("false"), 100*time.Millisecond)
	plan := playback.Plan{Mode: playback.Transcode, Video: playback.Encode, Audio: playback.None}
	id, err := m.Begin(ctx, Owner{User: "u", Item: "i"}, Source{Path: "/m/in.avi", DurationMs: 60_000}, plan, 0)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	s, ok := m.Get(id)
	if !ok {
		t.Fatal("an idle session must stay resumable")
	}
	if _, err := os.Stat(s.Dir + "/" + Playlist); err != nil {
		t.Errorf("playlist: %v", err)
	}
}

func TestParkedSessionIsNotCounted(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := NewManager(ctx, t.TempDir(), FFmpeg("false"), time.Hour)
	plan := playback.Plan{Mode: playback.Transcode, Video: playback.Encode, Audio: playback.None}
	id, err := m.Begin(ctx, Owner{User: "u", Item: "i"}, Source{Path: "/m/in.avi", DurationMs: 60_000}, plan, 0)
	if err != nil {
		t.Fatal(err)
	}
	if n := m.Active(); n != 1 {
		t.Fatalf("new session: Active = %d, want 1", n)
	}
	s, _ := m.Get(id)
	s.Park()
	if n := m.Active(); n != 0 {
		t.Errorf("parked session: Active = %d, want 0", n)
	}
	if _, ok := m.Get(id); !ok || m.Active() != 1 {
		t.Errorf("a request must resume the session and count it again")
	}
}
