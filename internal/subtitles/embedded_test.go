package subtitles

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/transcode"
)

// One pass over a real file must give each track what ffmpeg gives for it alone.
func TestOnePassMatchesFFmpegTrackByTrack(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.mkv")
	args := []string{"-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=24:duration=5"}
	for name, text := range map[string]string{"a.srt": "Hello <i>there</i>", "b.srt": "Bonjour"} {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte("1\n00:00:01,000 --> 00:00:03,000\n"+text+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		args = append(args, "-i", file)
	}
	args = append(args, "-map", "0:v", "-map", "1:s", "-map", "2:s", "-c:v", "libx264", "-preset", "ultrafast", "-c:s", "srt", path)
	if out, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
		t.Fatalf("sample: %v: %s", err, out)
	}
	tm := transcode.NewManager(t.Context(), dir, transcode.FFmpeg("ffmpeg"), time.Minute)
	s := New(tm, t.TempDir())
	v, err := versionOf(path)
	if err != nil {
		t.Fatal(err)
	}
	text := media.Streams{{Index: 1, Type: media.Subtitle, Codec: "subrip"}, {Index: 2, Type: media.Subtitle, Codec: "subrip"}}
	if err := s.readAll(v, text, path, 1); err != nil {
		t.Fatal(err)
	}
	for _, stream := range []string{"1", "2"} {
		want, err := exec.CommandContext(context.Background(), "ffmpeg", "-loglevel", "error", "-i", path, "-map", "0:"+stream, "-f", "webvtt", "pipe:1").Output()
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.store.load(v, int(stream[0]-'0'))
		if err != nil || string(got) != string(want) {
			t.Errorf("track %s: got %q, %v; want %q", stream, got, err, want)
		}
	}
}
