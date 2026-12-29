// Package markers finds the intro and the credits of a video (ADR 0051, 0057).
// A worker and the server share it, so both read a file the same way.
//
// An Engine does one operation on one file. Local runs FFmpeg on this machine.
// The cluster package adds an Engine that sends the work to a worker. The
// server matches fingerprints across a season with Intro.
package markers

import (
	"context"
	"errors"
)

// ErrMoved means no machine could take the file now: a video began on the
// worker, or none was free. The file is not at fault and waits for a turn.
var ErrMoved = errors.New("no machine is free to analyse the file; it waits")

// Op names what to do with a file.
type Op string

const (
	// Fingerprint reads the first minutes of audio for intro matching.
	Fingerprint Op = "fingerprint"
	// Credits looks for the start of the end credits.
	Credits Op = "credits"
	// Trickplay cuts the scrub-bar preview sheets (ADR 0059).
	Trickplay Op = "trickplay"
)

// Request is one operation on one file.
type Request struct {
	Op         Op     `json:"op"`
	Path       string `json:"path"`       // the file, as the server and its workers both see it
	DurationMs int64  `json:"durationMs"` // length of the file; Credits needs it
	SizeBytes  int64  `json:"sizeBytes"`  // size of the file; Trickplay's time limit needs it

	// Started is called once with the name of the machine that takes the
	// file, before the work begins. It is not sent to a worker.
	Started func(node string) `json:"-"`
}

// Reply is what an operation found.
type Reply struct {
	Node        string   `json:"node"`                  // the machine that did the work
	Fingerprint []byte   `json:"fingerprint,omitempty"` // Fingerprint: little-endian 32-bit items
	CreditsAtMs *int64   `json:"creditsAtMs,omitempty"` // Credits: where they start; nil when none are found
	Sheets      [][]byte `json:"sheets,omitempty"`      // Trickplay: JPEG sheets in order
}

// Engine analyses files.
type Engine interface {
	// Ready says whether Analyse can start now.
	Ready(ctx context.Context) bool
	// Analyse returns when the file is done or the engine fails. ErrMoved says
	// the file was not at fault.
	Analyse(ctx context.Context, req Request) (Reply, error)
}
