package hwenc

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// Status is what we know about one encoder on this machine.
type Status string

const (
	Ready    Status = "ready"    // a test encode worked
	Failed   Status = "failed"   // compiled in, but a test encode failed
	Untested Status = "untested" // compiled in; needs device setup to test
	Builtin  Status = "builtin"  // software: always usable
)

// Runner runs ffmpeg with args and returns its combined output.
type Runner func(ctx context.Context, args ...string) (string, error)

// FFmpeg runs the named ffmpeg binary.
func FFmpeg(bin string) Runner {
	return func(ctx context.Context, args ...string) (string, error) {
		out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
		return string(out), err
	}
}

// Result is one encoder with its status and, on failure, ffmpeg's last line.
type Result struct {
	Encoder
	Status Status
	Detail string
}

// probeable families take plain system-memory frames, so one generic test
// encode is a fair check. VAAPI, QSV and Vulkan need device-bound frames and
// are left untested rather than reported as broken.
var probeable = map[Family]bool{Rockchip: true, NVENC: true, AMF: true, V4L2: true}

const probeTimeout = 15 * time.Second

// Check decides one encoder's status, running a one-frame test encode for
// the families that can be tested that way.
func Check(ctx context.Context, run Runner, e Encoder) Result {
	switch {
	case !e.Hardware():
		return Result{Encoder: e, Status: Builtin}
	case !probeable[e.Family]:
		return Result{Encoder: e, Status: Untested}
	}
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	out, err := run(ctx, "-hide_banner", "-v", "error",
		"-f", "lavfi", "-i", "color=c=black:s=256x144:d=0.1,format=yuv420p",
		"-frames:v", "1", "-c:v", e.Name, "-f", "null", "-")
	if err != nil {
		return Result{Encoder: e, Status: Failed, Detail: lastLine(out, err)}
	}
	return Result{Encoder: e, Status: Ready}
}

func lastLine(out string, err error) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		return last
	}
	return err.Error()
}
