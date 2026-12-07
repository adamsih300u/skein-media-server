// Package readahead pulls the stretch of a file that a reader is about to
// need into the page cache, with several reads in flight. On network storage
// this can go much faster than the kernel's own read-ahead (128 KB on NFS),
// and needs no host settings. It is best effort: errors only mean no speed-up.
package readahead

import (
	"context"
	"io"
	"os"
	"sync"
	"time"
)

// Options sizes the read-ahead. A zero Window turns it off.
type Options struct {
	Readers int   // reads in flight
	Chunk   int64 // bytes per read
	Window  int64 // how far past the position to go
}

// Default suits video over a gigabit share.
var Default = Options{Readers: 8, Chunk: 1 << 20, Window: 64 << 20}

// Position reports where the consumer of the file is reading, if known.
type Position func() (int64, bool)

const every = 50 * time.Millisecond

// Follow reads path ahead of pos until ctx ends. It does not wait for reads
// still in flight, which on a stalled share could take a long time.
func Follow(ctx context.Context, path string, pos Position, o Options) {
	if o.Window <= 0 || o.Readers <= 0 || o.Chunk <= 0 {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return
	}
	c := newCursor(st.Size(), o)
	var readers sync.WaitGroup
	for range o.Readers {
		readers.Go(func() { read(f, c) })
	}
	go func() {
		readers.Wait()
		f.Close()
	}()
	defer c.close()
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		if at, ok := pos(); ok {
			c.move(at)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func read(f io.ReaderAt, c *cursor) {
	buf := make([]byte, c.o.Chunk)
	for {
		off, n, ok := c.claim()
		if !ok {
			return
		}
		if _, err := f.ReadAt(buf[:n], off); err != nil && err != io.EOF {
			return
		}
	}
}
