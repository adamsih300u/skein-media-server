package convert

import (
	"context"
	"fmt"
	"os"

	"github.com/adamsih300u/skein/internal/media"
)

// sampled says whether a job encodes samples before the full encode: a VMAF
// profile always does, and a CRF profile does when it sets a minimum saving
// (ADR 0089).
func sampled(p Profile) bool {
	return p.Mode == VMAF || (p.Mode == CRF && p.MinSavingPercent > 0)
}

// estimateCRF encodes samples of the file at the profile's own quality and
// stops a file that cannot reach the minimum saving, before the full encode
// (ADR 0089).
func (l Local) estimateCRF(ctx context.Context, req Request, v media.Stream, srcSize, srcMs int64, enc Encoder) error {
	set, err := l.cutSamples(ctx, req.Path, v, srcMs)
	defer set.remove()
	if err != nil {
		return err
	}
	q := req.Profile.CRF
	req.say(Status{Quality: q, Note: fmt.Sprintf("Estimating the saving from %d samples at %s %d.", len(set.refs), enc.qualityName(), q)})
	sz := set.base
	for i, ref := range set.refs {
		got := set.encoded(i)
		if err := encode(ctx, l.FFmpeg, Args(req.Profile, ref, got, set.streams, enc, q), 0, nil); err != nil {
			return err
		}
		sz.EncBytes += fileSize(got)
		os.Remove(got)
		if req.Progress != nil {
			req.Progress(searchShare * float64(i+1) / float64(len(set.refs)))
		}
	}
	saved := savedPercent(srcSize, estimateResult(srcSize, srcMs, sz))
	req.say(Status{Note: fmt.Sprintf("The samples save about %d%% (minimum %d%%).", saved, req.Profile.MinSavingPercent)})
	return checkEstimate(req.Profile, srcSize, srcMs, sz)
}
