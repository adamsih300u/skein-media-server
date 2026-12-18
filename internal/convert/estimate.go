package convert

import (
	"fmt"
	"os"
)

// estimateMargin is how many percent below the minimum saving an estimate
// must fall before the job stops early. Samples miss some of the file, so a
// close call goes on to the full encode and the exact check (ADR 0086, 0089).
const estimateMargin = 5

// sampleSizes adds up the video bytes of the source samples and of their
// encodes at one quality.
type sampleSizes struct {
	RefBytes, EncBytes, RefMs int64
}

// estimateResult predicts the size of the whole result. The samples give the
// source's video bitrate and the share the encode keeps. Everything that is
// not video is assumed to stay the same size.
func estimateResult(srcSize, srcMs int64, s sampleSizes) int64 {
	if s.RefBytes <= 0 || s.RefMs <= 0 || srcMs <= 0 {
		return srcSize
	}
	video := min(s.RefBytes*srcMs/s.RefMs, srcSize)
	return srcSize - video + video*s.EncBytes/s.RefBytes
}

// checkEstimate stops a job whose estimated saving falls more than
// estimateMargin below the profile's minimum.
func checkEstimate(p Profile, srcSize, srcMs int64, s sampleSizes) error {
	if p.MinSavingPercent == 0 {
		return nil
	}
	got := estimateResult(srcSize, srcMs, s)
	saved := savedPercent(srcSize, got)
	if saved > p.MinSavingPercent-estimateMargin {
		return nil
	}
	fix := "Lower the minimum saving or the VMAF target, then retry"
	if p.Mode == CRF {
		fix = "Lower the minimum saving or raise the CRF, then retry"
	}
	return fmt.Errorf("the samples save about %d%% (%d bytes would become about %d bytes), below the %d%% minimum. Nothing was encoded and the original stays. %s",
		saved, srcSize, got, p.MinSavingPercent, fix)
}

// fileSize is the size of path, or 0 when it cannot be read.
func fileSize(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.Size()
}
