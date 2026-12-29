package markers

import (
	"testing"
	"time"
)

func TestLimit(t *testing.T) {
	const gb = 1_000_000_000
	for _, c := range []struct {
		name string
		req  Request
		want time.Duration
	}{
		{"unknown size", Request{Op: Trickplay}, 15 * time.Minute},
		{"large file", Request{Op: Trickplay, SizeBytes: 24 * gb}, 65 * time.Minute},
		{"credits read a part", Request{Op: Credits, SizeBytes: 24 * gb}, 15 * time.Minute},
		{"fingerprint reads a part", Request{Op: Fingerprint, SizeBytes: 24 * gb}, 15 * time.Minute},
	} {
		if got := c.req.Limit(); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
