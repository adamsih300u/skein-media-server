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

func TestFileOutsideTheSourceListIsSkipped(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mkv")
	e := engine(t, srcStreams, 60_000)
	e.Probe = stubProbe{src: probe.Result{DurationMs: ms(60_000), Streams: media.Streams{{Type: media.Video, Codec: "hevc"}}}}
	p := Profile{Name: "av1", Mode: CRF, Codec: AV1, CRF: 30, Output: Replace, SourceCodecs: []string{"h264"}}
	rep, err := e.Convert(context.Background(), Request{Path: path, Profile: p})
	if err != nil || !rep.Matched || !strings.Contains(rep.Skipped, "hevc") {
		t.Fatalf("rep = %+v err = %v", rep, err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*av1*")); len(left) != 0 {
		t.Fatalf("a result was written: %v", left)
	}
}

// swappingFFmpeg copies its input to its output, then rewrites the input, as
// Sonarr does when it upgrades the file during an encode.
func swappingFFmpeg(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ffmpeg")
	script := "#!/bin/sh\nprev=; for a; do if [ \"$prev\" = -i ]; then in=$a; fi; prev=$a; out=$a; done\ncp \"$in\" \"$out\"\necho upgraded >> \"$in\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestFileReplacedDuringEncodeIsLeftAlone(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mp4")
	e := engine(t, srcStreams, 60_000)
	e.FFmpeg = swappingFFmpeg(t)
	_, err := e.Convert(context.Background(), Request{Path: path, Profile: enc})
	if err == nil || !strings.Contains(err.Error(), "replaced during conversion") {
		t.Fatalf("err = %v", err)
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), "upgraded") {
		t.Fatal("the new file must stay")
	}
	for _, pat := range []string{"*x265*", ".skein-convert-*"} {
		if left, _ := filepath.Glob(filepath.Join(dir, pat)); len(left) != 0 {
			t.Errorf("left behind: %v", left)
		}
	}
}
