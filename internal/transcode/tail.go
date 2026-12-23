package transcode

import (
	"bytes"
	"strings"
)

// maxTail is how much of ffmpeg's error output is kept.
const maxTail = 2000

// Tail keeps the end of what ffmpeg writes to stderr. Read it only after the
// process has exited.
type Tail struct{ b bytes.Buffer }

func (t *Tail) Write(p []byte) (int, error) {
	t.b.Write(p)
	if extra := t.b.Len() - maxTail; extra > 0 {
		t.b.Next(extra)
	}
	return len(p), nil
}

func (t *Tail) String() string { return strings.TrimSpace(t.b.String()) }
