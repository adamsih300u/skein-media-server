package convert

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
)

const (
	// A file gets one sample for each sampleEveryMs of runtime, at least
	// minSamples and at most maxSamples (ADR 0086, after ADR 0083).
	minSamples    = 6
	maxSamples    = 14
	sampleEveryMs = 8 * 60_000
	sampleMs      = 20_000
	// A file shorter than this is scored whole: its samples would overlap.
	wholeBelowMs = 2 * minSamples * sampleMs
)

// sampleCount is how many samples a file of durationMs gets.
func sampleCount(durationMs int64) int {
	return int(max(minSamples, min(maxSamples, durationMs/sampleEveryMs)))
}

// Sample is one stretch of the source the search encodes and scores.
type Sample struct{ StartMs, LenMs int64 }

// Samples spreads sampleCount(durationMs) stretches evenly through a file, so one dark or
// busy scene does not decide the quality for the rest. A short file is one
// sample: the whole of it.
func Samples(durationMs int64) []Sample {
	if durationMs < wholeBelowMs {
		return []Sample{{0, durationMs}}
	}
	n := sampleCount(durationMs)
	out := make([]Sample, n)
	for i := range out {
		mid := durationMs * int64(i+1) / int64(n+1)
		out[i] = Sample{StartMs: mid - sampleMs/2, LenMs: sampleMs}
	}
	return out
}

// mainVideo is the stream the search scores: the first that is not cover art.
func mainVideo(streams media.Streams) (media.Stream, bool) {
	for _, s := range streams {
		if s.Type == media.Video && !isCover(s) {
			return s, true
		}
	}
	return media.Stream{}, false
}

// checkScorable refuses a source VMAF cannot judge. Its models are trained
// on standard-range video, so an HDR score would mislead.
func checkScorable(v media.Stream) error {
	if v.HDR() {
		return errors.New("VMAF scores are not valid for HDR video: use a CRF profile for this title")
	}
	return nil
}

// SampleArgs cuts a sample out of the source without re-encoding it.
func SampleArgs(in, out string, s Sample, video media.Stream) []string {
	return []string{
		"-hide_banner", "-nostdin", "-y",
		"-ss", seconds(s.StartMs), "-t", seconds(s.LenMs), "-i", in,
		"-map", "0:" + strconv.Itoa(video.Index), "-c", "copy", "-an", "-sn", "-f", "matroska", out,
	}
}

// ScoreArgs compares an encode with its sample. Both sides are scaled to at
// most 1080p wide and brought to one pixel format, because the VMAF model is
// trained at that size and the filter needs matching frames. When the profile
// caps the height (maxH), the reference is scaled to the cap first, so the
// score measures the encode and not the resize. An interlaced reference is
// deinterlaced as the encode was (ADR 0088), and decoded as the encode read it.
func ScoreArgs(encoded, reference string, v media.Stream, threads, maxH int, decode []string) []string {
	pf := "yuv420p"
	if v.Depth() > 8 {
		pf = "yuv420p10le"
	}
	side := fmt.Sprintf("scale='min(1920,iw)':-2:flags=bicubic,format=%s,setpts=PTS-STARTPTS", pf)
	ref := side
	if maxH > 0 {
		ref = ScaleFilter(maxH) + "," + ref
	}
	if v.Interlaced() {
		ref = deinterlace + "," + ref
	}
	graph := fmt.Sprintf("[0:v]%s[d];[1:v]%s[r];[d][r]libvmaf=n_threads=%d", side, ref, threads)
	a := append([]string{"-hide_banner", "-nostdin", "-i", encoded}, decode...)
	return append(a, "-i", reference, "-lavfi", graph, "-f", "null", "-")
}

var scoreLine = regexp.MustCompile(`VMAF score:\s*([0-9]+(?:\.[0-9]+)?)`)

// ParseScore reads the score out of FFmpeg's output.
func ParseScore(out string) (float64, error) {
	m := scoreLine.FindStringSubmatch(out)
	if m == nil {
		return 0, errors.New("FFmpeg printed no VMAF score: its build may lack libvmaf")
	}
	return strconv.ParseFloat(m[1], 64)
}

func seconds(ms int64) string { return strconv.FormatFloat(float64(ms)/1000, 'f', 3, 64) }
