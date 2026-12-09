package catalog

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// DefaultLatest is how many tiles a "recently added" row shows.
const DefaultLatest = 20

// latestWindow bounds the rows grouped: the newest additions only, found
// through the (kind, date_added) index, so the cost does not grow with the
// library. Ties at the window edge are cut arbitrarily, and a single import
// of more than this many items undercounts the "N new" badge of its show.
const latestWindow = 1500

// latestSQL folds episodes into one row per series. Anything else (movies,
// or episodes with no series) stands alone. The first %s is the shared WHERE
// clause, the first %d the window, the second %d the tile limit.
const latestSQL = `SELECT CASE WHEN kind = 'episode' AND series_id IS NOT NULL THEN series_id ELSE id END AS grp,
	count(*) AS n,
	count(DISTINCT parent_id) AS parents,
	(array_agg(id ORDER BY date_added DESC, id))[1] AS newest_id,
	(array_agg(parent_id ORDER BY date_added DESC, id))[1] AS newest_parent,
	max(date_added) AS newest
FROM (SELECT * FROM items%s ORDER BY date_added DESC LIMIT %d) w
GROUP BY 1 ORDER BY newest DESC, grp LIMIT %d`

type latestGroup struct {
	Group        uuid.UUID
	N            int
	Parents      int
	NewestID     uuid.UUID
	NewestParent *uuid.UUID
	Newest       time.Time
}

// target picks the item a group is shown as: the item itself when there is
// one, the season when every new episode sits in one season, else the series.
func (g latestGroup) target() uuid.UUID {
	switch {
	case g.N == 1:
		return g.NewestID
	case g.Parents == 1 && g.NewestParent != nil:
		return *g.NewestParent
	default:
		return g.Group
	}
}

// Latest returns the newest additions the caller can see, grouped the way
// Plex, Jellyfin and Emby group them: several new episodes of one show are
// one tile. Items are in newest-first order; Page.NewCount holds how many
// new items each tile stands for. Only q's filters and Limit are used.
// Videos libraries appear only when q names one (ADR 0032).
func (s *Store) Latest(ctx context.Context, q Query) (Page, error) {
	var page Page
	err := s.read(ctx, func(dq *dbq.Queries, tx pgx.Tx) (err error) {
		page, err = latest(ctx, dq, tx, q)
		return err
	})
	return page, err
}

func latest(ctx context.Context, dq *dbq.Queries, tx pgx.Tx, q Query) (Page, error) {
	if len(q.Kinds) == 0 {
		q.Kinds = []media.ItemKind{media.Movie, media.Episode}
	}
	limit := q.Limit
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLatest
	}
	q.noVideos = q.LibraryID == nil
	where, args, _ := q.where()
	rows, err := tx.Query(ctx, fmt.Sprintf(latestSQL, where, latestWindow, limit), args...)
	if err != nil {
		return Page{}, err
	}
	groups, err := pgx.CollectRows(rows, pgx.RowToStructByPos[latestGroup])
	if err != nil {
		return Page{}, err
	}
	ids := make([]uuid.UUID, len(groups))
	for i, g := range groups {
		ids[i] = g.target()
	}
	rows, err = tx.Query(ctx, "SELECT items.* FROM items WHERE id = ANY($1)", ids)
	if err != nil {
		return Page{}, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
	if err != nil {
		return Page{}, err
	}
	byID := make(map[uuid.UUID]Item, len(found))
	for _, it := range found {
		byID[it.ID] = it
	}
	page := Page{NewCount: make(map[uuid.UUID]int, len(groups))}
	for i, g := range groups {
		if it, ok := byID[ids[i]]; ok { // a group's target is visible whenever its items are
			page.Items = append(page.Items, it)
			page.NewCount[it.ID] = g.N
		}
	}
	page.Total = len(page.Items)
	if page.ChildCount, err = childCounts(ctx, dq, page.Items); err != nil {
		return Page{}, err
	}
	page.UserData, err = userData(ctx, dq, page.Items)
	return page, err
}
