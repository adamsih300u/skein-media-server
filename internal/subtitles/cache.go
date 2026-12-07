package subtitles

import (
	"fmt"
	"os"
	"sync"

	"golang.org/x/sync/singleflight"
)

// maxTracks is how many extracted tracks stay in memory, each some tens of
// kilobytes.
const maxTracks = 64

// cache remembers extracted tracks and joins requests for one still being
// read, so a player that gave up and asks again does not start over.
type cache struct {
	flight singleflight.Group
	mu     sync.Mutex
	tracks map[string][]byte
	order  []string // oldest first
}

var extracted cache

// get returns the track of the file at path, making it with read if needed.
// A changed file is a different key.
func (c *cache) get(path string, index int, read func() ([]byte, error)) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%s|%d|%d|%d", path, st.Size(), st.ModTime().UnixNano(), index)
	if vtt, ok := c.lookup(key); ok {
		return vtt, nil
	}
	v, err, _ := c.flight.Do(key, func() (any, error) {
		vtt, err := read()
		if err == nil {
			c.store(key, vtt)
		}
		return vtt, err
	})
	if err != nil {
		return nil, err
	}
	return v.([]byte), nil
}

func (c *cache) lookup(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	vtt, ok := c.tracks[key]
	return vtt, ok
}

func (c *cache) store(key string, vtt []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tracks == nil {
		c.tracks = map[string][]byte{}
	}
	if _, ok := c.tracks[key]; !ok {
		c.order = append(c.order, key)
	}
	c.tracks[key] = vtt
	for len(c.order) > maxTracks {
		delete(c.tracks, c.order[0])
		c.order = c.order[1:]
	}
}
