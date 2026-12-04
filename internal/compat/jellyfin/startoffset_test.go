package jellyfin

import "testing"

func TestStartSec(t *testing.T) {
	cases := []struct {
		ticks int64
		want  float64
	}{
		{0, 0},
		{-5, 0},
		{10_000_000, 1},
		{905_000_000, 90.5},
	}
	for _, c := range cases {
		if got := (PlaybackInfoRequest{StartTimeTicks: c.ticks}).startSec(); got != c.want {
			t.Errorf("ticks %d: got %v, want %v", c.ticks, got, c.want)
		}
	}
}
