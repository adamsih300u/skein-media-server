package keyframes

import (
	"io"

	"github.com/adamsih300u/skein/internal/matroska"
)

// mkv reads the Cues entries of the first video track.
func mkv(r io.ReaderAt) ([]float64, error) {
	f, err := matroska.Open(r)
	if err != nil {
		return nil, err
	}
	var video uint64
	for _, t := range f.Tracks {
		if t.Type == matroska.VideoTrack {
			video = t.Number
			break
		}
	}
	var times []float64
	for _, c := range f.Cues {
		if c.Track == video {
			times = append(times, float64(c.Time)*f.Scale)
		}
	}
	return times, nil
}
