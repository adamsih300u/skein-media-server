package subtitles

import (
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// Pick is the track a person who keeps captions on starts with: English first,
// then the file's default, then the first. Forced tracks (signs, foreign
// lines) come last, because they are not full dialogue. ok is false for no tracks.
func Pick(tracks media.Streams) (index int, ok bool) {
	best, bestScore := -1, -1
	for i, t := range tracks {
		score := 0
		switch strings.ToLower(t.Language) {
		case "en", "eng", "english":
			score += 4
		}
		if t.Default {
			score += 2
		}
		if !t.Forced {
			score += 8
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	if best < 0 {
		return 0, false
	}
	return tracks[best].Index, true
}
