package jellyfin

import (
	"slices"
	"testing"

	"github.com/adamsih300u/skein/internal/playback"
)

func TestTranscodeReasonsMapAndDedupe(t *testing.T) {
	plan := playback.Plan{Reasons: []playback.Reason{
		{Part: "video", Value: "hevc"},
		{Part: "video", Value: "hevc 10-bit"},
		{Part: "audio", Value: "eac3"},
		{Part: "audio", Value: "another track"},
		{Part: "container", Value: "mkv"},
	}}
	want := []string{"VideoCodecNotSupported", "AudioCodecNotSupported", "AudioIsExternal", "ContainerNotSupported"}
	if got := transcodeReasons(plan); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := reasonsParam(playback.Plan{}); got != "" {
		t.Fatalf("direct plan gave %q", got)
	}
}
