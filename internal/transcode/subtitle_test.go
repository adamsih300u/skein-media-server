package transcode

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSubtitleArgsReadTheFileOnceForAllTracks(t *testing.T) {
	a := SubtitleArgs("/m/a.mkv", []SubtitleOut{{Index: 2, Path: "/c/2.vtt"}, {Index: 5, Path: "/c/5.vtt"}})
	got := strings.Join(a, " ")
	for _, want := range []string{"-map 0:2 -f webvtt /c/2.vtt", "-map 0:5 -f webvtt /c/5.vtt"} {
		if !strings.Contains(got, want) {
			t.Errorf("args %q lack %q", got, want)
		}
	}
	if i := slices.Index(a, "-i"); i < 0 || a[i+1] != "/m/a.mkv" || strings.Count(got, "-i ") != 1 {
		t.Errorf("args %q must open the input once", got)
	}
}

func TestSubtitleLimitGrowsWithTheFile(t *testing.T) {
	if got := subtitleLimit(40_000); got != subtitleBase {
		t.Errorf("a small file gets %s, want %s", got, subtitleBase)
	}
	if got := subtitleLimit(13_908_652_054); got < 90*time.Minute || got > 2*time.Hour {
		t.Errorf("a 13.9 GB film gets %s, want 90 minutes to 2 hours", got)
	}
}
