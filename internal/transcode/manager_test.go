package transcode

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// fakeFFmpeg stands in for ffmpeg: it creates the playlist (the last
// argument) and then runs until killed.
func fakeFFmpeg(ctx context.Context, args []string) *exec.Cmd {
	return exec.CommandContext(ctx, "sh", "-c", `touch "$0"; sleep 30`, args[len(args)-1])
}

func testJob() Job {
	return Job{
		Input: "/m/in.mkv",
		Plan:  playback.Plan{Mode: playback.Remux, AudioIdx: 1, Video: playback.Copy, Audio: playback.Copy},
		Video: media.Stream{Index: 0, Codec: "h264"},
	}
}

func TestSessionLifecycle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := NewManager(ctx, t.TempDir(), fakeFFmpeg, 200*time.Millisecond)

	s, err := m.Open("a", testJob())
	if err != nil {
		t.Fatal(err)
	}
	rctx, rcancel := context.WithTimeout(ctx, 5*time.Second)
	defer rcancel()
	if err := s.Ready(rctx); err != nil {
		t.Fatalf("ready: %v", err)
	}
	if again, _ := m.Open("a", testJob()); again != s {
		t.Error("same id must reuse the running session")
	}

	// Left alone, the reaper stops ffmpeg and removes the scratch directory.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(s.Dir); os.IsNotExist(err) {
			if _, ok := m.Get("a"); ok {
				t.Error("reaped session still listed")
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("idle session was not cleaned up")
}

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
	m := NewManager(ctx, t.TempDir(), fakeFFmpeg, time.Second)
	j := testJob()
	j.Plan.Mode = playback.Direct
	if _, err := m.Open("d", j); !errors.Is(err, ErrDirect) {
		t.Errorf("err = %v, want ErrDirect", err)
	}
}
