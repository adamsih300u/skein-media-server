package transcode

import (
	"slices"
	"testing"
)

func TestSubtitleArgs(t *testing.T) {
	a := SubtitleArgs("/m/a.mkv", 5)
	for _, pair := range [][]string{{"-map", "0:5"}, {"-f", "webvtt"}, {"-i", "/m/a.mkv"}} {
		i := slices.Index(a, pair[0])
		if i < 0 || a[i+1] != pair[1] {
			t.Errorf("args %v lack %v", a, pair)
		}
	}
	if a[len(a)-1] != "pipe:1" {
		t.Errorf("output goes to %q, want stdout", a[len(a)-1])
	}
}
