package transcode

import (
	"fmt"

	"github.com/adamsih300u/skein/internal/playback"
)

// mpegtsDelay is ffmpeg's -muxdelay for MPEG-TS. The muxer shifts every
// timestamp later by twice this, so Origin readings are shifted back.
const (
	mpegtsDelay  = 0.7
	mpegtsOffset = 2 * mpegtsDelay
)

// isTS reports whether the plan cuts MPEG-TS segments. Anything else is fMP4.
func isTS(p playback.Plan) bool { return p.Segments == playback.MPEGTS }

// segmentExt is the file extension of a plan's segments.
func segmentExt(p playback.Plan) string {
	if isTS(p) {
		return "ts"
	}
	return "m4s"
}

// segmentName is the name a session serves segment i under.
func segmentName(i int, p playback.Plan) string {
	return fmt.Sprintf("seg%05d.%s", i, segmentExt(p))
}

// clockShift is how far the muxer moves a piece's timestamps off the source's.
func clockShift(p playback.Plan) float64 {
	if isTS(p) {
		return mpegtsOffset
	}
	return 0
}
