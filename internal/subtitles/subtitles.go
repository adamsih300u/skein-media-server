// Package subtitles turns one subtitle track of a video into WebVTT. Embedded
// tracks and files beside the video go through the same call, so the native
// and Jellyfin APIs cannot disagree about which tracks exist.
package subtitles

import (
	"context"
	"errors"

	"golang.org/x/sync/singleflight"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/transcode"
)

// ErrNoTrack means the video has no such text subtitle track.
var ErrNoTrack = errors.New("no such subtitle track")

// extractor is the part of transcode.Manager this package uses.
type extractor interface {
	Subtitles(input string, outs []transcode.SubtitleOut) error
	SubtitleFile(ctx context.Context, input string) ([]byte, error)
}

// Service reads subtitle tracks and keeps the embedded ones on disk. A nil
// Service has no tracks.
type Service struct {
	ffmpeg extractor
	store  store
	tracks singleflight.Group // one read per track
	files  singleflight.Group // one full read per file
}

// New returns a Service that keeps tracks under cacheDir. tm is nil when this
// process has no transcode role; it then serves no tracks.
func New(tm *transcode.Manager, cacheDir string) *Service {
	if tm == nil {
		return nil
	}
	return newService(tm, cacheDir)
}

func newService(x extractor, cacheDir string) *Service {
	s := &Service{ffmpeg: x, store: newStore(cacheDir)}
	s.store.clearTemp()
	return s
}

// Tracks is every text subtitle track of a video: those inside the file and
// the subtitle files beside it. Each track's Index is what Fetch takes.
func Tracks(streams media.Streams, video string) media.Streams {
	return media.WithSidecars(streams, video).Text()
}

// Fetch returns track index of the video at path as WebVTT.
func (s *Service) Fetch(ctx context.Context, streams media.Streams, path string, index int) ([]byte, error) {
	if s == nil {
		return nil, ErrNoTrack
	}
	if index >= media.ExternalBase {
		for _, sc := range media.FindSidecars(path) {
			if sc.Stream.Index == index {
				return s.ffmpeg.SubtitleFile(ctx, sc.Path)
			}
		}
		return nil, ErrNoTrack
	}
	if st, ok := streams.ByIndex(index, media.Subtitle); !ok || !st.IsText() {
		return nil, ErrNoTrack
	}
	return s.embedded(ctx, streams.Text(), path, index)
}
