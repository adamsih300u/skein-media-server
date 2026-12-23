package subtitles

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/matroska"
)

func TestWebVTT(t *testing.T) {
	got := string(webVTT([]matroska.Line{
		{Start: 1, End: 2.5, Text: "<i>Hi</i> <font color=\"red\">A & B</font> {\\an8}<3\r\n\r\nbye"},
		{Start: 3661.042, End: 3662, Text: "  "},
	}))
	want := "WEBVTT\n\n00:00:01.000 --> 00:00:02.500\n<i>Hi</i> A &amp; B &lt;3\nbye\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The index reader must find the same lines as ffmpeg reading the whole file.
// Set SKEIN_TEST_VIDEO and SKEIN_TEST_STREAM to try a real file.
func TestIndexedMatchesFFmpeg(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	if path := os.Getenv("SKEIN_TEST_VIDEO"); path != "" {
		index, err := strconv.Atoi(os.Getenv("SKEIN_TEST_STREAM"))
		if err != nil {
			t.Fatal(err)
		}
		sameAsFFmpeg(t, path, index)
		return
	}
	for _, codec := range []string{"srt", "ass"} {
		t.Run(codec, func(t *testing.T) { sameAsFFmpeg(t, sample(t, codec), 1) })
	}
}

// sample makes a video with one subtitle track in codec, at stream 1.
func sample(t *testing.T, codec string) string {
	t.Helper()
	dir := t.TempDir()
	srt, path := filepath.Join(dir, "a.srt"), filepath.Join(dir, "a.mkv")
	text := "1\n00:00:01,000 --> 00:00:03,000\nHello, <i>there</i>\n\n2\n00:00:20,500 --> 00:00:22,000\nTwo\nlines\n"
	if err := os.WriteFile(srt, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=24:duration=30",
		"-i", srt, "-c:v", "libx264", "-preset", "ultrafast", "-c:s", codec, path).CombinedOutput()
	if err != nil {
		t.Fatalf("sample: %v: %s", err, out)
	}
	return path
}

func sameAsFFmpeg(t *testing.T, path string, index int) {
	t.Helper()
	ours, err := indexed(path, index)
	if err != nil {
		t.Fatalf("indexed: %v", err)
	}
	theirs, err := exec.Command("ffmpeg", "-nostdin", "-loglevel", "error", "-i", path, "-map", "0:"+strconv.Itoa(index), "-f", "webvtt", "pipe:1").Output()
	if err != nil {
		t.Fatal(err)
	}
	if a, b := normal(ours), normal(theirs); a != b {
		t.Errorf("index reader differs from ffmpeg:\n%.600s\n---\n%.600s", a, b)
	} else {
		t.Logf("%d lines agree", strings.Count(a, "-->"))
	}
}

// normal drops tags and writes every timestamp with hours.
func normal(vtt []byte) string {
	s := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(string(vtt), "")
	s = regexp.MustCompile(`(^|\n| )(\d\d:\d\d\.\d{3})`).ReplaceAllString(s, "${1}00:$2")
	return strings.TrimSpace(s)
}
