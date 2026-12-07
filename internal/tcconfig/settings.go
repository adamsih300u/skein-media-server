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
	AheadSeconds int    `json:"aheadSeconds"`
	Encoder      string `json:"encoder"`
}

// The range of AheadSeconds.
const (
	minAhead = 30
	maxAhead = 1800
)

// Validate reports the first setting out of range.
func (s Settings) Validate() error {
	if s.AheadSeconds < minAhead || s.AheadSeconds > maxAhead {
		return fmt.Errorf("%w: aheadSeconds must be between %d and %d", ErrInvalid, minAhead, maxAhead)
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
	return Settings{AheadSeconds: min(max(int(ahead.Seconds()), minAhead), maxAhead), Encoder: encoder}
}

// Limits is the settings as the transcode manager takes them.
func (s Settings) Limits() transcode.Limits {
	l := transcode.DefaultLimits
	l.Ahead = time.Duration(s.AheadSeconds) * time.Second
	return l
}
