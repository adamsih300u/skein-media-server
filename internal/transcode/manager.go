package transcode

import (
	"context"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/readahead"
)

// Command builds the process for an argument list. Production uses ffmpeg;
// tests substitute a stand-in.
type Command func(ctx context.Context, args []string) *exec.Cmd

// FFmpeg runs the named ffmpeg binary.
func FFmpeg(bin string) Command {
	return func(ctx context.Context, args []string) *exec.Cmd {
		return exec.CommandContext(ctx, bin, args...)
	}
}

// expireAfter is how long a parked session can still be resumed.
const expireAfter = 6 * time.Hour

// Manager owns the sessions of one pod. Segments live under Root, which in
// the container is a size-capped tmpfs.
type Manager struct {
	Root    string
	Command Command
	Origin  Origin        // reads where a run's first piece starts
	Probe   string        // ffprobe binary, for files without a keyframe index
	IdleMax time.Duration // a session unused this long stops ffmpeg and frees disk
	// Refresh, if set, reloads settings before a session is planned.
	Refresh func(context.Context)
	// ReadAhead sizes how far sources are read ahead of ffmpeg.
	ReadAhead readahead.Options
	// Decode says how this machine decodes a video in hardware (ADR 0052,
	// 0095). Nil means the CPU decodes.
	Decode hwenc.DecodeFunc
	// Audio converts music tracks on the fly; it shares Command.
	Audio *AudioServer

	ctx      context.Context
	mu       sync.Mutex
	sessions map[string]*Session
	subSlots chan struct{} // bounds concurrent subtitle extractions
	enc      chosen        // H.264 encoder for new sessions
	budget   *budget       // limits, shared between sessions
}

// UseEncoder sets the H.264 encoder new sessions use. Names without
// argument support are ignored, so the software encoder stays in force.
func (m *Manager) UseEncoder(name string) bool {
	if !Supported(name) {
		return false
	}
	m.enc.set(name)
	return true
}

// Encoder is the H.264 encoder new sessions use.
func (m *Manager) Encoder() string { return m.enc.get() }

// NewManager starts the idle reaper; it and every session end with ctx.
func NewManager(ctx context.Context, root string, command Command, idleMax time.Duration) *Manager {
	m := &Manager{Root: root, Command: command, Origin: FFprobe("ffprobe"), Probe: "ffprobe", budget: newBudget(root), ReadAhead: readahead.Default,
		Audio: NewAudioServer(command), IdleMax: idleMax, ctx: ctx, sessions: map[string]*Session{}, subSlots: make(chan struct{}, subtitleSlots)}
	go m.reap()
	return m
}

// Get returns a live session.
func (m *Manager) Get(id string) (*Session, bool) {
	m.mu.Lock()
	s, ok := m.sessions[id]
	m.mu.Unlock()
	if ok { // outside m.mu: a session may be busy starting ffmpeg
		s.Touch()
	}
	return s, ok
}

func (m *Manager) add(s *Session) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.ID] = s
}

func (m *Manager) reap() {
	tick := time.NewTicker(m.IdleMax / 4)
	defer tick.Stop()
	for {
		select {
		case <-m.ctx.Done():
			m.closeAll()
			return
		case <-tick.C:
			m.reapIdle()
		}
	}
}

func (m *Manager) reapIdle() {
	m.mu.Lock()
	var idle, dead []*Session
	for id, s := range m.sessions {
		switch quiet := s.Idle(); {
		case quiet > max(expireAfter, m.IdleMax):
			dead = append(dead, s)
			delete(m.sessions, id)
		case quiet > m.IdleMax:
			idle = append(idle, s)
		}
	}
	m.mu.Unlock()
	for _, s := range idle {
		s.Park()
	}
	for _, s := range dead {
		s.Close()
	}
}

func (m *Manager) closeAll() {
	m.mu.Lock()
	all := m.sessions
	m.sessions = map[string]*Session{}
	m.mu.Unlock()
	for _, s := range all {
		s.Close()
	}
}

// Active is how many sessions this pod is converting now. Parked sessions
// stay resumable but do not count: they hold no ffmpeg and no disk.
func (m *Manager) Active() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, s := range m.sessions {
		if s.Live() {
			n++
		}
	}
	return n
}

// Engine plans HLS sessions and serves their files, on this pod or on a
// worker (ADR 0042). Manager is the local one.
type Engine interface {
	Begin(ctx context.Context, o Owner, src Source, plan playback.Plan, startSec float64) (string, error)
	Serve(w http.ResponseWriter, r *http.Request, o Owner, id, name string)
}
