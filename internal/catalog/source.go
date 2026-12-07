package catalog

import "github.com/adamsih300u/skein/internal/playback"

// Source is the file as the playback decider sees it, under a viewer's
// bitrate limit (0 for none).
func (f File) Source(maxBitRate int64) playback.Source {
	var rate int64
	if f.DurationMs > 0 {
		rate = f.SizeBytes * 8000 / f.DurationMs
	}
	return playback.Source{Container: f.Container, Streams: f.Streams, BitRate: rate, MaxBitRate: maxBitRate}
}
