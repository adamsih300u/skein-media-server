package transcode

import (
	"context"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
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

// Manager owns the sessions of one pod. Segments live under Root, which in
// the container is a size-capped tmpfs.
type Manager struct {
	Root    string
	Command Command
	IdleMax time.Duration // a session unused this long is stopped and removed
	// Audio converts music tracks on the fly; it shares Command.
	Audio *AudioServer

	ctx      context.Context
	mu       sync.Mutex
	sessions map[string]*Session
	subSlots chan struct{} // bounds concurrent subtitle extractions
	enc      chosen        // H.264 encoder for new sessions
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
	m := &Manager{Root: root, Command: command, Audio: NewAudioServer(command), IdleMax: idleMax, ctx: ctx, sessions: map[string]*Session{}, subSlots: make(chan struct{}, subtitleSlots)}
	go m.reap()
	return m
}

// Open returns the live session for id, or starts one with job. Job.Dir is
// set here, so callers pass only what to run.
func (m *Manager) Open(id string, j Job) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[id]; ok && !s.finished() {
		s.Touch()
		return s, nil
	}
	j.Dir = filepath.Join(m.Root, id)
	s, err := start(m.ctx, id, j, m.Command)
	if err != nil {
		return nil, err
	}
	m.sessions[id] = s
	return s, nil
}

// Get returns a live session without starting one.
func (m *Manager) Get(id string) (*Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if ok {
		s.Touch()
	}
	return s, ok
}

func (s *Session) finished() bool {
	select {
	case <-s.done:
		return s.err != nil
	default:
		return false
	}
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
	var dead []*Session
	for id, s := range m.sessions {
		if s.Idle() > m.IdleMax || s.finished() {
			dead = append(dead, s)
			delete(m.sessions, id)
		}
	}
	m.mu.Unlock()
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
