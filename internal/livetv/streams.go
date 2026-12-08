package livetv

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/transcode"
)

// Why a channel could not be tuned.
var (
	ErrBusy     = errors.New("every tuner is in use")
	ErrNoSignal = errors.New("the channel sent nothing to play")
)

const (
	startWait  = 25 * time.Second
	viewerIdle = 45 * time.Second // a player fetches every few seconds
	reapEvery  = 5 * time.Second
)

// Tune is a request to watch a channel.
type Tune struct {
	Channel, Feed, User uuid.UUID
	URL, VideoCodec     string
	Tuners              int   // streams the feed allows at once, 0 for no limit
	MaxBitRate          int64 // the viewer's limit, 0 for none
	Until               time.Time
}

// Viewer is one person's hold on a running channel.
type Viewer struct {
	ID            string
	User, Channel uuid.UUID
	// Until is when the programme they tuned in to ends; a spent viewing
	// budget is enforced from then.
	Until time.Time

	stream  *stream
	last    time.Time
	counted time.Time // when viewing time was last recorded
}

// Streams runs the live channels of this process. Viewers of the same
// channel at the same quality share one FFmpeg and one tuner.
type Streams struct {
	root    string
	command transcode.Command
	encoder func() string

	mu      sync.Mutex
	running map[streamKey]*stream
	viewers map[string]*Viewer
}

// NewStreams writes segments under root; everything stops with ctx.
func NewStreams(ctx context.Context, root string, command transcode.Command, encoder func() string) *Streams {
	s := &Streams{root: root, command: command, encoder: encoder,
		running: map[streamKey]*stream{}, viewers: map[string]*Viewer{}}
	_ = os.RemoveAll(root) // leftovers of an earlier run
	go s.reap(ctx)
	return s
}

// Watch joins or starts the channel and returns once it is playable.
func (s *Streams) Watch(ctx context.Context, t Tune) (string, error) {
	v, err := s.join(t)
	if err != nil {
		return "", err
	}
	if err := v.stream.ready(ctx, startWait); err != nil {
		s.Stop(v.ID, t.User)
		return "", err
	}
	s.touch(v)
	return v.ID, nil
}

func (s *Streams) join(t Tune) (*Viewer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := streamKey{channel: t.Channel, maxBitRate: t.MaxBitRate}
	st := s.running[key]
	if st != nil && st.exited() {
		s.drop(key)
		st = nil
	}
	if st == nil {
		if t.Tuners > 0 && s.inUse(t.Feed) >= t.Tuners {
			return nil, ErrBusy
		}
		job := transcode.LiveJob{Input: t.URL, VideoCodec: t.VideoCodec, MaxBitRate: t.MaxBitRate,
			Dir: filepath.Join(s.root, token()), Encoder: s.encoder()}
		var err error
		if st, err = startStream(t.Feed, job, s.command); err != nil {
			return nil, err
		}
		s.running[key] = st
	}
	v := &Viewer{ID: token(), User: t.User, Channel: t.Channel, Until: t.Until, stream: st, last: time.Now()}
	s.viewers[v.ID] = v
	return v, nil
}

func (s *Streams) inUse(feed uuid.UUID) (n int) {
	for _, st := range s.running {
		if st.feed == feed && !st.exited() {
			n++
		}
	}
	return n
}

// File is the path of a stream file for one of the user's viewers, with
// whether the viewing time since the last count is due to be recorded.
func (s *Streams) File(id string, user uuid.UUID, name string) (path string, v Viewer, count bool, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	held := s.viewers[id]
	if held == nil || held.User != user || !liveFile.MatchString(name) {
		return "", Viewer{}, false, false
	}
	held.last = time.Now()
	if name != transcode.Playlist && time.Since(held.counted) >= 10*time.Second {
		held.counted, count = time.Now(), true
	}
	return filepath.Join(held.stream.dir, name), *held, count, true
}

// Stop releases a viewer; the channel stops when nobody is left on it.
func (s *Streams) Stop(id string, user uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v := s.viewers[id]; v != nil && v.User == user {
		delete(s.viewers, id)
		s.prune()
	}
}

func (s *Streams) touch(v *Viewer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v.last = time.Now()
}

// prune stops streams without viewers. The caller holds the lock.
func (s *Streams) prune() {
	watched := map[*stream]bool{}
	for _, v := range s.viewers {
		watched[v.stream] = true
	}
	for key, st := range s.running {
		if !watched[st] {
			s.drop(key)
		}
	}
}

func (s *Streams) drop(key streamKey) {
	if st := s.running[key]; st != nil {
		delete(s.running, key)
		st.stop()
	}
}

func (s *Streams) reap(ctx context.Context) {
	tick := time.NewTicker(reapEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			s.mu.Lock()
			clear(s.viewers)
			s.prune()
			s.mu.Unlock()
			return
		case <-tick.C:
			s.mu.Lock()
			for id, v := range s.viewers {
				if time.Since(v.last) > viewerIdle {
					delete(s.viewers, id)
				}
			}
			s.prune()
			s.mu.Unlock()
		}
	}
}

func token() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
