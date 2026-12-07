package transcode

import "testing"

func TestStreamsShareTheScratchSpace(t *testing.T) {
	b := newBudget(t.TempDir())
	b.set(Limits{Bytes: 600, Shared: 900})
	one, two, three := &Session{}, &Session{}, &Session{}
	if got := b.share(one).Bytes; got != 600 {
		t.Errorf("alone: %d, want the per-stream cap 600", got)
	}
	b.share(two)
	if got := b.share(three).Bytes; got != 300 {
		t.Errorf("three streams: %d, want 300 each", got)
	}
	b.release(two)
	b.release(three)
	if got := b.share(one).Bytes; got != 600 {
		t.Errorf("after the others stop: %d, want 600", got)
	}
}

func TestSharedLimitNeverExceedsTheFilesystem(t *testing.T) {
	b := newBudget(t.TempDir())
	b.set(Limits{Bytes: 1, Shared: 1 << 62})
	size, shared := b.scratch()
	if size <= 0 || shared > size {
		t.Errorf("size %d, shared %d", size, shared)
	}
}
