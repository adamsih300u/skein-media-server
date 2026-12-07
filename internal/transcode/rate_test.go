package transcode

import (
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

func TestArgsUnderLimit(t *testing.T) {
	job := func(limit int64) string {
		args, err := Args(Job{
			Input: "in.mkv", Dir: "/tmp/x", Audio: media.Stream{Channels: 6},
			Plan: playback.Plan{Mode: playback.Transcode, Video: playback.Encode, Audio: playback.Encode, MaxBitRate: limit},
		})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(slices.Clone(args), " ")
	}
	if got := job(0); strings.Contains(got, "-maxrate") || !strings.Contains(got, "min(ih,1080)") || !strings.Contains(got, "-ac 6") {
		t.Errorf("no limit: %s", got)
	}
	got := job(2_000_000)
	for _, want := range []string{"-maxrate 1772k", "-bufsize 3544k", "min(ih,720)", "-ac 2", "-b:a 128k"} {
		if !strings.Contains(got, want) {
			t.Errorf("2 Mbps: missing %q in %s", want, got)
		}
	}
}
