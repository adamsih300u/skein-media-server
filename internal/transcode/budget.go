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

// share counts s as using scratch and returns its limits: its own byte cap,
// or an equal part of the shared space when that is smaller.
func (b *budget) share(s *Session) Limits {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.holders[s] = struct{}{}
	l := b.limits
	if _, shared := b.scratch(); shared > 0 {
		l.Bytes = min(l.Bytes, shared/int64(len(b.holders)))
	}
	return l
}

func (b *budget) release(s *Session) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.holders, s)
}

// scratch is the size of the filesystem under root and how much of it the
// sessions may use together. A tenth is left free for pieces in flight and
// subtitles. Zero means unknown, or no shared bound. The caller holds b.mu.
func (b *budget) scratch() (size, shared int64) {
	var st syscall.Statfs_t
	if syscall.Statfs(b.root, &st) == nil {
		size = int64(st.Blocks) * int64(st.Bsize)
	}
	shared = size / 10 * 9
	if want := b.limits.Shared; want > 0 && (shared == 0 || want < shared) {
		shared = want
	}
	return size, shared
}

// Limits are the limits in force.
func (m *Manager) Limits() Limits { return m.budget.get() }

// SetLimits changes the limits, for running sessions too.
func (m *Manager) SetLimits(l Limits) { m.budget.set(l) }

// Scratch is the scratch filesystem's size and the part sessions share.
func (m *Manager) Scratch() (size, shared int64) {
	m.budget.mu.Lock()
	defer m.budget.mu.Unlock()
	return m.budget.scratch()
}
