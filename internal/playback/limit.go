package playback

import (
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// The bitrate limit a viewer's connection is under (ADR 0013). A file of
// unknown bitrate passes.

const overPrefix = "over "

// OverLimit reports whether the file as it is would exceed the viewer's limit.
func (s Source) OverLimit() bool { return s.MaxBitRate > 0 && s.rate() > s.MaxBitRate }

// rate is the file's bits per second. For video the whole file is judged
// (many containers give no per-stream figure); for music the streams are, so
// embedded cover art doesn't count.
func (s Source) rate() int64 {
	_, video := s.Streams.First(media.Video)
	sum := totalBitrate(s)
	if s.BitRate > 0 && (video || sum == 0) {
		return s.BitRate
	}
	return sum
}

func overReason(part string, max int64) Reason {
	return Reason{part, overPrefix + strconv.FormatFloat(float64(max)/1e6, 'f', -1, 64) + " Mbps"}
}

// OverValue is the limit named by a reason that exists because of one.
func (r Reason) OverValue() (string, bool) { return strings.CutPrefix(r.Value, overPrefix) }

// CapAudio converts a music plan that would exceed the limit to AAC.
func CapAudio(src Source, p Plan) Plan {
	if !src.OverLimit() || (p.Mode == Transcode && p.Target != TargetFLAC) {
		return p
	}
	p.Mode, p.Audio, p.Target = Transcode, Encode, TargetAAC
	p.Reasons = append(p.Reasons, overReason("audio", src.MaxBitRate))
	return p
}
