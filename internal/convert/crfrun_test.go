package convert

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bloatFFmpeg grows every encode to 4 KB and logs each output it writes.
// Anything that is not an encode is a copy.
func bloatFFmpeg(t *testing.T, log string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ffmpeg")
	script := `#!/bin/sh
prev=; q=; in=
for a; do
  if [ "$prev" = -crf ] || [ "$prev" = -qp ]; then q=$a; fi
  if [ "$prev" = -i ]; then in=$a; fi
  prev=$a; out=$a
done
echo "$out" >> "` + log + `"
if [ -n "$q" ]; then head -c 4096 /dev/zero > "$out"; else cp "$in" "$out"; fi
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestSampled(t *testing.T) {
	cases := []struct {
		p    Profile
		want bool
	}{
		{Profile{Mode: VMAF}, true},
		{Profile{Mode: CRF, MinSavingPercent: 20}, true},
		{Profile{Mode: CRF}, false},
		{Profile{Mode: Copy, MinSavingPercent: 20}, false},
	}
	for _, c := range cases {
		if got := sampled(c.p); got != c.want {
			t.Errorf("sampled(%s, min %d) = %v, want %v", c.p.Mode, c.p.MinSavingPercent, got, c.want)
		}
	}
}

func TestCRFWithMinimumThatPassesItsSamplesEncodes(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mp4")
	e := engine(t, srcStreams, 60_000)
	e.FFmpeg = scoringFFmpeg(t) // an encode writes "22", far smaller than the source
	p := enc
	p.MinSavingPercent = 20
	var stages []Stage
	req := Request{Path: path, Profile: p, Status: func(s Status) {
		if s.Stage != "" {
			stages = append(stages, s.Stage)
		}
	}}
	rep, err := e.Convert(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Quality != 22 {
		t.Fatalf("quality = %d, want 22", rep.Quality)
	}
	if len(stages) < 2 || stages[1] != Searching {
		t.Fatalf("stages = %v, want the samples after reading", stages)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".skein-convert-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestCRFWithMinimumStopsBeforeTheFullEncode(t *testing.T) {
	dir, path := setup(t, "Title.2020.x264-GRP.mp4")
	log := filepath.Join(t.TempDir(), "calls")
	e := engine(t, srcStreams, 60_000)
	e.FFmpeg = bloatFFmpeg(t, log)
	p := enc
	p.MinSavingPercent = 20
	_, err := e.Convert(context.Background(), Request{Path: path, Profile: p})
	if err == nil || !strings.Contains(err.Error(), "samples save about") || !strings.Contains(err.Error(), "raise the CRF") {
		t.Fatalf("err = %v", err)
	}
	calls, _ := os.ReadFile(log)
	if strings.Contains(string(calls), ".part.") {
		t.Fatalf("the full encode ran:\n%s", calls)
	}
	if !strings.Contains(string(calls), ".samples") {
		t.Fatalf("no samples were encoded:\n%s", calls)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("the original must stay")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".skein-convert-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestCRFWithoutMinimumCutsNoSamples(t *testing.T) {
	_, path := setup(t, "Title.2020.x264-GRP.mp4")
	log := filepath.Join(t.TempDir(), "calls")
	e := engine(t, srcStreams, 60_000)
	e.FFmpeg = bloatFFmpeg(t, log)
	// The result is larger, but with no minimum the job still succeeds.
	if _, err := e.Convert(context.Background(), Request{Path: path, Profile: enc}); err != nil {
		t.Fatal(err)
	}
	if calls, _ := os.ReadFile(log); strings.Contains(string(calls), ".samples") {
		t.Fatalf("samples were cut:\n%s", calls)
	}
}
