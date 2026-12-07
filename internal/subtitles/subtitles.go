// Package subtitles turns one subtitle track of a video into WebVTT. Embedded
// tracks and files beside the video go through the same call, so the native
// and Jellyfin APIs cannot disagree about which tracks exist.
package subtitles

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/transcode"
)

// ErrNoTrack means the video has no such text subtitle track.
var ErrNoTrack = errors.New("no such subtitle track")

// Tracks is every text subtitle track of a video: those inside the file and
// the subtitle files beside it. Each track's Index is what Fetch takes.
func Tracks(streams media.Streams, video string) media.Streams {
	return media.WithSidecars(streams, video).Text()
}

// Fetch returns track index of the video at path as WebVTT.
func Fetch(ctx context.Context, tm *transcode.Manager, streams media.Streams, path string, index int) ([]byte, error) {
	if tm == nil {
		return nil, ErrNoTrack
	}
	if index >= media.ExternalBase {
		for _, sc := range media.FindSidecars(path) {
			if sc.Stream.Index == index {
				return tm.SubtitleFile(ctx, sc.Path)
			}
		}
		return nil, ErrNoTrack
	}
	if st, ok := streams.ByIndex(index, media.Subtitle); !ok || !st.IsText() {
		return nil, ErrNoTrack
	}
	// The read outlives a caller who gives up, so asking again finds it done.
	// ffmpeg keeps its own time limit.
	work := context.WithoutCancel(ctx)
	return extracted.get(path, index, func() ([]byte, error) {
		if vtt, err := indexed(path, index); err == nil {
			return vtt, nil
		}
		return tm.Subtitle(work, path, index)
	})
}
