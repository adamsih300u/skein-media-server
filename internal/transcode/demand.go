package transcode

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strconv"
	"time"
)

// reach is how many segments beyond the one being made a request will wait
// for before ffmpeg is restarted at it instead.
const reach = 4

const poll = 50 * time.Millisecond

var (
	errSuperseded = errors.New("transcode: the player moved elsewhere")
	errClosed     = errors.New("transcode: session closed")
)

// Wait makes the named file available and returns its path, starting or
// moving ffmpeg as needed.
func (s *Session) Wait(ctx context.Context, name string) (string, error) {
	path, err := s.Path(name)
	if err != nil || name == Playlist {
		return path, err
	}
	n, isSegment := segmentIndex(name)
	if isSegment && n >= s.plan.count() {
		return "", fs.ErrNotExist
	}
	s.mu.Lock()
	s.last = time.Now()
	if isSegment {
		s.playhead = n
		s.waiting[n]++
	} else {
		n = s.playhead
	}
	s.mu.Unlock()
	if isSegment {
		defer s.leave(n)
	}

	tick := time.NewTicker(poll)
	defer tick.Stop()
	for {
		ready, err := s.demand(n, isSegment)
		if err != nil {
			return "", err
		}
		if ready {
			return path, nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-tick.C:
		}
	}
}

func (s *Session) leave(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.waiting[n]--; s.waiting[n] <= 0 {
		delete(s.waiting, n)
	}
	s.last = time.Now()
}

// demand reports whether segment n (or the init segment) is ready, and
// otherwise makes sure a run is going to produce it.
func (s *Session) demand(n int, isSegment bool) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false, errClosed
	}
	// Read before step, so a run that ends meanwhile is not taken as drained.
	exited := s.run != nil && s.run.exited()
	s.step()
	if !isSegment {
		n = s.playhead
	}
	if _, ok := s.have[n]; (isSegment && ok) || (!isSegment && s.hasInit) {
		return true, nil
	}
	r := s.run
	if r != nil && exited && r.err != nil && s.dropDecode() {
		return false, s.restart(n)
	}
	if r != nil && exited && r.err != nil {
		s.run = nil
		r.stop()
		return false, r.err
	}
	covered := r != nil && (!isSegment || (n >= r.next && n <= r.next+reach))
	if covered && !exited {
		return false, nil
	}
	if covered {
		return false, s.endedShort(r, n)
	}
	if abs(n-s.playhead) > reach {
		return false, errSuperseded
	}
	// Start at the earliest segment still wanted near the playhead.
	from := n
	for k := range s.waiting {
		if _, ok := s.have[k]; !ok && k < from && s.playhead-k <= reach {
			from = k
		}
	}
	return false, s.restart(from)
}

func (s *Session) restart(from int) error {
	if s.run != nil {
		s.run.stop()
		s.run = nil
	}
	s.runs++
	j := s.job
	j.Dir = filepath.Join(s.Dir, "run"+strconv.Itoa(s.runs))
	j.StartSec = s.plan.start(from)
	r, err := startRun(s.ctx, j, from, s.command, s.ahead)
	if err != nil {
		return err
	}
	s.run = r
	slog.Debug("transcode run", "session", s.ID, "segment", from, "start", j.StartSec)
	go s.watch(r)
	return nil
}

// watch keeps assembling and pacing while r is the current run, including
// when no request is waiting.
func (s *Session) watch(r *run) {
	tick := time.NewTicker(2 * poll)
	defer tick.Stop()
	for range tick.C {
		s.mu.Lock()
		done := s.run != r || r.exited()
		if s.run == r {
			s.step() // after the check, so the last pieces are taken in
		}
		s.mu.Unlock()
		if done {
			return
		}
	}
}

func abs(n int) int { return max(n, -n) }
