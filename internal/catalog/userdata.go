package catalog

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// UserData is the caller's own state for one item. For series and seasons
// Played means every episode is played, and UnplayedCount is set.
type UserData struct {
	Played        bool
	PlayCount     int
	PositionMs    int64
	LastPlayedAt  *time.Time
	IsFavorite    bool
	Rating        int // 1 to 5 stars, 0 when not rated
	UnplayedCount *int64
}

// Filter fragments for Query. Both run under RLS, and name the caller
// explicitly too.
const (
	playedSQL = `(CASE WHEN items.kind IN ('movie', 'episode')
	THEN EXISTS (SELECT 1 FROM user_item_data d WHERE d.item_id = items.id AND d.user_id = skein_user_id() AND d.played)
	ELSE NOT EXISTS (SELECT 1 FROM items e LEFT JOIN user_item_data d ON d.item_id = e.id AND d.user_id = skein_user_id()
		WHERE e.kind = 'episode' AND (e.series_id = items.id OR e.parent_id = items.id) AND NOT coalesce(d.played, false))
	END)`
	favoriteSQL = `EXISTS (SELECT 1 FROM user_item_data d WHERE d.item_id = items.id AND d.user_id = skein_user_id() AND d.is_favorite)`
)

func negate(cond string, not bool) string {
	if not {
		return "NOT " + cond
	}
	return cond
}

// UserData returns the caller's data for items.
func (s *Store) UserData(ctx context.Context, items []Item) (map[uuid.UUID]UserData, error) {
	var out map[uuid.UUID]UserData
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		out, err = userData(ctx, q, items)
		return err
	})
	return out, err
}

// SetPlayed marks an item (or every episode under a series or season)
// played or unplayed for the caller, and returns the item's new data.
func (s *Store) SetPlayed(ctx context.Context, id uuid.UUID, played bool) (UserData, error) {
	return s.SetPlayedAt(ctx, id, played, nil)
}

// SetPlayedAt is SetPlayed with the date the title was watched, so a synced
// mark keeps its history; nil means now.
func (s *Store) SetPlayedAt(ctx context.Context, id uuid.UUID, played bool, at *time.Time) (UserData, error) {
	return s.change(ctx, id, func(q *dbq.Queries, id uuid.UUID) error {
		_, err := q.SetPlayed(ctx, dbq.SetPlayedParams{Played: played, PlayedAt: at, Root: id})
		return err
	})
}

// Scrobble counts one play of a track for the caller. Anything that is not a
// visible track is ErrNotFound.
func (s *Store) Scrobble(ctx context.Context, id uuid.UUID) (UserData, error) {
	return s.change(ctx, id, func(q *dbq.Queries, id uuid.UUID) error {
		n, err := q.ScrobbleTrack(ctx, id)
		if err == nil && n == 0 {
			err = pgx.ErrNoRows
		}
		return err
	})
}

// SetFavorite marks or unmarks an item as one of the caller's favorites.
func (s *Store) SetFavorite(ctx context.Context, id uuid.UUID, fav bool) (UserData, error) {
	return s.change(ctx, id, func(q *dbq.Queries, id uuid.UUID) error {
		_, err := q.SetFavorite(ctx, dbq.SetFavoriteParams{Favorite: fav, ItemID: id})
		return err
	})
}

// MaxRating is the top of the star scale.
const MaxRating = 5

// SetRating rates an item for the caller. Stars outside 0 to MaxRating are
// an ErrInvalid; 0 clears the rating.
func (s *Store) SetRating(ctx context.Context, id uuid.UUID, stars int) (UserData, error) {
	if stars < 0 || stars > MaxRating {
		return UserData{}, ErrInvalid
	}
	return s.change(ctx, id, func(q *dbq.Queries, id uuid.UUID) error {
		_, err := q.SetRating(ctx, dbq.SetRatingParams{Rating: int16(stars), ItemID: id})
		return err
	})
}

// change applies fn to a visible item and reads back its data, all in one
// transaction. Items the caller can't see are ErrNotFound. A file version
// writes to its lead, which fn receives as its id (ADR 0080).
func (s *Store) change(ctx context.Context, id uuid.UUID, fn func(q *dbq.Queries, id uuid.UUID) error) (UserData, error) {
	var out UserData
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if _, err := q.GetItem(ctx, id); err != nil {
			return err
		}
		id, err := leadOf(ctx, q, id)
		if err != nil {
			return err
		}
		it, err := q.GetItem(ctx, id)
		if err != nil {
			return err
		}
		if err := fn(q, id); err != nil {
			return err
		}
		m, err := userData(ctx, q, []Item{it})
		out = m[id]
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return UserData{}, ErrNotFound
	}
	return out, err
}

func userData(ctx context.Context, q *dbq.Queries, items []Item) (map[uuid.UUID]UserData, error) {
	out := make(map[uuid.UUID]UserData, len(items))
	if len(items) == 0 {
		return out, nil
	}
	ids := make([]uuid.UUID, len(items))
	var folders []uuid.UUID
	for i, it := range items {
		ids[i] = it.ID
		if !it.Kind.Playable() {
			folders = append(folders, it.ID)
		}
	}
	rows, err := q.UserDataForItems(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ItemID] = UserData{Played: r.Played, PlayCount: int(r.PlayCount), PositionMs: r.PositionMs,
			LastPlayedAt: r.LastPlayedAt, IsFavorite: r.IsFavorite, Rating: int(r.Rating)}
	}
	if err := withPartData(ctx, q, items, out); err != nil {
		return nil, err
	}
	if len(folders) == 0 {
		return out, nil
	}
	counts, err := q.EpisodeCounts(ctx, folders)
	if err != nil {
		return nil, err
	}
	for _, c := range counts {
		d := out[c.FolderID]
		n := c.Unplayed
		d.UnplayedCount, d.Played = &n, c.Total > 0 && c.Unplayed == 0
		out[c.FolderID] = d
	}
	return out, nil
}
