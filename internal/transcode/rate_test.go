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

func TestRateModes(t *testing.T) {
	const limit = 2_000_000
	cases := []struct {
		encoder  string
		free     []string // with no limit
		capped   []string // under a limit
		notCaped []string // must be absent under a limit
	}{
		{Software, nil, []string{"-maxrate", "-bufsize"}, []string{"-b:v"}},
		{"h264_vaapi", []string{"-qp", "19"}, []string{"-maxrate", "-bufsize", "-b:v"}, []string{"-qp"}},
		{"h264_rkmpp", []string{"-b:v", "16M", "-maxrate", "40M"}, []string{"-maxrate", "-bufsize", "-b:v"}, nil},
	}
	for _, tc := range cases {
		free := rateFlags(tc.encoder, 0)
		if !slices.Equal(free, tc.free) {
			t.Errorf("%s with no limit = %v, want %v", tc.encoder, free, tc.free)
		}
		capped := rateFlags(tc.encoder, videoBudget(Job{Plan: playback.Plan{MaxBitRate: limit}}))
		for _, want := range tc.capped {
			if !slices.Contains(capped, want) {
				t.Errorf("%s under a limit: missing %s in %v", tc.encoder, want, capped)
			}
		}
		for _, bad := range tc.notCaped {
			if slices.Contains(capped, bad) {
				t.Errorf("%s under a limit: unexpected %s in %v", tc.encoder, bad, capped)
			}
		}
	}
}

func TestQualityIsTheDefault(t *testing.T) {
	if got := strings.Join(encoderFlags(Software), " "); !strings.Contains(got, "-crf 18") {
		t.Errorf("software flags: %s", got)
	}
	if got := rateFlags("no-such-encoder", 2_000_000); slices.Contains(got, "-b:v") {
		t.Errorf("unknown encoder runs as software, which takes no -b:v: %v", got)
	}
}
