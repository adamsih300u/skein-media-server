package media

import "testing"

func TestSettle(t *testing.T) {
	const hour = 3600_000
	tests := []struct {
		name     string
		pos, dur int64
		resume   int64
		watched  bool
	}{
		{"just started", 10_000, hour, 0, false},
		{"midway", 1800_000, hour, 1800_000, false},
		{"at the threshold", 3240_000, hour, 0, true},
		{"credits", 3500_000, hour, 0, true},
		{"unknown duration keeps position", 600_000, 0, 600_000, false},
		{"negative clamps", -5, hour, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resume, watched := Settle(tc.pos, tc.dur)
			if resume != tc.resume || watched != tc.watched {
				t.Fatalf("Settle(%d, %d) = %d, %v; want %d, %v", tc.pos, tc.dur, resume, watched, tc.resume, tc.watched)
			}
		})
	}
}
