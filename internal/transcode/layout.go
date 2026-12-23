package transcode

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/adamsih300u/skein/internal/playback"
)

// slack is how far a piece's start may sit from a planned cut and still
// belong to it (B-frame ordering, audio priming, rounding).
const slack = 0.25

// minTail is the shortest final segment; anything less joins the one before.
const minTail = 1.0

// minSegment is the shortest segment cut from copied video.
const minSegment = 2.0

// layout is the planned segments of a session: segment i runs from cuts[i]
// to cuts[i+1], in seconds of the source.
type layout struct{ cuts []float64 }

// gridLayout cuts every SegmentSeconds: encoded video gets keyframes there.
func gridLayout(duration float64) layout {
	var keys []float64
	for t := 0.0; t < duration; t += SegmentSeconds {
		keys = append(keys, t)
	}
	return keyLayout(keys, duration)
}

// keyLayout cuts at the last keyframe that keeps a segment within
// SegmentSeconds. A segment runs longer only where keyframes are further
// apart, so a short shot is not joined to a long one after it: a Roku gives
// up on a segment that is too large (46.6 MB failed).
func keyLayout(keys []float64, duration float64) layout {
	// A source whose clock doesn't start near zero is shifted to it, as
	// ffmpeg's -start_at_zero does.
	origin := 0.0
	if len(keys) > 0 && keys[0] > 10 {
		origin = keys[0]
	}
	cuts := []float64{0}
	for i, k := range keys {
		t, next := k-origin, duration
		if i+1 < len(keys) {
			next = keys[i+1] - origin
		}
		last := cuts[len(cuts)-1]
		if t-last >= minSegment-slack && next-last > SegmentSeconds+slack && duration-t >= minTail {
			cuts = append(cuts, t)
		}
	}
	return layout{cuts: append(cuts, max(duration, cuts[len(cuts)-1]+minTail))}
}

func (l layout) count() int          { return len(l.cuts) - 1 }
func (l layout) start(i int) float64 { return l.cuts[i] }
func (l layout) end(i int) float64   { return l.cuts[i+1] }

// at is the segment that holds time t.
func (l layout) at(t float64) int {
	i := sort.SearchFloat64s(l.cuts, t+slack) - 1
	return min(max(i, 0), l.count()-1)
}

// playlist is the complete VOD playlist, valid before any segment exists.
func (l layout) playlist(p playback.Plan) string {
	longest := 0.0
	for i := range l.count() {
		longest = max(longest, l.end(i)-l.start(i))
	}
	version, header := 7, fmt.Sprintf("#EXT-X-MAP:URI=%q\n", InitFile) // fMP4 needs the init segment
	if isTS(p) {
		version, header = 3, ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "#EXTM3U\n#EXT-X-VERSION:%d\n#EXT-X-TARGETDURATION:%d\n"+
		"#EXT-X-MEDIA-SEQUENCE:0\n#EXT-X-PLAYLIST-TYPE:VOD\n#EXT-X-INDEPENDENT-SEGMENTS\n%s",
		version, int(math.Ceil(longest)), header)
	for i := range l.count() {
		fmt.Fprintf(&b, "#EXTINF:%.6f,\n%s\n", l.end(i)-l.start(i), segmentName(i, p))
	}
	b.WriteString("#EXT-X-ENDLIST\n")
	return b.String()
}
