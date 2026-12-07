package transcode

import "testing"

func TestStreamsShareTheScratchSpace(t *testing.T) {
	b := newBudget(t.TempDir())
	usable := b.size() / 10 * 9
	one, two, three := &Session{}, &Session{}, &Session{}
	if got := b.share(one).Bytes; got != usable {
		t.Errorf("alone: %d, want all of %d", got, usable)
	}
	b.share(two)
	if got := b.share(three).Bytes; got != usable/3 {
		t.Errorf("three streams: %d, want %d each", got, usable/3)
	}
	b.release(two)
	b.release(three)
	if got := b.share(one).Bytes; got != usable {
		t.Errorf("after the others stop: %d, want %d", got, usable)
	}
}

func TestUnreadableScratchFallsBackToTheDefaultCap(t *testing.T) {
	b := newBudget(t.TempDir() + "/missing")
	if got := b.share(&Session{}).Bytes; got != DefaultLimits.Bytes {
		t.Errorf("%d, want %d", got, DefaultLimits.Bytes)
	}
}
