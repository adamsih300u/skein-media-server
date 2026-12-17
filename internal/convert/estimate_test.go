package convert

import (
	"strings"
	"testing"
)

func TestEstimateScalesVideoAndKeepsTheRest(t *testing.T) {
	// 10 samples of 20 s hold 200 MB of video: 1 MB/s. A 1000 s file holds
	// 1000 MB of video, plus 200 MB of audio and subtitles.
	s := sampleSizes{RefBytes: 200e6, RefMs: 200_000, EncBytes: 100e6}
	if got := estimateResult(1200e6, 1_000_000, s); got != 700e6 {
		t.Fatalf("got %d, want 700000000", got)
	}
}

func TestEstimateNeverCountsMoreVideoThanTheFile(t *testing.T) {
	s := sampleSizes{RefBytes: 400e6, RefMs: 200_000, EncBytes: 200e6}
	if got := estimateResult(1000e6, 1_000_000, s); got != 500e6 {
		t.Fatalf("got %d, want 500000000", got)
	}
}

func TestCheckEstimate(t *testing.T) {
	src, ms := int64(1000e6), int64(1_000_000)
	sized := func(encPerRef float64) sampleSizes {
		return sampleSizes{RefBytes: 200e6, RefMs: 200_000, EncBytes: int64(200e6 * encPerRef)}
	}
	cases := []struct {
		name  string
		min   int
		ratio float64 // encoded video per source video
		stop  bool
	}{
		{"off never stops", 0, 1.2, false},
		{"well short stops", 40, 0.9, true},
		{"larger stops", 10, 1.1, true},
		{"within the margin goes on", 40, 0.63, false},
		{"just past the margin stops", 40, 0.66, true},
		{"enough goes on", 40, 0.5, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := checkEstimate(Profile{MinSavingPercent: c.min}, src, ms, sized(c.ratio))
			if c.stop != (err != nil) {
				t.Fatalf("stop = %v, err = %v", c.stop, err)
			}
			if err != nil && !strings.Contains(err.Error(), "samples save about") {
				t.Fatalf("message: %v", err)
			}
		})
	}
}
