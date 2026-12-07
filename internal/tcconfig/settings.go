// Package tcconfig is the admin's transcode settings: saved in the database,
// shared by every pod, and applied to the pod's transcode manager.
package tcconfig

import (
	"errors"
	"fmt"
	"time"

	"github.com/adamsih300u/skein/internal/transcode"
)

// Encoder choices that are not ffmpeg encoder names.
const (
	Auto     = "auto"     // a hardware encoder that passed its test, else software
	Software = "software" // always libx264
)

// ErrInvalid marks settings the caller must fix.
var ErrInvalid = errors.New("invalid transcode settings")

// Settings is how the server converts video.
type Settings struct {
	AheadSeconds   int    `json:"aheadSeconds"`
	BehindSeconds  int    `json:"behindSeconds"`
	StreamLimitMB  int    `json:"streamLimitMb"`
	ScratchLimitMB int    `json:"scratchLimitMb"` // 0 = the whole scratch space
	Encoder        string `json:"encoder"`
}

type bounds struct {
	name      string
	v, lo, hi int
}

// Validate reports the first setting out of range.
func (s Settings) Validate() error {
	checks := []bounds{
		{"aheadSeconds", s.AheadSeconds, 30, 1800},
		{"behindSeconds", s.BehindSeconds, 10, 600},
		{"streamLimitMb", s.StreamLimitMB, 256, 65536},
	}
	if s.ScratchLimitMB != 0 {
		checks = append(checks, bounds{"scratchLimitMb", s.ScratchLimitMB, 512, 1 << 20})
	}
	for _, c := range checks {
		if c.v < c.lo || c.v > c.hi {
			return fmt.Errorf("%w: %s must be between %d and %d", ErrInvalid, c.name, c.lo, c.hi)
		}
	}
	if !validEncoder(s.Encoder) {
		return fmt.Errorf("%w: unknown encoder %q", ErrInvalid, s.Encoder)
	}
	return nil
}

func validEncoder(name string) bool {
	return name == Auto || name == Software || transcode.Supported(name)
}

// Defaults are the settings until an admin saves some. ahead and encoder come
// from the environment.
func Defaults(ahead time.Duration, encoder string) Settings {
	if !validEncoder(encoder) {
		encoder = Software
	}
	d := transcode.DefaultLimits
	return Settings{
		AheadSeconds:  min(max(int(ahead.Seconds()), 30), 1800),
		BehindSeconds: int(d.Behind.Seconds()),
		StreamLimitMB: int(d.Bytes >> 20),
		Encoder:       encoder,
	}
}

// Limits is the settings as the transcode manager takes them.
func (s Settings) Limits() transcode.Limits {
	return transcode.Limits{
		Ahead:  time.Duration(s.AheadSeconds) * time.Second,
		Behind: time.Duration(s.BehindSeconds) * time.Second,
		Bytes:  int64(s.StreamLimitMB) << 20,
		Shared: int64(s.ScratchLimitMB) << 20,
	}
}
