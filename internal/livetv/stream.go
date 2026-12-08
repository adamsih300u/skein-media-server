package livetv

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/transcode"
)

var liveFile = regexp.MustCompile(`^(index\.m3u8|seg\d{1,9}\.ts)$`)

type streamKey struct {
	channel    uuid.UUID
	maxBitRate int64
}

// stream is one FFmpeg reading one channel.
type stream struct {
	feed   uuid.UUID
	dir    string
	cmd    *exec.Cmd
	cancel context.CancelFunc
	done   chan struct{}
}

// tail keeps the end of FFmpeg's complaints.
type tail struct{ b bytes.Buffer }

func (t *tail) Write(p []byte) (int, error) {
	t.b.Write(p)
	if extra := t.b.Len() - 2000; extra > 0 {
		t.b.Next(extra)
	}
	return len(p), nil
}

func startStream(feed uuid.UUID, job transcode.LiveJob, command transcode.Command) (*stream, error) {
	if err := os.MkdirAll(job.Dir, 0o750); err != nil {
		return nil, err
	}
	// Not the request's context: the stream outlives the viewer who began it.
	ctx, cancel := context.WithCancel(context.Background())
	st := &stream{feed: feed, dir: job.Dir, cmd: command(ctx, transcode.LiveArgs(job)), cancel: cancel, done: make(chan struct{})}
	errs := &tail{}
	st.cmd.Stderr = errs
	if err := st.cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("livetv: start ffmpeg: %w", err)
	}
	go func() {
		err := st.cmd.Wait()
		if ctx.Err() == nil {
			// The address may hold a password, so it never reaches the log.
			slog.Warn("live tv: stream ended", "err", err, "ffmpeg", strings.ReplaceAll(errs.b.String(), job.Input, "<channel>"))
		}
		close(st.done)
	}()
	return st, nil
}

func (st *stream) exited() bool {
	select {
	case <-st.done:
		return true
	default:
		return false
	}
}

// ready waits for two segments, enough for a player to start smoothly.
func (st *stream) ready(ctx context.Context, wait time.Duration) error {
	deadline := time.After(wait)
	for {
		list, err := os.ReadFile(filepath.Join(st.dir, transcode.Playlist))
		if err == nil && bytes.Count(list, []byte("#EXTINF")) >= 2 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline:
			return ErrNoSignal
		case <-st.done:
			return ErrNoSignal
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func (st *stream) stop() {
	st.cancel()
	<-st.done
	_ = os.RemoveAll(st.dir)
}
