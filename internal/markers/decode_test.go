package markers

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/probe"
)

type stubProbe struct{}

func (stubProbe) Probe(context.Context, string) (probe.Result, error) {
	return probe.Result{Streams: media.Streams{{Type: media.Video, Codec: "av1"}}}, nil
}

// local logs each FFmpeg call to a file and fails the ones that hold fail.
func local(t *testing.T, fail string) (Local, func() []string) {
	t.Helper()
	dir := t.TempDir()
	bin, log := filepath.Join(dir, "ffmpeg"), filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \"$*\" >>" + log + "\ncase \"$*\" in *'" + fail + "'*) echo broken >&2; exit 1;; esac\nprintf '\\377\\330x\\377\\331'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	l := Local{FFmpeg: bin, Probe: stubProbe{}, Decode: func(_ context.Context, v media.Stream) []string {
		return []string{"-hwaccel", "hw-" + v.Codec}
	}}
	return l, func() []string {
		b, _ := os.ReadFile(log)
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
}

func TestVideoJobsDecodeInHardware(t *testing.T) {
	for _, op := range []Op{Trickplay, Credits} {
		l, calls := local(t, "no such flag")
		if _, err := l.Analyse(context.Background(), Request{Op: op, Path: "a.mkv", DurationMs: 60_000}); err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		c := calls()
		if len(c) != 1 || strings.Index(c[0], "-hwaccel hw-av1") < 0 || strings.Index(c[0], "-hwaccel") > strings.Index(c[0], " -i ") {
			t.Errorf("%s: %v", op, c)
		}
	}
}

func TestAFailedHardwareDecodeRunsAgainOnTheCPU(t *testing.T) {
	l, calls := local(t, "-hwaccel")
	rep, err := l.Analyse(context.Background(), Request{Op: Trickplay, Path: "a.mkv"})
	if err != nil || len(rep.Sheets) != 1 {
		t.Fatalf("%v, %d sheets", err, len(rep.Sheets))
	}
	if c := calls(); len(c) != 2 || strings.Contains(c[1], "-hwaccel") {
		t.Errorf("calls: %v", c)
	}
}
