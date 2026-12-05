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

// scrobbleMinMs and scrobbleHalf are the usual rule for counting a play of a
// track: half of it, or four minutes, whichever comes first.
const scrobbleMaxMs = 4 * 60 * 1000

// ScrobbleDue reports whether a listener who stopped at positionMs has played
// enough of a track to count it as a play. A track of unknown length counts
// after 30 seconds.
func ScrobbleDue(positionMs, durationMs int64) bool {
	if durationMs <= 0 {
		return positionMs >= MinResume.Milliseconds()
	}
	return positionMs*2 >= durationMs || positionMs >= scrobbleMaxMs
}
