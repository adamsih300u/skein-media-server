package hwenc

import (
	"context"
	"slices"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// DecodeFunc returns the FFmpeg flags that decode v in hardware on this
// machine. They go before the -i they apply to. Nil means the CPU decodes.
// Frames return to system memory, so filters are the same either way.
type DecodeFunc func(ctx context.Context, v media.Stream) []string

// Args calls f. A nil f decodes on the CPU.
func (f DecodeFunc) Args(ctx context.Context, v media.Stream) []string {
	if f == nil {
		return nil
	}
	return f(ctx, v)
}

// DecodeArgs is the DecodeFunc for the machine this report describes.
func (r Report) DecodeArgs(v media.Stream) []string {
	i := slices.IndexFunc(r.Decoders, func(d Decoder) bool { return d.Codec == v.Codec })
	if i < 0 || r.Decoders[i].Status != DecodeHardware {
		return nil
	}
	switch r.Decoders[i].Via {
	case "vaapi":
		return []string{"-hwaccel", "vaapi", "-hwaccel_device", VAAPIDevice}
	case "rkmpp":
		if rockchipExact(v) {
			return []string{"-hwaccel", "rkmpp"}
		}
	}
	return nil
}

// rockchipExact reports whether the Rockchip decoder gives the same frames as
// the CPU for v (ADR 0095). It deinterlaces interlaced video by itself, and
// its MPEG-2 frames and times differ, so those stay on the CPU. AV1 has no
// interlaced coding: a field order on it is only the container's label.
func rockchipExact(v media.Stream) bool {
	if (v.Interlaced() && v.Codec != "av1") || !fourTwoZero(v.PixFmt) {
		return false
	}
	switch v.Codec {
	case "h264":
		return v.Depth() == 8
	case "hevc", "av1", "vp9":
		return v.Depth() <= 10
	}
	return false
}

// fourTwoZero accepts 4:2:0 pixel formats, and an unknown one.
func fourTwoZero(pixFmt string) bool {
	return pixFmt == "" || strings.HasPrefix(pixFmt, "yuv420p") || strings.HasPrefix(pixFmt, "yuvj420p")
}

// DecodeArgs reads the last report. It never probes: before the first report
// it answers nil, so a video never waits for a probe.
func (r *Reporter) DecodeArgs(_ context.Context, v media.Stream) []string {
	rep, ok := r.Cached()
	if !ok {
		return nil
	}
	return rep.DecodeArgs(v)
}

// DecodeArgsProbed is DecodeArgs for background jobs: it waits for a report.
func (r *Reporter) DecodeArgsProbed(ctx context.Context, v media.Stream) []string {
	rep, err := r.Get(ctx)
	if err != nil {
		return nil
	}
	return rep.DecodeArgs(v)
}
