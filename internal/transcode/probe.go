package transcode

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Origin reports the time at which a piece starts on its own clock, given the
// init segment and the piece. An MPEG-TS piece has no init segment: init is
// empty.
type Origin func(ctx context.Context, init, piece string, video bool) (float64, error)

// FFprobe reads a piece's start time with the named ffprobe binary.
func FFprobe(bin string) Origin {
	return func(ctx context.Context, init, piece string, video bool) (float64, error) {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		var parts []io.Reader
		for _, path := range []string{init, piece} {
			if path == "" {
				continue
			}
			f, err := os.Open(path)
			if err != nil {
				return 0, err
			}
			defer f.Close()
			parts = append(parts, f)
		}
		stream := "a:0"
		if video {
			stream = "v:0"
		}
		cmd := exec.CommandContext(ctx, bin, "-v", "error", "-select_streams", stream,
			"-show_entries", "stream=start_time", "-of", "csv=p=0", "pipe:0")
		cmd.Stdin = io.MultiReader(parts...)
		out, err := cmd.Output()
		if err != nil {
			return 0, fmt.Errorf("transcode: ffprobe piece: %w", err)
		}
		first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		return strconv.ParseFloat(strings.Trim(first, ", \r"), 64)
	}
}
