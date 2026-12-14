package markers

import (
	"context"
	"sync/atomic"
)

// Serial limits an engine to limit() files at once (at least 1). It is not
// ready while every place is taken, so queued titles wait instead of piling
// up. A nil limit means one.
func Serial(e Engine, limit func() int) Engine {
	return &serial{e: e, limit: limit}
}

type serial struct {
	e       Engine
	limit   func() int
	running atomic.Int64
}

func (s *serial) places() int64 {
	if s.limit == nil {
		return 1
	}
	return int64(max(s.limit(), 1))
}

func (s *serial) Ready(ctx context.Context) bool { return s.running.Load() < s.places() && s.e.Ready(ctx) }

func (s *serial) Analyse(ctx context.Context, req Request) (Reply, error) {
	if s.running.Add(1) > s.places() {
		s.running.Add(-1)
		return Reply{}, ErrMoved
	}
	defer s.running.Add(-1)
	return s.e.Analyse(ctx, req)
}
