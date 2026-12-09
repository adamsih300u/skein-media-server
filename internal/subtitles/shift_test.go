package subtitles

import (
	"testing"
	"time"
)

func TestShift(t *testing.T) {
	in := "WEBVTT\n\n00:00:01.500 --> 00:00:03.000\nHi\n\n01:00:00.000 --> 01:00:02.250\nBye\n"
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, in},
		{2 * time.Second, "WEBVTT\n\n00:00:03.500 --> 00:00:05.000\nHi\n\n01:00:02.000 --> 01:00:04.250\nBye\n"},
		{-2 * time.Second, "WEBVTT\n\n00:00:00.000 --> 00:00:01.000\nHi\n\n00:59:58.000 --> 01:00:00.250\nBye\n"},
	}
	for _, c := range cases {
		if got := string(Shift([]byte(in), c.d)); got != c.want {
			t.Errorf("Shift by %v:\n got %q\nwant %q", c.d, got, c.want)
		}
	}
}
