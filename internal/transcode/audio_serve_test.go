package transcode

import (
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/playback"
)

func TestAudioArgs(t *testing.T) {
	flac := strings.Join(musicArgs(AudioJob{Path: "/m/a.ape", AudioIdx: 0, Codec: "ape", Target: playback.TargetFLAC}), " ")
	if !strings.Contains(flac, "-c:a flac") || !strings.HasSuffix(flac, "-f flac pipe:1") || strings.Contains(flac, "-ss") {
		t.Errorf("flac args: %s", flac)
	}
	aac := strings.Join(musicArgs(AudioJob{Path: "/m/a.wv", AudioIdx: 1, Codec: "wavpack", Target: playback.TargetAAC, StartMs: 90500}), " ")
	for _, want := range []string{"-ss 90.500", "-map 0:1", "-b:a 256k", "-f adts"} {
		if !strings.Contains(aac, want) {
			t.Errorf("aac args %q lack %q", aac, want)
		}
	}
}

func TestAudioArgsBitrateAndDSD(t *testing.T) {
	low := musicArgs(AudioJob{Target: playback.TargetAAC, Kbps: 8})
	if !slices.Contains(low, "64k") {
		t.Errorf("bitrate below the floor: %v", low)
	}
	high := musicArgs(AudioJob{Target: playback.TargetAAC, Kbps: 9999})
	if !slices.Contains(high, "512k") {
		t.Errorf("bitrate above the ceiling: %v", high)
	}
	dsd := musicArgs(AudioJob{Codec: "dsd_lsbf_planar", Target: playback.TargetFLAC})
	if !slices.Contains(dsd, "-ar") || !slices.Contains(dsd, "96000") {
		t.Errorf("dsd is not resampled: %v", dsd)
	}
}
