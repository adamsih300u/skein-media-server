package transcode

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/adamsih300u/skein/internal/readahead"
)

// run is one ffmpeg process, writing pieces from segment next onwards.
type run struct {
	dir    string
	cmd    *exec.Cmd
	cancel context.CancelFunc
	done   chan struct{}
	err    error // valid once done is closed
	errs   *Tail // what ffmpeg said, valid once done is closed

	next   int      // first planned segment not yet assembled
	clock  float64  // source time at which the next unread piece starts
	read   int      // pieces taken from ffmpeg's playlist
	held   []string // pieces belonging to segment next
	paused bool
}

// piece is one entry of ffmpeg's own playlist.
type piece struct {
	path    string
	seconds float64
}

// startRun starts ffmpeg, and reads its source ahead of it on this machine
// for as long as it runs.
func startRun(parent context.Context, j Job, next int, command Command, ahead readahead.Options) (*run, error) {
	args, err := Args(j)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(j.Dir, 0o750); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	r := &run{dir: j.Dir, cmd: command(ctx, args), cancel: cancel, done: make(chan struct{}), errs: &Tail{}, next: next, clock: -1}
	r.cmd.Stderr = r.errs
	if err := r.cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("transcode: start ffmpeg: %w", err)
	}
	reading, stopReading := context.WithCancel(ctx)
	go readahead.Follow(reading, j.Input, readahead.Process(r.cmd.Process.Pid, j.Input), ahead)
	go func() {
		r.err = r.cmd.Wait()
		stopReading()
		if r.err != nil && ctx.Err() == nil {
			slog.Warn("transcode: ffmpeg failed", "file", j.Input, "start", j.StartSec, "err", r.err, "ffmpeg", r.errs.String())
		}
		close(r.done)
	}()
	return r, nil
}

func (r *run) exited() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}

// pause suspends or continues ffmpeg.
func (r *run) pause(on bool) {
	if r.paused == on || r.exited() {
		return
	}
	sig := syscall.SIGCONT
	if on {
		sig = syscall.SIGSTOP
	}
	if r.cmd.Process.Signal(sig) == nil {
		r.paused = on
	}
}

// stop kills ffmpeg (suspended or not) and removes its pieces.
func (r *run) stop() {
	r.cancel()
	<-r.done
	_ = os.RemoveAll(r.dir)
}

// pieces returns the pieces finished since the last call.
func (r *run) pieces() []piece {
	f, err := os.Open(filepath.Join(r.dir, Playlist))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []piece
	seen, seconds := 0, 0.0
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		line := lines.Text()
		if v, ok := strings.CutPrefix(line, "#EXTINF:"); ok {
			seconds, _ = strconv.ParseFloat(strings.TrimSuffix(v, ","), 64)
		} else if line != "" && !strings.HasPrefix(line, "#") {
			if seen >= r.read {
				out = append(out, piece{path: filepath.Join(r.dir, filepath.Base(line)), seconds: seconds})
			}
			seen++
		}
	}
	return out
}
