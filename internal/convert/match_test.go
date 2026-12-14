package convert

import (
	"slices"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

var sample = media.Streams{
	{Index: 0, Type: media.Video, Codec: "h264"},
	{Index: 1, Type: media.Audio, Codec: "ac3", Language: "eng"},
	{Index: 2, Type: media.Audio, Codec: "ac3", Language: "fra"},
	{Index: 3, Type: media.Subtitle, Codec: "mov_text", Language: "eng"},
	{Index: 4, Type: media.Video, Codec: "mjpeg"},
}

func TestMatches(t *testing.T) {
	enc := Profile{Mode: CRF, Codec: H265, CRF: 22, Output: Replace}
	if Matches(enc, "a.mkv", sample) {
		t.Error("an H264 file matched an H265 profile")
	}
	if !Matches(Profile{Mode: Copy, Output: Replace}, "a.mkv", sample) {
		t.Error("a copy profile should match an MKV that drops nothing")
	}
	if Matches(Profile{Mode: Copy, Output: Replace}, "a.mp4", sample) {
		t.Error("an MP4 matched, but the output is MKV")
	}
	en := Profile{Mode: Copy, Languages: []string{"eng"}, Output: Replace}
	if Matches(en, "a.mkv", sample) {
		t.Error("a file with a French track matched an English-only profile")
	}
}

func TestArgsMapByIndexAndCopyTheCover(t *testing.T) {
	p := Profile{Mode: CRF, Codec: H265, CRF: 22, Languages: []string{"eng"}, Output: Replace}
	got := Args(p, "in.mp4", "out.mkv", sample, SoftwareEncoder(H265), 22)
	for _, want := range [][]string{
		{"-map", "0:0"}, {"-map", "0:1"}, {"-map", "0:3"}, {"-map", "0:4"},
		{"-c:v:0", "libx265"}, {"-c:s:0", "srt"}, {"-crf", "22"},
	} {
		if !containsRun(got, want) {
			t.Errorf("args lack %v: %v", want, got)
		}
	}
	if slices.Contains(got, "0:2") || slices.Contains(got, "-c:v:1") {
		t.Errorf("args map the French track or encode the cover: %v", got)
	}
}

func containsRun(a, run []string) bool {
	for i := 0; i+len(run) <= len(a); i++ {
		if slices.Equal(a[i:i+len(run)], run) {
			return true
		}
	}
	return false
}
