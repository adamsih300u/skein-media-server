package convert

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// encode runs FFmpeg with args and reports progress as a fraction of
// durationMs. It returns the first line of FFmpeg's error on failure.
func encode(ctx context.Context, bin string, args []string, durationMs int64, progress func(float64)) error {
	return encodeWatched(ctx, bin, args, durationMs, progress, nil)
}

// encodeWatched is encode that also reports FFmpeg's speed, in times real
// time, each time FFmpeg prints it.
func encodeWatched(ctx context.Context, bin string, args []string, durationMs int64, progress, speed func(float64)) error {
	full := append([]string{"-progress", "pipe:1", "-nostats", "-v", "error"}, args...)
	cmd := exec.CommandContext(ctx, bin, full...)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start FFmpeg: %w", err)
	}
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		line := sc.Text()
		if v, ok := strings.CutPrefix(line, "speed="); ok && speed != nil {
			if x, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(v), "x"), 64); err == nil && x > 0 {
				speed(x)
			}
			continue
		}
		us, ok := strings.CutPrefix(line, "out_time_us=")
		if !ok || progress == nil || durationMs <= 0 {
			continue
		}
		if n, err := strconv.ParseInt(us, 10, 64); err == nil && n > 0 {
			progress(min(float64(n)/1000/float64(durationMs), 1))
		}
	}
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		line, _, _ := strings.Cut(strings.TrimSpace(errb.String()), "\n")
		return suspect{fmt.Errorf("FFmpeg failed: %s", line)}
	}
	return nil
}
