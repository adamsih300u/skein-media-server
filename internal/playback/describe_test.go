package playback

import "testing"

func TestReasonText(t *testing.T) {
	for r, want := range map[Reason]string{
		{"container", "matroska"}:    "device cannot play matroska files",
		{"container", "flac in mp4"}: "flac audio cannot be stored in mp4 files",
		{"video", "hevc"}:            "device cannot decode hevc video",
		{"video", "vp9 in HLS"}:      "vp9 video cannot go into HLS as it is",
		{"video", "none"}:            "file has no video track",
		{"audio", "dts"}:             "device cannot play dts audio",
		{"audio", "flac in HLS"}:     "flac audio cannot go into HLS as it is",
		{"audio", "another track"}:   "you picked another audio track",
		{"audio", "language filter"}: "language filter is on",
	} {
		if got := r.Text(); got != want {
			t.Errorf("%v: %q, want %q", r, got, want)
		}
	}
}

func TestPlanSummary(t *testing.T) {
	for _, tc := range []struct {
		plan Plan
		want string
	}{
		{Plan{Mode: Direct, Video: Copy, Audio: Copy}, "direct play (file as is)"},
		{Plan{Mode: Remux, Video: Copy, Audio: Copy}, "remux over HLS: video copied, audio copied"},
		{Plan{Mode: Transcode, Video: Copy, Audio: Encode}, "transcode over HLS: video copied, audio converted"},
		{Plan{Mode: Transcode, Video: None, Audio: Encode}, "transcode: audio converted"},
	} {
		if got := tc.plan.Summary(); got != tc.want {
			t.Errorf("%q, want %q", got, tc.want)
		}
	}
}
