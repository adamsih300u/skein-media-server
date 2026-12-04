package auth

import (
	"sync"
	"time"
)

// tokenCache keeps recently validated sessions in memory so most requests
// skip the database. Entries expire after ttl, which bounds how long a
// logout on another API pod takes to be noticed.
type tokenCache struct {
	mu      sync.RWMutex
	ttl     time.Duration
	max     int
	entries map[string]cacheEntry
}

type cacheEntry struct {
	p       Principal
	expires time.Time
}

func newTokenCache(ttl time.Duration, max int) *tokenCache {
	return &tokenCache{ttl: ttl, max: max, entries: make(map[string]cacheEntry)}
}

func (c *tokenCache) get(hash string) (Principal, bool) {
	c.mu.RLock()
	e, ok := c.entries[hash]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.expires) {
		return Principal{}, false
	}
	return e.p, true
}

func (c *tokenCache) put(hash string, p Principal) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= c.max {
		c.evictExpired()
		if len(c.entries) >= c.max {
			clear(c.entries) // crude but bounded; repopulates from the DB
		}
	}
	c.entries[hash] = cacheEntry{p: p, expires: time.Now().Add(c.ttl)}
}

func (c *tokenCache) drop(hash string) {
	c.mu.Lock()
	delete(c.entries, hash)
	c.mu.Unlock()
}

func (c *tokenCache) evictExpired() {
	now := time.Now()
	for k, e := range c.entries {
		if now.After(e.expires) {
			delete(c.entries, k)
		}
	}
}
