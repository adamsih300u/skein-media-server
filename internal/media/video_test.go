package media

import "testing"

func TestFileYear(t *testing.T) {
	for name, want := range map[string]int32{
		"/v/Popeye's Mistletoe (1955).mp4": 1955,
		"/v/1965 - Bing Crosby.mp4":        1965,
		"/v/Party 2004-12-25.mov":          2004,
		"/v/IMG_20190704_1200.mp4":         2019,
		"/v/The Snowman.mp4":               0,
		"/v/Madeline 101.mp4":              0,
	} {
		var got int32
		if y := FileYear(name); y != nil {
			got = *y
		}
		if got != want {
			t.Errorf("%s: %d, want %d", name, got, want)
		}
	}
}
