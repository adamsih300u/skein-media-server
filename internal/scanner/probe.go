package scanner

import (
	"context"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/probe"
)

// probeResult is what the scanner keeps from ffprobe.
type probeResult struct {
	durationMs *int64
	width      *int32
	height     *int32
	streams    media.Streams
	tags       map[string]string
	coverCodec string
	chapters   []probeChapter
}

// probeChapter is one embedded chapter; times are milliseconds into the file.
type probeChapter struct {
	title        string
	startMs, end int64
}

// fromProbe maps the shared probe result to the scanner's own.
func fromProbe(r probe.Result) probeResult {
	out := probeResult{durationMs: r.DurationMs, width: r.Width, height: r.Height,
		streams: r.Streams, tags: r.Tags, coverCodec: r.CoverCodec}
	for _, c := range r.Chapters {
		out.chapters = append(out.chapters, probeChapter{title: c.Title, startMs: c.StartMs, end: c.EndMs})
	}
	return out
}

// probe reads one file through the scanner's engine: a worker when one is
// connected, ffprobe on this machine otherwise (ADR 0055).
func (s *Scanner) probe(ctx context.Context, path string) (probeResult, error) {
	r, err := s.opts.Prober.Probe(ctx, path)
	return fromProbe(r), err
}
