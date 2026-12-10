package markerjobs

import "context"

// Next runs one job, for tests.
func (w *Worker) Next(ctx context.Context) bool { return w.next(ctx) }
