package media

import "time"

// Watch-progress policy. Every API goes through Settle, so a stop at 92% is
// "watched" for every client.
const (
	// WatchedFraction is how far in a title counts as watched.
	WatchedFraction = 0.90
	// MinResume is the least progress worth resuming; earlier stops start over.
	MinResume = 30 * time.Second
)

// Settle turns a reported playback position into what is stored: the resume
// position (0 for none) and whether the title is now watched. durationMs is
// the server's own figure, 0 when unknown.
func Settle(positionMs, durationMs int64) (resumeMs int64, watched bool) {
	if positionMs < 0 {
		positionMs = 0
	}
	if durationMs > 0 && float64(positionMs) >= WatchedFraction*float64(durationMs) {
		return 0, true
	}
	if positionMs < MinResume.Milliseconds() {
		return 0, false
	}
	return positionMs, false
}
