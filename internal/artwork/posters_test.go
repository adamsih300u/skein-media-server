package artwork

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPosterCacheExpires(t *testing.T) {
	now := time.Now()
	c := newPosterCache()
	c.now = func() time.Time { return now }
	lib := posterKey{library: uuid.New(), access: "all"}

	if _, ok := c.get(lib); ok {
		t.Fatal("empty cache returned a hit")
	}
	c.put(lib, []Poster{{ItemID: uuid.New(), Tag: "a"}})
	now = now.Add(posterTTL - time.Second)
	if _, ok := c.get(lib); !ok {
		t.Error("picks should still be cached just before the TTL")
	}
	now = now.Add(2 * time.Second)
	if _, ok := c.get(lib); ok {
		t.Error("picks should expire after the TTL")
	}
}

func TestPosterCacheRechecksEmptyLibrariesSoon(t *testing.T) {
	now := time.Now()
	c := newPosterCache()
	c.now = func() time.Time { return now }
	lib := posterKey{library: uuid.New(), access: "all"}

	c.put(lib, nil)
	now = now.Add(posterEmptyTTL + time.Second)
	if _, ok := c.get(lib); ok {
		t.Error("an empty result should be rechecked after a minute, not an hour")
	}
}
