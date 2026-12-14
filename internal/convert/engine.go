package convert

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/media"
)

// ErrMoved means no machine could take the file now: a video began on the
// worker, or none was free. The file is not at fault and waits for a turn.
var ErrMoved = errors.New("no machine is free to convert the file; it waits")

// Request is one file to convert.
type Request struct {
	Path    string  `json:"path"` // the file, as the server and its workers both see it
	Profile Profile `json:"profile"`

	// Started is called once with the name of the machine that takes the
	// file, before the work begins. It is not sent to a worker.
	Started func(node string) `json:"-"`
	// Progress is called with a fraction from 0 to 1 while the file converts.
	Progress func(fraction float64) `json:"-"`
}

// Reply is what a conversion did.
type Reply struct {
	Node       string        `json:"node"`
	Matched    bool          `json:"matched,omitempty"` // the file already fits the profile; nothing was written
	Path       string        `json:"path,omitempty"`    // the file that holds the result
	SourceSize int64         `json:"sourceSize"`
	ResultSize int64         `json:"resultSize,omitempty"`
	DurationMs int64         `json:"durationMs,omitempty"`
	Streams    media.Streams `json:"streams,omitempty"` // what the result holds
	Encoder    string        `json:"encoder,omitempty"` // the FFmpeg encoder that made it
	Quality    int           `json:"quality,omitempty"` // the CRF or QP it encoded at
	Score      float64       `json:"score,omitempty"`   // the VMAF the search measured at that quality
}

// Engine converts files.
type Engine interface {
	// Ready says whether Convert can start now.
	Ready(ctx context.Context) bool
	// Convert returns when the file is done or the engine fails. ErrMoved says
	// the file was not at fault.
	Convert(ctx context.Context, req Request) (Reply, error)
}
