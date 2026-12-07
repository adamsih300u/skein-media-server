package readahead

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// drain takes everything on offer and returns the span it covered.
func drain(c *cursor) (from, to int64) {
	from, to = -1, -1
	for c.next < c.limit {
		off, n, _ := c.claim()
		if from < 0 {
			from = off
		}
		to = off + n
	}
	return from, to
}

func TestCursorStaysAWindowAhead(t *testing.T) {
	c := newCursor(1000, Options{Chunk: 10, Window: 30})
	for _, step := range []struct {
		name         string
		at, from, to int64 // -1 when nothing is read
	}{
		{"start", 0, 0, 30},
		{"consumer reads on", 10, 30, 40},
		{"consumer paused", 10, -1, -1},
		{"jump ahead", 500, 500, 530},
		{"jump back", 100, 100, 130},
		{"end of file", 990, 990, 1000},
	} {
		c.move(step.at)
		if from, to := drain(c); from != step.from || to != step.to {
			t.Errorf("%s: read %d to %d, want %d to %d", step.name, from, to, step.from, step.to)
		}
	}
}

func TestCloseReleasesReaders(t *testing.T) {
	c := newCursor(100, Default)
	done := make(chan bool)
	go func() {
		_, _, ok := c.claim()
		done <- ok
	}()
	c.close()
	if <-done {
		t.Error("a closed cursor handed out work")
	}
}

func TestProcessFindsTheReadPosition(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs /proc")
	}
	path := filepath.Join(t.TempDir(), "film")
	if err := os.WriteFile(path, make([]byte, 4096), 0o600); err != nil {
		t.Fatal(err)
	}
	pos := Process(os.Getpid(), path)
	if _, ok := pos(); ok {
		t.Error("reported a position with the file closed")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Seek(1234, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if at, ok := pos(); !ok || at != 1234 {
		t.Errorf("position %d %v, want 1234", at, ok)
	}
}
