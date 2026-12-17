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
	"strconv"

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
	dir := filepath.Join(filepath.Dir(path), ".skein-convert-"+filepath.Base(path)+".samples")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Found{}, fmt.Errorf("make the sample folder: %w", err)
	}
	defer os.RemoveAll(dir)

	samples := Samples(srcMs)
	req.say(Status{Note: fmt.Sprintf("Searching for the quality that scores VMAF %.1f. Cutting %d samples.", p.VMAF, len(samples))})
	var refs []string
	var base sampleSizes
	for i, s := range samples {
		ref := filepath.Join(dir, "ref"+strconv.Itoa(i)+".mkv")
		if err := encode(ctx, l.FFmpeg, SampleArgs(path, ref, s, v), 0, nil); err != nil {
			return Found{}, fmt.Errorf("cut a sample: %w", err)
		}
		refs = append(refs, ref)
		base.RefBytes += fileSize(ref)
		base.RefMs += s.LenMs
	}
	sizes := map[int]sampleSizes{}
	// Each sample holds one video stream, at index 0.
	one := v
	one.Index = 0
	sample := media.Streams{one}
	threads := min(runtime.NumCPU(), 8)

	var scored int
	score := func(ctx context.Context, q int) (float64, error) {
		var sum float64
		sz := base
		for i, ref := range refs {
			got := filepath.Join(dir, "enc"+strconv.Itoa(i)+".mkv")
			if err := encode(ctx, l.FFmpeg, Args(p, ref, got, sample, enc, q), 0, nil); err != nil {
				return 0, err
			}
			sz.EncBytes += fileSize(got)
			s, err := l.vmaf(ctx, got, ref, v.Depth(), threads, p.MaxHeight)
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
func (l Local) vmaf(ctx context.Context, encoded, ref string, depth, threads, maxH int) (float64, error) {
	cmd := exec.CommandContext(ctx, l.FFmpeg, ScoreArgs(encoded, ref, depth, threads, maxH)...)
	var out bytes.Buffer
	cmd.Stderr, cmd.Stdout = &out, &out
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, fmt.Errorf("score a sample: %w", err)
	}
	return ParseScore(out.String())
}
