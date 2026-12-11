package markers

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	fingerprintMs = 10 * 60_000
	runLimit      = 15 * time.Minute // a hung mount must not hold a worker for ever
)

// Local runs FFmpeg on this machine.
type Local struct {
	FFmpeg string
	Node   string // this machine's name, reported with each answer
}

// Ready implements Engine. FFmpeg is always there.
func (Local) Ready(context.Context) bool { return true }

// Analyse implements Engine.
func (l Local) Analyse(ctx context.Context, req Request) (Reply, error) {
	ctx, cancel := context.WithTimeout(ctx, runLimit)
	defer cancel()
	if req.Started != nil {
		req.Started(l.Node)
	}
	r := Reply{Node: l.Node}
	var err error
	switch req.Op {
	case Fingerprint:
		r.Fingerprint, err = l.fingerprint(ctx, req.Path)
	case Credits:
		r.CreditsAtMs, err = l.credits(ctx, req)
	case Trickplay:
		r.Sheets, err = l.trickplay(ctx, req.Path)
	default:
		err = fmt.Errorf("unknown marker operation %q", req.Op)
	}
	return r, err
}

func (l Local) fingerprint(ctx context.Context, path string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, l.FFmpeg, "-hide_banner", "-v", "error", "-nostdin",
		"-t", strconv.Itoa(fingerprintMs/1000), "-i", path, "-map", "0:a:0", "-vn",
		"-ac", "1", "-ar", "11025", "-f", "chromaprint", "-fp_format", "raw", "-")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		msg := firstLine(errb.String())
		if strings.Contains(msg, "chromaprint") || strings.Contains(msg, "Unknown output format") {
			return nil, fmt.Errorf("this FFmpeg has no Chromaprint: run an image built with --enable-chromaprint (ADR 0051)")
		}
		return nil, fmt.Errorf("fingerprint %s: %s", path, msg)
	}
	if out.Len() < 4*MinFingerprintItems {
		return nil, fmt.Errorf("fingerprint %s: the audio is too short", path)
	}
	return out.Bytes(), nil
}

// MinFingerprintItems is the shortest fingerprint worth keeping: about 30 seconds.
const MinFingerprintItems = 240

func (l Local) credits(ctx context.Context, req Request) (*int64, error) {
	from := CreditsWindow(req.DurationMs)
	cmd := exec.CommandContext(ctx, l.FFmpeg, "-hide_banner", "-nostdin", "-nostats",
		"-ss", strconv.FormatFloat(float64(from)/1000, 'f', 3, 64), "-i", req.Path,
		"-map", "0:v:0", "-map", "0:a:0?",
		"-vf", "fps=2,scale=320:-2,blackdetect=d=0.5:pix_th=0.10",
		"-af", "silencedetect=n=-50dB:d=0.5", "-f", "null", "-")
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("credits %s: %s", req.Path, firstLine(lastLines(errb.String())))
	}
	at, ok := CreditsStart(ParseDetected(&errb, from), req.DurationMs)
	if !ok {
		return nil, nil
	}
	return &at, nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// lastLines keeps the end of FFmpeg's log, where the error is.
func lastLines(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}
