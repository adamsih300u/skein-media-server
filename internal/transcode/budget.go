package transcode

import (
	"sync"
	"syscall"
)

// budget holds the limits and divides the scratch space between the sessions
// using it. It has its own lock because sessions call it while holding theirs.
type budget struct {
	root string

	mu      sync.Mutex
	limits  Limits
	holders map[*Session]struct{}
}

func newBudget(root string) *budget {
	return &budget{root: root, limits: DefaultLimits, holders: map[*Session]struct{}{}}
}

func (b *budget) set(l Limits) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.limits = l
}

func (b *budget) get() Limits {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.limits
}

// share counts s as using scratch and returns its limits, with an equal part
// of the usable space as its byte cap.
func (b *budget) share(s *Session) Limits {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.holders[s] = struct{}{}
	l := b.limits
	if usable := b.size() / 10 * 9; usable > 0 {
		// A tenth stays free for pieces in flight and subtitles.
		l.Bytes = usable / int64(len(b.holders))
	}
	return l
}

func (b *budget) release(s *Session) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.holders, s)
}

// size is that of the filesystem under root, or zero when unknown.
func (b *budget) size() int64 {
	var st syscall.Statfs_t
	if syscall.Statfs(b.root, &st) != nil {
		return 0
	}
	return int64(st.Blocks) * int64(st.Bsize)
}

// Limits are the limits in force.
func (m *Manager) Limits() Limits { return m.budget.get() }

// SetLimits changes the limits, for running sessions too.
func (m *Manager) SetLimits(l Limits) { m.budget.set(l) }

// ScratchSize is the size of the scratch filesystem, or zero when unknown.
func (m *Manager) ScratchSize() int64 { return m.budget.size() }
