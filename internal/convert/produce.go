package convert

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"

	"github.com/adamsih300u/skein/internal/probe"
)

// suspect marks an error that hardware decode may have caused: FFmpeg failed,
// or its result did not pass the checks. Its text is the error's own.
type suspect struct{ error }

func (s suspect) Unwrap() error { return s.error }

// produce writes the checked result to tmp and returns what it holds. It
// decodes in hardware where the machine can. When that attempt fails, the
// whole job runs again with the CPU decoding, so samples, scores and the full
// encode always read the source the same way (ADR 0095).
func (l Local) produce(ctx context.Context, req Request, src probe.Result, srcMs int64, tmp string, rep *Reply) (probe.Result, int64, error) {
	var decode []string
	if v, ok := mainVideo(src.Streams); ok && req.Profile.Encodes() {
		decode = l.Decode.Args(ctx, v)
	}
	out, outMs, err := l.attempt(ctx, req, src, srcMs, tmp, decode, rep)
	var s suspect
	if len(decode) == 0 || ctx.Err() != nil || !errors.As(err, &s) {
		return out, outMs, err
	}
	slog.Warn("convert: hardware decode failed; trying the CPU", "file", filepath.Base(req.Path), "err", err)
	req.say(Status{Note: "Hardware decode failed. Starting again with the CPU decoding."})
	return l.attempt(ctx, req, src, srcMs, tmp, nil, rep)
}

// attempt settles the quality, encodes the whole file to tmp and checks it.
func (l Local) attempt(ctx context.Context, req Request, src probe.Result, srcMs int64, tmp string, decode []string, rep *Reply) (probe.Result, int64, error) {
	enc, q, err := l.settle(ctx, req, src, srcMs, decode, rep)
	if err != nil {
		return probe.Result{}, 0, err
	}
	args := Args(req.Profile, req.Path, tmp, src.Streams, enc, q)
	encProgress := req.Progress
	if sampled(req.Profile) && encProgress != nil {
		encProgress = func(f float64) { req.Progress(searchShare + f*(1-searchShare)) }
	}
	req.say(Status{Stage: Encoding, Encoder: enc.Name, Hardware: enc.Hardware, Quality: q,
		Note: fmt.Sprintf("Encoding the whole file with %s at %s %d.", enc.Name, enc.qualityName(), q)})
	if err := encodeWatched(ctx, l.FFmpeg, args, srcMs, encProgress, req.speedReporter()); err != nil {
		return probe.Result{}, 0, err
	}
	req.say(Status{Stage: Checking, Note: "Encode finished. Checking the result."})
	out, err := l.Probe.Probe(ctx, tmp)
	if err != nil {
		return probe.Result{}, 0, suspect{fmt.Errorf("read the result: %w", err)}
	}
	var outMs int64
	if out.DurationMs != nil {
		outMs = *out.DurationMs
	}
	if err := Verify(req.Profile, src.Streams, srcMs, out.Streams, outMs); err != nil {
		return probe.Result{}, 0, suspect{err}
	}
	return out, outMs, nil
}
