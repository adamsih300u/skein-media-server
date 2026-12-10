package markers

import "context"

// Serial lets an engine run one file at a time. It is not ready while a file
// runs, so queued titles wait instead of piling up.
func Serial(e Engine) Engine {
	return serial{e: e, slot: make(chan struct{}, 1)}
}

type serial struct {
	e    Engine
	slot chan struct{}
}

func (s serial) Ready(ctx context.Context) bool { return len(s.slot) == 0 && s.e.Ready(ctx) }

func (s serial) Analyse(ctx context.Context, req Request) (Reply, error) {
	select {
	case s.slot <- struct{}{}:
	default:
		return Reply{}, ErrMoved
	}
	defer func() { <-s.slot }()
	return s.e.Analyse(ctx, req)
}
