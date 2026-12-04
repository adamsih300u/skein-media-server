package scanner

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// flushEvery bounds how long a probed item waits before it is visible in the
// catalog, so a long first scan fills libraries as it goes.
const flushEvery = 2 * time.Second

// probed pairs an entry with its ffprobe result on the way to the writer.
type probed struct {
	e entry
	r probeResult
}

// probeAndWrite probes entries with a bounded worker pool and streams the
// results to w, which commits them in small batches. A file that fails to
// probe is still cataloged, without stream details.
func (s *Scanner) probeAndWrite(ctx context.Context, entries []entry, prog *Progress, w *writer) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan int)
	results := make(chan probed, s.opts.Workers*2)
	var wg sync.WaitGroup
	for range min(s.opts.Workers, max(len(entries), 1)) {
		wg.Go(func() {
			for i := range jobs {
				r, err := probe(ctx, s.opts.FFprobe, entries[i].path)
				if err != nil && ctx.Err() == nil {
					slog.Warn("scan: probe failed", "path", entries[i].path, "err", err)
				}
				prog.Probed.Add(1)
				select {
				case results <- probed{e: entries[i], r: r}:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		defer close(jobs)
		for i := range entries {
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		wg.Wait()
		close(results)
	}()

	err := w.drain(ctx, results)
	if err != nil {
		cancel()
		for range results { // let workers exit
		}
		return err
	}
	return ctx.Err()
}

// drain commits results in batches of batchSize or every flushEvery,
// whichever comes first, until in closes.
func (w *writer) drain(ctx context.Context, in <-chan probed) error {
	t := time.NewTicker(flushEvery)
	defer t.Stop()
	buf := make([]probed, 0, batchSize)
	flush := func() error {
		if len(buf) == 0 {
			return nil
		}
		err := w.write(ctx, buf)
		buf = buf[:0]
		return err
	}
	for {
		select {
		case p, ok := <-in:
			if !ok {
				return flush()
			}
			buf = append(buf, p)
			if len(buf) >= batchSize {
				if err := flush(); err != nil {
					return err
				}
			}
		case <-t.C:
			if err := flush(); err != nil {
				return err
			}
		}
	}
}
