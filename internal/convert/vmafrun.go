package convert

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/adamsih300u/skein/internal/media"
)

// searchShare is the part of a VMAF job's progress bar the quality search
// fills. The full encode fills the rest.
const searchShare = 0.2

// findQuality searches for the quality number that meets the profile's VMAF
// target. It cuts samples beside the original, encodes them at each number
// the search tries, and removes everything before it returns. It also stops
// a file whose samples show it cannot reach the minimum saving (ADR 0086).
func (l Local) findQuality(ctx context.Context, req Request, v media.Stream, srcSize, srcMs int64, enc Encoder) (Found, error) {
	p, path, progress := req.Profile, req.Path, req.Progress
	if err := checkScorable(v); err != nil {
		return Found{}, err
	}
	req.say(Status{Note: fmt.Sprintf("Searching for the quality that scores VMAF %.1f. Cutting %d samples.", p.VMAF, len(Samples(srcMs)))})
	set, err := l.cutSamples(ctx, path, v, srcMs)
	defer set.remove()
	if err != nil {
		return Found{}, err
	}
	refs, base, sample := set.refs, set.base, set.streams
	sizes := map[int]sampleSizes{}
	threads := min(runtime.NumCPU(), 8)

	var scored int
	score := func(ctx context.Context, q int) (float64, error) {
		var sum float64
		sz := base
		for i, ref := range refs {
			got := set.encoded(i)
			if err := encode(ctx, l.FFmpeg, Args(p, ref, got, sample, enc, q), 0, nil); err != nil {
				return 0, err
			}
			sz.EncBytes += fileSize(got)
			s, err := l.vmaf(ctx, got, ref, v, threads, p.MaxHeight, enc.Decode)
			os.Remove(got)
			if err != nil {
				return 0, err
			}
			sum += s
			scored++
			if progress != nil {
				// The search reports up to searchShare, assuming the most tries.
				progress(searchShare * min(float64(scored)/float64(maxTries*len(refs)), 1))
			}
		}
		mean := sum / float64(len(refs))
		sizes[q] = sz
		saved := savedPercent(srcSize, estimateResult(srcSize, srcMs, sz))
		req.say(Status{Quality: q, Score: mean, Note: fmt.Sprintf("Tried %s %d: VMAF %.1f (target %.1f), saves about %d%%.", enc.qualityName(), q, mean, p.VMAF, saved)})
		// A failing score means the chosen number will be lower and the file
		// larger, so a short estimate here already decides the job.
		if mean < p.VMAF {
			if err := checkEstimate(p, srcSize, srcMs, sz); err != nil {
				return 0, err
			}
		}
		return mean, nil
	}
	found, err := Search(ctx, enc, p.VMAF, score)
	if err == nil {
		err = checkEstimate(p, srcSize, srcMs, sizes[found.Quality])
	}
	if err == nil {
		req.say(Status{Quality: found.Quality, Score: found.Score, Note: fmt.Sprintf("Chose %s %d, VMAF %.1f.", enc.qualityName(), found.Quality, found.Score)})
	}
	for _, t := range found.Tried {
		slog.Info("convert: vmaf try", "file", filepath.Base(path), "encoder", enc.Name, "quality", t.Quality, "score", t.Score)
	}
	return found, err
}

// vmaf scores one encode against its reference.
func (l Local) vmaf(ctx context.Context, encoded, ref string, v media.Stream, threads, maxH int, decode []string) (float64, error) {
	cmd := exec.CommandContext(ctx, l.FFmpeg, ScoreArgs(encoded, ref, v, threads, maxH, decode)...)
	var out bytes.Buffer
	cmd.Stderr, cmd.Stdout = &out, &out
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, suspect{fmt.Errorf("score a sample: %w", err)}
	}
	return ParseScore(out.String())
}
