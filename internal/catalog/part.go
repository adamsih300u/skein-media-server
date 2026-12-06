package catalog

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// A book keeps one resume point, counted from its start. Clients that only
// know single files (Jellyfin's) play its parts, so a part's position is
// worked out from the book's, and a report on a part lands on the book.

func partIDs(items []Item) []uuid.UUID {
	var ids []uuid.UUID
	for _, it := range items {
		if it.Kind == media.Part {
			ids = append(ids, it.ID)
		}
	}
	return ids
}

// reportPart records a position inside a part as a position in its book.
func reportPart(ctx context.Context, q *dbq.Queries, part Item, positionMs int64) (UserData, error) {
	spans, err := q.PartSpans(ctx, []uuid.UUID{part.ID})
	if err != nil {
		return UserData{}, err
	}
	if len(spans) == 0 {
		return UserData{}, ErrNotFound
	}
	book, err := q.GetItem(ctx, spans[0].BookID)
	if err != nil {
		return UserData{}, err
	}
	if _, err := saveSettled(ctx, q, book, spans[0].OffsetMs+positionMs); err != nil {
		return UserData{}, err
	}
	m, err := userData(ctx, q, []Item{part})
	return m[part.ID], err
}

// withPartData fills in each part's data from its book's: played once the
// book is or the listener is past it, and a resume point while inside it.
func withPartData(ctx context.Context, q *dbq.Queries, items []Item, out map[uuid.UUID]UserData) error {
	ids := partIDs(items)
	if len(ids) == 0 {
		return nil
	}
	spans, err := q.PartSpans(ctx, ids)
	if err != nil {
		return err
	}
	books := make([]uuid.UUID, len(spans))
	for i, s := range spans {
		books[i] = s.BookID
	}
	rows, err := q.UserDataForItems(ctx, books)
	if err != nil {
		return err
	}
	byBook := make(map[uuid.UUID]dbq.UserItemDatum, len(rows))
	for _, r := range rows {
		byBook[r.ItemID] = r
	}
	for _, s := range spans {
		b, ok := byBook[s.BookID]
		if !ok {
			continue
		}
		d := UserData{PlayCount: int(b.PlayCount), LastPlayedAt: b.LastPlayedAt}
		switch pos := b.PositionMs - s.OffsetMs; {
		case b.Played, pos >= s.DurationMs && s.DurationMs > 0:
			d.Played = true
		case pos > 0:
			d.PositionMs = pos
		}
		out[s.ID] = d
	}
	return nil
}
