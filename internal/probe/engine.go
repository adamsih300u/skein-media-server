package probe

import "context"

// Engine probes files. Local runs ffprobe on this machine. The cluster
// package adds an Engine that sends the work to a worker (ADR 0055).
type Engine interface {
	Probe(ctx context.Context, path string) (Result, error)
}

// Local runs ffprobe on this machine.
type Local struct{ Bin string }

// Probe implements Engine.
func (l Local) Probe(ctx context.Context, path string) (Result, error) {
	return Run(ctx, l.Bin, path)
}
