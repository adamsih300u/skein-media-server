package transcode

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/readahead"
)

// sample writes a short file with uneven keyframes in the named container,
// or returns SKEIN_SAMPLE, a real file to check against.
func sample(t *testing.T, name string) string {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	if real := os.Getenv("SKEIN_SAMPLE"); real != "" {
		return real
	}
	path := filepath.Join(t.TempDir(), name)
	out, err := exec.Command("ffmpeg", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=12:duration=240",
		"-f", "lavfi", "-i", "sine=duration=240",
		"-c:v", "libx264", "-preset", "ultrafast", "-bf", "3", "-g", "50", "-c:a", "ac3", path).CombinedOutput()
	if err != nil {
		t.Fatalf("sample: %v: %s", err, out)
	}
	return path
}

func lengthOf(t *testing.T, path string) int64 {
	t.Helper()
	out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", path).Output()
	if err != nil {
		t.Fatal(err)
	}
	seconds, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		t.Fatal(err)
	}
	return int64(seconds * 1000)
}

// order is the segments to ask for: SKEIN_SEGMENTS (comma separated), to
// replay a real player's jumps, or a start, jumps both ways and the end.
func order(count int) []int {
	var asked []int
	for _, v := range strings.Split(os.Getenv("SKEIN_SEGMENTS"), ",") {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < count {
			asked = append(asked, n)
		}
	}
	if len(asked) > 0 {
		return asked
	}
	return []int{0, 1, 25, 26, 3, count / 2, count - 1}
}

// startOf is the video time at which a served segment begins.
func startOf(t *testing.T, s *Session, name string) float64 {
	t.Helper()
	plan := s.job.Plan
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	seg, err := s.Wait(ctx, name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	init := ""
	if !isTS(plan) {
		if init, err = s.Wait(ctx, InitFile); err != nil {
			t.Fatalf("init: %v", err)
		}
	}
	at, err := FFprobe("ffprobe")(ctx, init, seg, true)
	if err != nil {
		t.Fatal(err)
	}
	return at - clockShift(plan)
}

func TestSeekingStaysOnThePlannedTimeline(t *testing.T) {
	for _, c := range []struct {
		file string
		v    playback.Action
		seg  playback.Segments
	}{
		{"a.mkv", playback.Copy, playback.FMP4}, {"a.mp4", playback.Copy, playback.FMP4}, {"a.mkv", playback.Encode, playback.FMP4},
		{"a.mkv", playback.Copy, playback.MPEGTS}, {"a.mkv", playback.Encode, playback.MPEGTS},
	} {
		t.Run(c.file+" "+string(c.v)+" "+string(c.seg), func(t *testing.T) {
			path := sample(t, c.file)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			m := NewManager(ctx, t.TempDir(), FFmpeg("ffmpeg"), time.Minute)
			if os.Getenv("SKEIN_NO_READAHEAD") != "" { // to compare timings
				m.ReadAhead = readahead.Options{}
			}
			l := m.Limits()
			l.Ahead = 30 * time.Second
			m.SetLimits(l)
			src := Source{Path: path, DurationMs: lengthOf(t, path), Streams: media.Streams{
				{Index: 0, Type: media.Video, Codec: "h264", Height: 120},
				{Index: 1, Type: media.Audio, Codec: "ac3", Channels: 1},
			}}
			mode := playback.Remux
			if c.v == playback.Encode {
				mode = playback.Transcode
			}
			id, err := m.Begin(ctx, Owner{}, src, playback.Plan{Mode: mode, AudioIdx: 1, Video: c.v, Audio: playback.Encode, Segments: c.seg}, 0)
			if err != nil {
				t.Fatal(err)
			}
			s, _ := m.Get(id)
			for _, n := range order(s.plan.count()) {
				asked := time.Now()
				got, want := startOf(t, s, segmentName(n, s.job.Plan)), s.plan.start(n)
				t.Logf("segment %d ready in %v", n, time.Since(asked).Round(time.Millisecond))
				if got < want-slack || got > want+slack {
					t.Errorf("segment %d starts at %v, playlist says %v", n, got, want)
				}
			}
			list, _ := os.ReadFile(filepath.Join(s.Dir, Playlist))
			if !strings.Contains(string(list), "#EXT-X-ENDLIST") {
				t.Error("playlist must be complete")
			}
			// Left alone, ffmpeg stops a little past the player.
			startOf(t, s, segmentName(0, s.job.Plan))
			time.Sleep(2 * time.Second)
			s.mu.Lock()
			defer s.mu.Unlock()
			t.Logf("%d segments on disk, %d MB", len(s.have), s.total()>>20)
			if s.run != nil && s.plan.start(min(s.run.next, s.plan.count())) > 60 {
				t.Errorf("ran to segment %d with the player at 0", s.run.next)
			}
		})
	}
}
