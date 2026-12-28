package transcode

import (
	"context"
	"os/exec"
	"testing"

	"github.com/adamsih300u/skein/internal/playback"
)

func TestHardwareDecodeComesBeforeTheInput(t *testing.T) {
	j := job(playback.Encode, playback.Copy, hevc, eac3)
	j.Decode = []string{"-hwaccel", "rkmpp"}
	args, _ := Args(j)
	hw, in := indexOf(args, "-hwaccel"), indexOf(args, "-i")
	if hw < 0 || hw > in || args[hw+1] != "rkmpp" {
		t.Errorf("-hwaccel must come before -i: %v", args)
	}
	if indexOf(args, "-hwaccel_output_format") >= 0 {
		t.Errorf("frames must return to system memory: %v", args)
	}
}

func TestNoHardwareDecodeByDefaultOrForCopiedVideo(t *testing.T) {
	if args, _ := Args(job(playback.Encode, playback.Copy, hevc, eac3)); indexOf(args, "-hwaccel") >= 0 {
		t.Errorf("software decode is the default: %v", args)
	}
	cp := job(playback.Copy, playback.Encode, h264, eac3)
	cp.Decode = []string{"-hwaccel", "rkmpp"}
	if args, _ := Args(cp); indexOf(args, "-hwaccel") >= 0 {
		t.Errorf("copied video is not decoded: %v", args)
	}
}

// A run that fails, or ends early, with hardware decode is made again without it.
func TestAFailedHardwareDecodeFallsBackToTheCPU(t *testing.T) {
	for _, bad := range []string{"exit 1", "exit 0"} {
		s, runs := shortSession(t, 0)
		s.job.Decode = []string{"-hwaccel", "rkmpp"}
		good := s.command
		s.command = func(ctx context.Context, args []string) *exec.Cmd {
			if indexOf(args, "-hwaccel") >= 0 {
				return exec.CommandContext(ctx, "sh", "-c", bad)
			}
			return good(ctx, args)
		}
		if err := waitFirst(t, s); err != nil {
			t.Errorf("%s: %v", bad, err)
		}
		if n := runs.Load(); n != 1 {
			t.Errorf("%s: %d CPU runs, want 1", bad, n)
		}
	}
}
