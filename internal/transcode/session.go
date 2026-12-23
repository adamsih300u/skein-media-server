package transcode

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/adamsih300u/skein/internal/readahead"
)

// ErrBadName is returned for a file name a session doesn't serve.
var ErrBadName = errors.New("transcode: not a session file")

var fileName = regexp.MustCompile(`^(index\.m3u8|init\.mp4|seg\d{5}\.(m4s|ts))$`)

// Session is one playback: its planned segments, those on disk, and the
// ffmpeg run (if any) that is making more.
type Session struct {
	ID    string
	Owner string // who planned it, and for which item: only they may fetch from it
	Item  string
	Dir   string

	job     Job // template for runs
	plan    layout
	limits  Limits // this session's share, refreshed each step
	budget  *budget
	command Command
	origin  Origin
	ahead   readahead.Options
	ctx     context.Context

	mu       sync.Mutex
	run      *run
	runs     int
	have     map[int]int64 // assembled segments and their sizes
	waiting  map[int]int   // segments with requests waiting on them
	retried  map[int]bool  // segments given a second run after ffmpeg ended short of them
	playhead int           // last segment asked for
	hasInit  bool
	closed   bool
	parked   bool // ffmpeg stopped and segments freed; the plan stays for a resume
	last     time.Time
}

func newSession(ctx context.Context, id, dir string, j Job, plan layout, m *Manager) (*Session, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, Playlist), []byte(plan.playlist(j.Plan)), 0o640); err != nil {
		return nil, err
	}
	return &Session{
		ID: id, Dir: dir, job: j, plan: plan, limits: m.budget.get(), budget: m.budget, command: m.Command, origin: m.Origin, ahead: m.ReadAhead, ctx: ctx,
		have: map[int]int64{}, waiting: map[int]int{}, retried: map[int]bool{}, playhead: plan.at(j.StartSec), last: time.Now(),
	}, nil
}

// Touch records activity, which keeps the session alive.
func (s *Session) Touch() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last = time.Now()
	s.parked = false
}

// Live reports whether the session holds a conversion: it is neither parked
// nor closed. A parked session costs no CPU and does not count as load.
func (s *Session) Live() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.parked && !s.closed
}

// Idle is how long since the last request.
func (s *Session) Idle() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Since(s.last)
}

// Path is the on-disk path of a file in the session, for a validated name.
func (s *Session) Path(name string) (string, error) {
	if !fileName.MatchString(name) {
		return "", ErrBadName
	}
	return filepath.Join(s.Dir, name), nil
}

// segmentIndex is the segment a name refers to.
func segmentIndex(name string) (int, bool) {
	if !fileName.MatchString(name) || name == Playlist || name == InitFile {
		return 0, false
	}
	n, err := strconv.Atoi(name[3:8])
	return n, err == nil
}

// Park stops ffmpeg and frees the segments. The plan stays, so a later
// request (a long pause) starts again where it asks.
func (s *Session) Park() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.park()
}

func (s *Session) park() {
	s.parked = true
	if s.run != nil {
		s.run.stop()
		s.run = nil
	}
	for i := range s.have {
		s.drop(i)
	}
	s.budget.release(s)
}

func (s *Session) drop(i int) {
	_ = os.Remove(filepath.Join(s.Dir, segmentName(i, s.job.Plan)))
	delete(s.have, i)
}

// Close stops ffmpeg and removes the scratch directory.
func (s *Session) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.park()
	_ = os.RemoveAll(s.Dir)
}
