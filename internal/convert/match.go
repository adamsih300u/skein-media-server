package convert

import (
	"path/filepath"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// codecNames maps ffprobe codec names to profile codecs.
var codecNames = map[string]Codec{"h264": H264, "hevc": H265, "av1": AV1}

// Matches reports whether a file already satisfies the profile, so the queue
// skips it: right container, right video codec, no stream to drop.
func Matches(p Profile, path string, streams media.Streams) bool {
	if !strings.EqualFold(filepath.Ext(path), ".mkv") {
		return false
	}
	for _, s := range streams {
		switch s.Type {
		case media.Video:
			if p.Encodes() && codecNames[s.Codec] != p.Codec && !isCover(s) {
				return false
			}
		case media.Audio, media.Subtitle:
			if !p.keeps(s.Language) {
				return false
			}
		}
	}
	return true
}

// isCover is true for an attached picture, which is never re-encoded.
func isCover(s media.Stream) bool { return s.Codec == "mjpeg" || s.Codec == "png" }

// Kept returns the streams the output holds, in file order.
func Kept(p Profile, streams media.Streams) media.Streams {
	var out media.Streams
	for _, s := range streams {
		if s.Type == media.Video || p.keeps(s.Language) {
			out = append(out, s)
		}
	}
	return out
}
