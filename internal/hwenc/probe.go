package hwenc

import (
	"context"
	"os"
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

// Result is one encoder with its status. On failure, Detail is ffmpeg's line
// that names the cause, without its memory address, and Reason is the short
// form of it.
type Result struct {
	Encoder
	Status Status
	Detail string
	Reason string
}

// VAAPIDevice is the render node VAAPI encodes use, in the probe and in
// transcode jobs.
const VAAPIDevice = "/dev/dri/renderD128"

// probeable families can be checked with one test encode. QSV and Vulkan need
// device setup the probe doesn't do, so they are left untested rather than
// reported as broken.
var probeable = map[Family]bool{Rockchip: true, NVENC: true, AMF: true, V4L2: true, VAAPI: true}

// hasDevice reports whether a device node exists; tests replace it.
var hasDevice = func(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// probeArgs is the test encode for e. VAAPI frames are uploaded to the GPU
// first; the other families take plain system-memory frames.
func probeArgs(e Encoder) []string {
	args := []string{"-hide_banner", "-v", "error"}
	src := "color=c=black:s=256x144:d=0.1,format=yuv420p"
	var vf []string
	if e.Family == VAAPI {
		args = append(args, "-vaapi_device", VAAPIDevice)
		src = "color=c=black:s=256x144:d=0.1,format=nv12"
		vf = []string{"-vf", "format=nv12,hwupload"}
	}
	args = append(args, "-f", "lavfi", "-i", src)
	args = append(args, vf...)
	return append(args, "-frames:v", "1", "-c:v", e.Name, "-f", "null", "-")
}

const probeTimeout = 15 * time.Second

// Check decides one encoder's status, running a one-frame test encode for
// the families that can be tested that way.
func Check(ctx context.Context, run Runner, e Encoder) Result {
	switch {
	case !e.Hardware():
		return Result{Encoder: e, Status: Builtin}
	case !probeable[e.Family]:
		return Result{Encoder: e, Status: Untested}
	case e.Family == VAAPI && !hasDevice(VAAPIDevice):
		return Result{Encoder: e, Status: Untested} // no GPU mounted here
	}
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	out, err := run(ctx, probeArgs(e)...)
	if err != nil {
		d := cleanDetail(lastLine(out, err))
		return Result{Encoder: e, Status: Failed, Detail: d, Reason: reasonFor(d)}
	}
	return Result{Encoder: e, Status: Ready}
}

// noise is ffmpeg's wrap-up lines. They follow the line that names the cause.
var noise = []string{"Nothing was written", "Task finished with error", "Terminating thread", "Error sending frames", "Could not open encoder", "Error while opening encoder"}

// lastLine returns the first line of ffmpeg's output that names the cause,
// skipping the wrap-up lines that follow it. It falls back to the last line,
// then to the error.
func lastLine(out string, err error) string {
	var last string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		last = l
		if !isNoise(l) {
			return l
		}
	}
	if last != "" {
		return last
	}
	return err.Error()
}

func isNoise(line string) bool {
	for _, n := range noise {
		if strings.Contains(line, n) {
			return true
		}
	}
	return false
}
