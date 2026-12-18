package convert

import (
	"fmt"

	"github.com/adamsih300u/skein/internal/media"
)

// maxDrift is how far the result's length may differ from the source's.
const maxDrift = 1000 // milliseconds

// Verify checks a converted file before it is allowed to replace anything:
// its length is within a second of the source, and it holds every stream the
// profile writes, by type. An encoded audio track counts as a track even
// though its codec changed.
func Verify(p Profile, src media.Streams, srcMs int64, got media.Streams, gotMs int64) error {
	if srcMs > 0 {
		if d := gotMs - srcMs; d > maxDrift || d < -maxDrift {
			return fmt.Errorf("the result is %d ms from the original length: the original is unchanged", d)
		}
	}
	want, have := count(outStreams(Outputs(p, src))), count(got)
	for _, t := range []media.StreamType{media.Video, media.Audio, media.Subtitle} {
		if have[t] < want[t] {
			return fmt.Errorf("the result has %d %s streams and the profile keeps %d: the original is unchanged", have[t], t, want[t])
		}
	}
	return keptHDR(src, got)
}

// keptHDR checks that an HDR source gives an HDR result with the same
// transfer, so a lost colour tag never replaces a file (ADR 0088).
func keptHDR(src, got media.Streams) error {
	s, ok := mainVideo(src)
	if !ok || !s.HDR() {
		return nil
	}
	if g, _ := mainVideo(got); g.ColorTrans != s.ColorTrans {
		return fmt.Errorf("the result lost the HDR transfer (%s became %q): the original is unchanged", s.ColorTrans, g.ColorTrans)
	}
	return nil
}

func outStreams(outs []Out) media.Streams {
	s := make(media.Streams, len(outs))
	for i, o := range outs {
		s[i] = o.Src
	}
	return s
}

func count(s media.Streams) map[media.StreamType]int {
	n := map[media.StreamType]int{}
	for _, st := range s {
		n[st.Type]++
	}
	return n
}
