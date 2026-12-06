package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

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

// ResumePlayable is Resume for clients that only play single files: each
// unfinished book is replaced by the part the listener is in. Books whose
// parts can't be placed are left out, since such a client could not play them.
func (s *Store) ResumePlayable(ctx context.Context, limit int) (Page, error) {
	page, err := s.Resume(ctx, limit)
	if err != nil {
		return page, err
	}
	var books []uuid.UUID
	for _, it := range page.Items {
		if it.Kind == media.Book {
			books = append(books, it.ID)
		}
	}
	if len(books) == 0 {
		return page, nil
	}
	err = s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.CurrentParts(ctx, books)
		if err != nil {
			return err
		}
		current := make(map[uuid.UUID]uuid.UUID, len(rows))
		for _, r := range rows {
			current[r.BookID] = r.PartID
		}
		items := make([]Item, 0, len(page.Items))
		for _, it := range page.Items {
			if it.Kind != media.Book {
				items = append(items, it)
				continue
			}
			if id, ok := current[it.ID]; ok {
				part, err := q.GetItem(ctx, id)
				if err != nil {
					return err
				}
				items = append(items, part)
			}
		}
		page.Items, page.Total = items, len(items)
		page.UserData, err = userData(ctx, q, items)
		return err
	})
	return page, err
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
