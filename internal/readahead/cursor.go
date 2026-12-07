package readahead

import "sync"

// cursor hands the readers consecutive chunks up to a window past the
// consumer.
type cursor struct {
	o    Options
	size int64

	mu     sync.Mutex
	more   *sync.Cond
	next   int64 // first byte not yet handed out
	limit  int64 // read up to here
	closed bool
}

func newCursor(size int64, o Options) *cursor {
	c := &cursor{o: o, size: size}
	c.more = sync.NewCond(&c.mu)
	return c
}

// move records that the consumer is at byte at. Passing what was handed out,
// or falling more than a window behind it, is a jump: start again from there.
func (c *cursor) move(at int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if at > c.next || c.next-at > c.o.Window+c.o.Chunk {
		c.next = at
	}
	c.limit = min(at+c.o.Window, c.size)
	c.more.Broadcast()
}

// claim blocks until there is a chunk to read; false once closed.
func (c *cursor) claim() (off, n int64, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for !c.closed && c.next >= c.limit {
		c.more.Wait()
	}
	if c.closed {
		return 0, 0, false
	}
	off, n = c.next, min(c.o.Chunk, c.limit-c.next)
	c.next += n
	return off, n, true
}

func (c *cursor) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	c.more.Broadcast()
}
