// Package hear turns the speech in a video file into timed words (ADR 0049).
// The server and a worker share it, so both hear a file the same way.
//
// An Engine hears a file. Local reads the file, extracts its audio and sends
// it to a speech service on this machine. The cluster package adds an Engine
// that sends the work to a worker.
package hear

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/langfilter"
)

// ErrMoved means the engine stopped for a reason that is not the title's
// fault: the machine began a video, left the cluster, or none was free. The
// words heard so far are kept and the title waits for another turn.
var ErrMoved = errors.New("the speech engine is not available now; the title waits")

// Request is one file to hear.
type Request struct {
	Path       string `json:"path"`       // the file, as the server and its workers both see it
	AudioIndex int    `json:"audioIndex"` // stream index of the audio to hear
	Surround   bool   `json:"surround"`   // five or more channels: hear the centre channel only
	FromMs     int64  `json:"fromMs"`     // carry on from here; 0 hears the whole file
}

// Sink receives what an engine hears.
type Sink struct {
	// Start is called once, with the name of the machine that hears the file.
	Start func(node string)
	// Word is called with each word, timed from the start of the file.
	Word func(langfilter.Heard)
}

// Engine hears files.
type Engine interface {
	// Ready says whether Hear can start now.
	Ready(ctx context.Context) bool
	// Hear returns when the file is heard or the engine fails. ErrMoved says
	// the file was not at fault.
	Hear(ctx context.Context, req Request, sink Sink) error
}

// Presence is an Engine that can say whether an engine exists at all, busy or
// free. The admin sees a notice only when none does.
type Presence interface {
	Present(ctx context.Context) bool
}
