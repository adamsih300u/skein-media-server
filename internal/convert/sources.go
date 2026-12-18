package convert

import (
	"fmt"
	"slices"

	"github.com/adamsih300u/skein/internal/media"
)

// SourceCodecs lists the ffprobe video codec names a profile can convert from,
// best first. The OpenAPI enum and the web labels follow this list.
var SourceCodecs = []string{"av1", "hevc", "vp9", "h264", "mpeg4", "vc1", "mpeg2video"}

// rank orders the target codecs: a higher rank is a newer codec.
var rank = map[string]int{"av1": 4, "hevc": 3, "vp9": 3, "h264": 2, "mpeg4": 1, "vc1": 1, "mpeg2video": 0}

// DefaultSources returns the codecs that rank below target: the ones worth
// converting. An unknown target returns none, which means any codec.
func DefaultSources(target Codec) []string {
	top, ok := rank[ffprobeName(target)]
	if !ok {
		return nil
	}
	var out []string
	for _, c := range SourceCodecs {
		if rank[c] < top {
			out = append(out, c)
		}
	}
	return out
}

// Skipped says why the profile's source list leaves out a file, or "" when
// the list allows it. The queue applies the same rule (ADR 0081); this check
// catches a file that Sonarr or Radarr replaced after it was queued.
func Skipped(p Profile, v media.Stream) string {
	if len(p.SourceCodecs) == 0 || slices.Contains(p.SourceCodecs, v.Codec) {
		return ""
	}
	return fmt.Sprintf("the file is now %s, which the profile does not convert", v.Codec)
}

func ffprobeName(c Codec) string {
	if c == H265 {
		return "hevc"
	}
	return string(c)
}

func validSources(list []string) error {
	for _, c := range list {
		if _, ok := rank[c]; !ok {
			return fmt.Errorf("unknown source codec %q", c)
		}
	}
	return nil
}
