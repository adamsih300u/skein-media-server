package native

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// nameParents labels a page of items with what they belong to, in one query:
// an episode with its show, an album with its artist, a book with its author.
// bodies[i] is the response form of items[i].
func (s *Server) nameParents(ctx context.Context, items []catalog.Item, bodies []apitypes.Item) error {
	var ids []uuid.UUID
	for _, it := range items {
		if id := namedBy(it); id != nil {
			ids = append(ids, *id)
		}
	}
	names, err := s.Catalog.Names(ctx, ids)
	if err != nil {
		return err
	}
	for i, it := range items {
		id := namedBy(it)
		if id == nil || names[*id] == "" {
			continue
		}
		if it.Kind == media.Episode {
			bodies[i].SeriesName = strp(names[*id])
		} else {
			bodies[i].ArtistName = strp(names[*id])
		}
	}
	return nil
}

// namedBy is the item whose name labels it, if any.
func namedBy(it catalog.Item) *uuid.UUID {
	switch it.Kind {
	case media.Episode:
		return it.SeriesID
	case media.Album, media.Book:
		return it.ParentID
	}
	return nil
}
