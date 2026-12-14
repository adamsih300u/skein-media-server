package convert

import (
	"path/filepath"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// codecNames maps ffprobe codec names to profile codecs.
var codecNames = map[string]Codec{"h264": H264, "hevc": H265, "av1": AV1}

// Matches reports whether a file already satisfies the profile, so the queue
// skips it: right container, right video codec and size, no stream to drop
// and no audio track to encode.
func Matches(p Profile, path string, streams media.Streams) bool {
	if !strings.EqualFold(filepath.Ext(path), ".mkv") {
		return false
	}
	for _, s := range streams {
		switch s.Type {
		case media.Video:
			if isCover(s) {
				continue
			}
			if p.Encodes() && codecNames[s.Codec] != p.Codec {
				return false
			}
			if p.MaxHeight > 0 && s.Height > p.MaxHeight {
				return false
			}
		case media.Audio:
			if !p.keeps(s.Language) || p.dropsAudio(s, streams) || p.Audio.needs(s, streams) {
				return false
			}
		case media.Subtitle:
			if !p.keeps(s.Language) {
				return false
			}
		}
	}
	return true
}

// isCover is true for an attached picture, which is never re-encoded.
func isCover(s media.Stream) bool { return s.Codec == "mjpeg" || s.Codec == "png" }

// dropsAudio is true when the profile removes commentary or description
// track s. It keeps every track when no main track would be left.
func (p Profile) dropsAudio(s media.Stream, streams media.Streams) bool {
	if !p.Audio.DropExtras || s.Type != media.Audio || s.IsMainAudio() {
		return false
	}
	for _, t := range streams {
		if t.Type == media.Audio && t.IsMainAudio() && p.keeps(t.Language) {
			return true
		}
	}
	return false
}

// Kept returns the streams the output holds, in file order.
func Kept(p Profile, streams media.Streams) media.Streams {
	var out media.Streams
	for _, s := range streams {
		if p.dropsAudio(s, streams) {
			continue
		}
		if s.Type == media.Video || p.keeps(s.Language) {
			out = append(out, s)
		}
	}
	return out
}
