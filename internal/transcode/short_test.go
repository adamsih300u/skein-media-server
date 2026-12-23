package transcode

import (
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// shortSession is a session whose first `empty` ffmpeg runs end cleanly with
// nothing made. Later runs make one full segment.
func shortSession(t *testing.T, empty int32) (*Session, *atomic.Int32) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var runs atomic.Int32
	m := NewManager(ctx, t.TempDir(), func(ctx context.Context, args []string) *exec.Cmd {
		if runs.Add(1) <= empty {
			return exec.CommandContext(ctx, "true")
		}
		return exec.CommandContext(ctx, "sh", "-c",
			`cd "${1%/*}" && echo x > p000000.ts && printf '#EXTINF:6.0,\np000000.ts\n' > index.m3u8`, "sh", args[len(args)-1])
	}, time.Hour)
	plan := playback.Plan{Mode: playback.Transcode, Video: playback.Encode, Audio: playback.None, Segments: playback.MPEGTS}
	m.Origin = func(context.Context, string, string, bool) (float64, error) { return clockShift(plan), nil }
	src := Source{Path: "/m/in.avi", DurationMs: 60_000, Streams: media.Streams{{Type: media.Video, Codec: "mpeg4", Height: 480}}}
	id, err := m.Begin(ctx, Owner{}, src, plan, 0)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := m.Get(id)
	return s, &runs
}

func waitFirst(t *testing.T, s *Session) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := s.Wait(ctx, segmentName(0, s.job.Plan))
	return err
}

func TestARunThatEndsShortIsTriedAgain(t *testing.T) {
	s, runs := shortSession(t, 1)
	if err := waitFirst(t, s); err != nil {
		t.Fatalf("the second run made the segment, but Wait said %v", err)
	}
	if n := runs.Load(); n != 2 {
		t.Errorf("ffmpeg ran %d times, want 2", n)
	}
}

func TestASegmentIsRefusedAfterTwoShortRuns(t *testing.T) {
	s, runs := shortSession(t, 1000)
	if err := waitFirst(t, s); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want fs.ErrNotExist", err)
	}
	if n := runs.Load(); n != 2 {
		t.Errorf("ffmpeg ran %d times, want 2", n)
	}
}
