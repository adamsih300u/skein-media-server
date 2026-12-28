package markers

import (
	"context"
	"log/slog"

	"github.com/adamsih300u/skein/internal/media"
)

// withDecode runs a video job with this machine's hardware decode. When that
// run fails, the job runs again on the CPU (ADR 0095).
func (l Local) withDecode(ctx context.Context, path string, job func(decode []string) error) error {
	decode := l.decodeArgs(ctx, path)
	err := job(decode)
	if err == nil || len(decode) == 0 || ctx.Err() != nil {
		return err
	}
	slog.Warn("markers: hardware decode failed; trying the CPU", "file", path, "err", err)
	return job(nil)
}

// decodeArgs reads the file's video stream and returns the flags that decode
// it in hardware, or nil.
func (l Local) decodeArgs(ctx context.Context, path string) []string {
	if l.Decode == nil || l.Probe == nil {
		return nil
	}
	res, err := l.Probe.Probe(ctx, path)
	if err != nil {
		return nil // FFmpeg reports what is wrong with the file
	}
	v, ok := res.Streams.First(media.Video)
	if !ok {
		return nil
	}
	return l.Decode(ctx, v)
}
