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
	// Status is called as the work changes: a stage, an encoder, a quality, a
	// speed or a log line. It may be nil.
	Status func(Status) `json:"-"`
}

// Stage names what a conversion is doing now.
type Stage string

// The stages of one conversion, in order. Searching encodes samples: a VMAF
// profile searches for a quality, and a CRF profile with a minimum saving
// estimates it (ADR 0089). A CRF profile without one skips Searching.
const (
	Reading   Stage = "reading"
	Searching Stage = "searching"
	Encoding  Stage = "encoding"
	Checking  Stage = "checking"
	Placing   Stage = "placing"
)

// Status is a change in what a conversion does. A zero field means no change.
type Status struct {
	Stage    Stage   `json:"stage,omitempty"`
	Encoder  string  `json:"encoder,omitempty"`
	Hardware bool    `json:"hardware,omitempty"`
	Quality  int     `json:"quality,omitempty"`
	Score    float64 `json:"score,omitempty"`
	Speed    float64 `json:"speed,omitempty"` // times real time
	Note     string  `json:"note,omitempty"`  // one line for the job's log
}

// say sends a status when the request wants them.
func (r Request) say(s Status) {
	if r.Status != nil {
		r.Status(s)
	}
}

// Reply is what a conversion did.
type Reply struct {
	Node       string        `json:"node"`
	Matched    bool          `json:"matched,omitempty"` // the file already fits the profile; nothing was written
	Skipped    string        `json:"skipped,omitempty"` // with Matched: why the source list leaves the file out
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
