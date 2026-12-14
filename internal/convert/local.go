package convert

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/adamsih300u/skein/internal/probe"
)

// runLimit stops a hung mount from holding a machine for ever.
const runLimit = 48 * time.Hour

// defaultCRF is used when a profile encodes at a VMAF target; the search for
// the right value is not built yet.
const defaultCRF = 23

// Local runs FFmpeg on this machine. It reads the file, writes the result
// beside it under a temporary name, checks it, then puts it in place.
type Local struct {
	FFmpeg string
	Probe  probe.Engine
	Node   string // this machine's name, reported with each answer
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
	if req.Profile.Mode == VMAF {
		return Reply{}, errors.New("a VMAF target is not supported yet: edit the profile to use CRF")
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
	args := Args(req.Profile, req.Path, tmp, src.Streams, SoftwareEncoder(req.Profile.Codec), crfOf(req.Profile))
	if err := encode(ctx, l.FFmpeg, args, srcMs, req.Progress); err != nil {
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

func crfOf(p Profile) int {
	if p.Mode == CRF {
		return p.CRF
	}
	return defaultCRF
}
