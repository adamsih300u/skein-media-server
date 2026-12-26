package artwork

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

const (
	posterPicks = 5
	// A pick is kept an hour so the home page doesn't pay for a random query
	// every load. A library with no art yet is rechecked sooner, so its tile
	// fills in soon after the art worker finishes.
	posterTTL      = time.Hour
	posterEmptyTTL = time.Minute
)

// Poster is one poster to show on a library tile.
type Poster struct {
	ItemID uuid.UUID
	Tag    string
}

// PosterSource is one tile to pick posters for: a library, or the titles with
// one of Tags when it has any (a collection, or the Collections library).
type PosterSource struct {
	ID   uuid.UUID
	Tags []string
}

// posterKey is one library as seen with one access. Picks are drawn under the
// caller's row-level security, so they differ by access and are cached that
// way: a user never gets picks drawn for someone who sees more, and a user
// whose access changes lands on a different key at once.
type posterKey struct {
	library uuid.UUID
	tags    string // a collection given another tag draws new picks
	access  string
}

type posterEntry struct {
	picks []Poster
	until time.Time
}

type posterCache struct {
	mu   sync.Mutex
	now  func() time.Time
	byID map[posterKey]posterEntry
}

func newPosterCache() *posterCache {
	return &posterCache{now: time.Now, byID: map[posterKey]posterEntry{}}
}

func (c *posterCache) get(k posterKey) ([]Poster, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.byID[k]
	if !ok || !c.now().Before(e.until) {
		return nil, false
	}
	return e.picks, true
}

// put stores picks and drops entries that have expired, which is what retires
// the keys of access nobody holds any more.
func (c *posterCache) put(k posterKey, picks []Poster) {
	ttl := posterTTL
	if len(picks) == 0 {
		ttl = posterEmptyTTL
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for old, e := range c.byID {
		if !now.Before(e.until) {
			delete(c.byID, old)
		}
	}
	c.byID[k] = posterEntry{picks: picks, until: now.Add(ttl)}
}

// Posters returns up to a handful of random posters for each source, never
// empty-nil: a source with none maps to an empty slice. Picks come from
// what the caller in ctx may see, so they follow every rule the database
// enforces for that user.
func (s *Service) Posters(ctx context.Context, sources []PosterSource) (map[uuid.UUID][]Poster, error) {
	scope, ok := db.ScopeFrom(ctx)
	if !ok {
		return nil, db.ErrNoScope
	}
	access := scope.Key()
	out := make(map[uuid.UUID][]Poster, len(sources))
	for _, src := range sources {
		key := posterKey{library: src.ID, tags: strings.Join(src.Tags, db.TagSep), access: access}
		if picks, ok := s.posters.get(key); ok {
			out[src.ID] = picks
			continue
		}
		picks, err := s.drawPosters(ctx, src)
		if err != nil {
			return nil, err
		}
		s.posters.put(key, picks)
		out[src.ID] = picks
	}
	return out, nil
}

func (s *Service) drawPosters(ctx context.Context, src PosterSource) ([]Poster, error) {
	var picks []Poster
	err := db.Read(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) error {
		var rows []dbq.ItemImage
		var err error
		if len(src.Tags) > 0 {
			rows, err = q.TagPosterPicks(ctx, dbq.TagPosterPicksParams{Tags: src.Tags, PickCount: posterPicks})
		} else {
			rows, err = q.PosterPicks(ctx, dbq.PosterPicksParams{LibraryID: src.ID, PickCount: posterPicks})
		}
		if err != nil {
			return err
		}
		picks = make([]Poster, len(rows))
		for i, r := range rows {
			picks[i] = Poster{ItemID: r.ItemID, Tag: Tag(r)}
		}
		return nil
	})
	return picks, err
}
