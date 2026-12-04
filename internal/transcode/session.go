package transcode

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync/atomic"
	"time"
)

// ErrBadName is returned for a file name a session doesn't serve.
var ErrBadName = errors.New("transcode: not a session file")

var fileName = regexp.MustCompile(`^(index\.m3u8|init\.mp4|seg\d{5}\.m4s)$`)

// Session is one running ffmpeg and the directory it writes into.
type Session struct {
	ID    string
	Owner string // who planned it, and for which item: only they may fetch from it
	Item  string
	Dir   string
	cmd   *exec.Cmd
	stop  context.CancelFunc
	done  chan struct{}
	err   error
	last  atomic.Int64 // unix nanos of the last request
}

// start launches ffmpeg for job, supervised: the process dies with its
// context, and done closes when it has exited.
func start(parent context.Context, id string, j Job, command Command) (*Session, error) {
	args, err := Args(j)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(j.Dir, 0o750); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	cmd := command(ctx, args)
	s := &Session{ID: id, Dir: j.Dir, cmd: cmd, stop: cancel, done: make(chan struct{})}
	s.Touch()
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("transcode: start ffmpeg: %w", err)
	}
	go func() {
		s.err = cmd.Wait()
		close(s.done)
	}()
	return s, nil
}

// Touch records activity, which keeps the session alive.
func (s *Session) Touch() { s.last.Store(time.Now().UnixNano()) }

// Idle is how long since the last request.
func (s *Session) Idle() time.Duration {
	return time.Since(time.Unix(0, s.last.Load()))
}

// Path is the on-disk path of a file in the session, for a validated name.
func (s *Session) Path(name string) (string, error) {
	if !fileName.MatchString(name) {
		return "", ErrBadName
	}
	return filepath.Join(s.Dir, name), nil
}

// Ready waits until the playlist exists, ffmpeg exits, or ctx ends.
func (s *Session) Ready(ctx context.Context) error {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		if _, err := os.Stat(filepath.Join(s.Dir, Playlist)); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.done:
			if s.err != nil {
				return fmt.Errorf("transcode: ffmpeg exited: %w", s.err)
			}
			return nil
		case <-tick.C:
		}
	}
}

// Close stops ffmpeg, waits for it, and removes the scratch directory.
func (s *Session) Close() {
	s.stop()
	<-s.done
	_ = os.RemoveAll(s.Dir)
}
