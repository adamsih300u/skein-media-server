package playback

import "testing"

func TestReasonText(t *testing.T) {
	for r, want := range map[Reason]string{
		{"container", "matroska"}:    "this device can't play matroska files",
		{"container", "flac in mp4"}: "flac audio can't be stored in mp4 files",
		{"video", "hevc"}:            "this device can't decode hevc video",
		{"video", "vp9 in HLS"}:      "vp9 video can't go into HLS as it is",
		{"video", "none"}:            "the file has no video track",
		{"audio", "dts"}:             "this device can't play dts audio",
		{"audio", "flac in HLS"}:     "flac audio can't go into HLS as it is",
		{"audio", "another track"}:   "you picked a different audio track",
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
