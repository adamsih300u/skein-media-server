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
	req.say(Status{Stage: Reading, Note: "Reading " + filepath.Base(req.Path) + " on " + l.Node + "."})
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
		req.say(Status{Note: "The file already matches the profile. Nothing to do."})
		rep.Matched = true
		return rep, nil
	}
	if v, ok := mainVideo(src.Streams); ok {
		if why := Skipped(req.Profile, v); why != "" {
			req.say(Status{Note: "Nothing to do: " + why + "."})
			rep.Matched, rep.Skipped = true, why
			return rep, nil
		}
		if err := CheckSource(req.Profile, v); err != nil {
			return Reply{}, err
		}
	}
	var srcMs int64
	if src.DurationMs != nil {
		srcMs = *src.DurationMs
	}
	dir, base := filepath.Split(req.Path)
	tmp := filepath.Join(dir, ".skein-convert-"+base+".part.mkv")
	defer os.Remove(tmp)
	enc, q, err := l.settle(ctx, req, src, srcMs, &rep)
	if err != nil {
		return Reply{}, err
	}
	args := Args(req.Profile, req.Path, tmp, src.Streams, enc, q)
	encProgress := req.Progress
	if sampled(req.Profile) && encProgress != nil {
		encProgress = func(f float64) { req.Progress(searchShare + f*(1-searchShare)) }
	}
	req.say(Status{Stage: Encoding, Encoder: enc.Name, Hardware: enc.Hardware, Quality: q,
		Note: fmt.Sprintf("Encoding the whole file with %s at %s %d.", enc.Name, enc.qualityName(), q)})
	if err := encodeWatched(ctx, l.FFmpeg, args, srcMs, encProgress, req.speedReporter()); err != nil {
		return Reply{}, err
	}
	req.say(Status{Stage: Checking, Note: "Encode finished. Checking the result."})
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
	if err := CheckSaving(req.Profile, st.Size(), tmp); err != nil {
		return Reply{}, err
	}
	if err := unchanged(req.Path, st); err != nil {
		return Reply{}, err
	}
	req.say(Status{Stage: Placing, Note: "Check passed. Putting the result in place."})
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
// both on the reply. A CRF profile uses its own number and, with a minimum
// saving, checks it on samples first; a VMAF profile searches for one.
func (l Local) settle(ctx context.Context, req Request, src probe.Result, srcMs int64, rep *Reply) (Encoder, int, error) {
	p, path := req.Profile, req.Path
	v, hasVideo := mainVideo(src.Streams)
	var ready []string
	if l.Hardware != nil {
		ready = l.Hardware(ctx)
	}
	enc, why := Choose(p, v, ready)
	if why != "" && enc.Name != "" && len(ready) > 0 {
		slog.Info("convert: software encoder", "file", filepath.Base(path), "reason", why)
	}
	req.say(Status{Encoder: enc.Name, Hardware: enc.Hardware, Note: chosenNote(enc, why)})
	rep.Encoder = enc.Name
	if p.Mode == CRF {
		rep.Quality = p.CRF
		if sampled(p) && hasVideo {
			req.say(Status{Stage: Searching})
			if err := l.estimateCRF(ctx, req, v, rep.SourceSize, srcMs, enc); err != nil {
				return enc, 0, err
			}
		}
		return enc, p.CRF, nil
	}
	req.say(Status{Stage: Searching})
	found, err := l.findQuality(ctx, req, v, rep.SourceSize, srcMs, enc)
	if err != nil {
		return enc, 0, err
	}
	rep.Quality, rep.Score = found.Quality, found.Score
	return enc, found.Quality, nil
}
