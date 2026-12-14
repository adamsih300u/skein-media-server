package convert

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/probe"
)

// stubProbe answers by file: the source has two audio languages, the result
// is whatever want says.
type stubProbe struct{ src, out probe.Result }

func (s stubProbe) Probe(_ context.Context, path string) (probe.Result, error) {
	if strings.Contains(path, ".part.") {
		return s.out, nil
	}
	return s.src, nil
}

// fakeFFmpeg copies its input to its output, like a perfect encode.
func fakeFFmpeg(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ffmpeg")
	script := "#!/bin/sh\nprev=; for a; do if [ \"$prev\" = -i ]; then in=$a; fi; prev=$a; out=$a; done\ncp \"$in\" \"$out\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func ms(n int64) *int64 { return &n }

var srcStreams = media.Streams{
	{Index: 0, Type: media.Video, Codec: "h264"},
	{Index: 1, Type: media.Audio, Codec: "aac", Language: "eng"},
	{Index: 2, Type: media.Audio, Codec: "aac", Language: "fra"},
}

func setup(t *testing.T, name string) (dir, path string) {
	t.Helper()
	dir = t.TempDir()
	path = filepath.Join(dir, name)
	for _, n := range []string{name, "Title.2020.x264-GRP.en.srt", "Title.2020.x264-GRP.nfo"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("data "+n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, path
}

func engine(t *testing.T, outStreams media.Streams, outMs int64) Local {
	return Local{
		FFmpeg: fakeFFmpeg(t), Node: "w1",
		Probe: stubProbe{
			src: probe.Result{DurationMs: ms(60_000), Streams: srcStreams},
			out: probe.Result{DurationMs: ms(outMs), Streams: outStreams},
		},
	}
}

var enc = Profile{Name: "x265", Mode: CRF, Codec: H265, CRF: 22, Output: Replace}

func TestReplaceSwapsFileAndSidecars(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mp4")
	rep, err := engine(t, srcStreams, 60_300).Convert(context.Background(), Request{Path: path, Profile: enc})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "Title.2020.x265-GRP.mkv")
	if rep.Path != want {
		t.Fatalf("path = %s, want %s", rep.Path, want)
	}
	for _, gone := range []string{"Title.2020.x264-GRP.mp4", "Title.2020.x264-GRP.nfo"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); err == nil {
			t.Errorf("%s should be gone", gone)
		}
	}
	for _, kept := range []string{"Title.2020.x265-GRP.mkv", "Title.2020.x265-GRP.en.srt", "Title.2020.x265-GRP.nfo"} {
		if _, err := os.Stat(filepath.Join(dir, kept)); err != nil {
			t.Errorf("%s missing: %v", kept, err)
		}
	}
}

func TestKeepBothLeavesOriginal(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mkv")
	p := enc
	p.Output = KeepBoth
	rep, err := engine(t, srcStreams, 60_000).Convert(context.Background(), Request{Path: path, Profile: p})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Path == path {
		t.Fatal("result must be a new file")
	}
	for _, n := range []string{"Title.2020.x264-GRP.mkv", "Title.2020.x264-GRP.en.srt", "Title.2020.x265-GRP.mkv", "Title.2020.x265-GRP.en.srt"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Errorf("%s missing: %v", n, err)
		}
	}
}

func TestBadResultLeavesOriginal(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mp4")
	_, err := engine(t, srcStreams, 90_000).Convert(context.Background(), Request{Path: path, Profile: enc})
	if err == nil || !strings.Contains(err.Error(), "original is unchanged") {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("original must stay")
	}
	left, _ := filepath.Glob(filepath.Join(dir, ".skein-convert-*"))
	if len(left) > 0 {
		t.Fatalf("temp file left: %v", left)
	}
}

func TestNameClashFails(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mp4")
	other := filepath.Join(dir, "Title.2020.x265-GRP.mkv")
	if err := os.WriteFile(other, []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := engine(t, srcStreams, 60_000).Convert(context.Background(), Request{Path: path, Profile: enc})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("err = %v", err)
	}
	if b, _ := os.ReadFile(other); string(b) != "other" {
		t.Fatal("the other file was overwritten")
	}
}

func TestMatchedWritesNothing(t *testing.T) {
	_, path := setup(t, "Title.2020.x265-GRP.mkv")
	e := engine(t, srcStreams, 60_000)
	e.Probe = stubProbe{src: probe.Result{DurationMs: ms(60_000), Streams: media.Streams{{Type: media.Video, Codec: "hevc"}}}}
	rep, err := e.Convert(context.Background(), Request{Path: path, Profile: enc})
	if err != nil || !rep.Matched {
		t.Fatalf("rep = %+v err = %v", rep, err)
	}
}

func TestVerifyCountsStreams(t *testing.T) {
	p := Profile{Name: "n", Mode: Copy, Output: Replace, Languages: []string{"eng"}}
	if err := Verify(p, srcStreams, 60_000, srcStreams[:2], 60_000); err != nil {
		t.Fatalf("dropping fra is fine: %v", err)
	}
	if err := Verify(p, srcStreams, 60_000, srcStreams[:1], 60_000); err == nil {
		t.Fatal("a missing audio stream must fail")
	}
}

// scoringFFmpeg stands in for an encoder and for libvmaf. An encode writes its
// quality number into the output; a score reads it back as 112 minus that
// number; anything else is a copy.
func scoringFFmpeg(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ffmpeg")
	script := `#!/bin/sh
for a; do case "$a" in *libvmaf*) isscore=1;; esac; done
prev=; q=; in=; first=
for a; do
  if [ "$prev" = -crf ] || [ "$prev" = -qp ]; then q=$a; fi
  if [ "$prev" = -i ]; then in=$a; if [ -z "$first" ]; then first=$a; fi; fi
  prev=$a; out=$a
done
if [ -n "$isscore" ]; then n=$(cat "$first"); echo "VMAF score: $((112 - n)).0" >&2; exit 0; fi
if [ -n "$q" ]; then echo "$q" > "$out"; else cp "$in" "$out"; fi
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestVMAFProfileSearchesAndEncodesAtTheFoundQuality(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mp4")
	e := engine(t, srcStreams, 60_000)
	e.FFmpeg = scoringFFmpeg(t)
	p := Profile{Name: "q", Mode: VMAF, Codec: H265, VMAF: 95, Output: Replace}
	rep, err := e.Convert(context.Background(), Request{Path: path, Profile: p})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Encoder != "libx265" || rep.Quality != 17 || rep.Score != 95 {
		t.Fatalf("encoder=%s quality=%d score=%v, want libx265 17 95", rep.Encoder, rep.Quality, rep.Score)
	}
	got, err := os.ReadFile(filepath.Join(dir, "Title.2020.x265-GRP.mkv"))
	if err != nil || strings.TrimSpace(string(got)) != "17" {
		t.Fatalf("the result was encoded at %q (%v), want 17", got, err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".skein-convert-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestVMAFProfileThatCannotMeetItsTargetLeavesTheOriginal(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mp4")
	e := engine(t, srcStreams, 60_000)
	e.FFmpeg = scoringFFmpeg(t)
	p := Profile{Name: "q", Mode: VMAF, Codec: H265, VMAF: 99, Output: Replace}
	if _, err := e.Convert(context.Background(), Request{Path: path, Profile: p}); err == nil {
		t.Fatal("want an error")
	}
	if _, err := os.Stat(filepath.Join(dir, "Title.2020.x264-GRP.mp4")); err != nil {
		t.Fatal("the original must stay")
	}
}
