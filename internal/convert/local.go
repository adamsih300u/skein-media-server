package convert

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/adamsih300u/skein/internal/probe"
)

// runLimit stops a hung mount from holding a machine for ever.
const runLimit = 48 * time.Hour

// Local runs FFmpeg on this machine. It reads the file, writes the result
// beside it under a temporary name, checks it, then puts it in place.
type Local struct {
	FFmpeg string
	Probe  probe.Engine
	Node   string // this machine's name, reported with each answer
	// Hardware lists the hardware encoders whose test encode worked here. Nil
	// means software only.
	Hardware func(context.Context) []string
}

// Ready implements Engine.
func (Local) Ready(context.Context) bool { return true }

// Convert implements Engine.
func (l Local) Convert(ctx context.Context, req Request) (Reply, error) {
	ctx, cancel := context.WithTimeout(ctx, runLimit)
	defer cancel()
	if err := req.Profile.Validate(); err != nil {
		return Reply{}, err
	}
	if req.Started != nil {
		req.Started(l.Node)
	}
	src, err := l.Probe.Probe(ctx, req.Path)
	if err != nil {
		return Reply{}, fmt.Errorf("read %s: %w", filepath.Base(req.Path), err)
	}
	st, err := os.Stat(req.Path)
	if err != nil {
		return Reply{}, err
	}
	rep := Reply{Node: l.Node, SourceSize: st.Size(), Path: req.Path}
	if Matches(req.Profile, req.Path, src.Streams) {
		rep.Matched = true
		return rep, nil
	}
	var srcMs int64
	if src.DurationMs != nil {
		srcMs = *src.DurationMs
	}
	dir, base := filepath.Split(req.Path)
	tmp := filepath.Join(dir, ".skein-convert-"+base+".part.mkv")
	defer os.Remove(tmp)
	enc, q, err := l.settle(ctx, req.Profile, req.Path, src, srcMs, &rep, req.Progress)
	if err != nil {
		return Reply{}, err
	}
	args := Args(req.Profile, req.Path, tmp, src.Streams, enc, q)
	encProgress := req.Progress
	if req.Profile.Mode == VMAF && encProgress != nil {
		encProgress = func(f float64) { req.Progress(searchShare + f*(1-searchShare)) }
	}
	if err := encode(ctx, l.FFmpeg, args, srcMs, encProgress); err != nil {
		return Reply{}, err
	}
	out, err := l.Probe.Probe(ctx, tmp)
	if err != nil {
		return Reply{}, fmt.Errorf("read the result: %w", err)
	}
	var outMs int64
	if out.DurationMs != nil {
		outMs = *out.DurationMs
	}
	if err := Verify(req.Profile, src.Streams, srcMs, out.Streams, outMs); err != nil {
		return Reply{}, err
	}
	final, err := place(req.Profile, req.Path, tmp)
	if err != nil {
		return Reply{}, err
	}
	fi, err := os.Stat(final)
	if err != nil {
		return Reply{}, err
	}
	rep.Path, rep.ResultSize, rep.DurationMs, rep.Streams = final, fi.Size(), outMs, out.Streams
	return rep, nil
}

// settle picks the encoder and the quality number for a file, and records
// both on the reply. A CRF profile uses its own number; a VMAF profile
// searches for one.
func (l Local) settle(ctx context.Context, p Profile, path string, src probe.Result, srcMs int64, rep *Reply, progress func(float64)) (Encoder, int, error) {
	v, _ := mainVideo(src.Streams)
	var ready []string
	if l.Hardware != nil {
		ready = l.Hardware(ctx)
	}
	enc, why := Choose(p, v, ready)
	if why != "" && enc.Name != "" && len(ready) > 0 {
		slog.Info("convert: software encoder", "file", filepath.Base(path), "reason", why)
	}
	rep.Encoder = enc.Name
	if p.Mode == CRF {
		rep.Quality = p.CRF
		return enc, p.CRF, nil
	}
	found, err := l.findQuality(ctx, p, path, v, srcMs, enc, progress)
	if err != nil {
		return enc, 0, err
	}
	rep.Quality, rep.Score = found.Quality, found.Score
	return enc, found.Quality, nil
}
