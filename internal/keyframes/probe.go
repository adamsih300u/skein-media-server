package keyframes

import (
	"bufio"
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// scanLimit bounds the packet scan, which reads the whole file.
const scanLimit = 90 * time.Second

func fromPackets(ctx context.Context, path, ffprobe string) ([]float64, error) {
	ctx, cancel := context.WithTimeout(ctx, scanLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffprobe, "-v", "error", "-select_streams", "v:0",
		"-show_entries", "packet=pts_time,flags", "-of", "csv=p=0", path)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	var times []float64
	lines := bufio.NewScanner(out)
	for lines.Scan() {
		pts, flags, ok := strings.Cut(lines.Text(), ",")
		if !ok || !strings.HasPrefix(flags, "K") {
			continue
		}
		if t, err := strconv.ParseFloat(pts, 64); err == nil {
			times = append(times, t)
		}
	}
	if err := cmd.Wait(); err != nil {
		return nil, err
	}
	if len(times) == 0 {
		return nil, ErrNoIndex
	}
	return times, nil
}
