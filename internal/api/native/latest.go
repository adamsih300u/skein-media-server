package native

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// LatestItems lists recent additions, with several new episodes of one
// show folded into one tile.
func (s *Server) LatestItems(ctx context.Context, req apitypes.LatestItemsRequestObject) (apitypes.LatestItemsResponseObject, error) {
	p := req.Params
	q := catalog.Query{LibraryID: p.LibraryId, Limit: catalog.DefaultLatest}
	if p.Kinds != nil {
		for _, k := range *p.Kinds {
			q.Kinds = append(q.Kinds, media.ItemKind(k))
		}
	}
	if p.IncludePlayed == nil || !*p.IncludePlayed {
		unplayed := false
		q.Played = &unplayed
	}
	if p.Limit != nil {
		q.Limit = *p.Limit
	}
	page, err := s.Catalog.Latest(ctx, q)
	if err != nil {
		return nil, err
	}
	tags, err := s.Art.Tags(ctx, page.Items)
	if err != nil {
		return nil, err
	}
	var seriesIDs []uuid.UUID
	for _, it := range page.Items {
		if it.Kind == media.Episode && it.SeriesID != nil {
			seriesIDs = append(seriesIDs, *it.SeriesID)
		}
	}
	names, err := s.Catalog.Names(ctx, seriesIDs)
	if err != nil {
		return nil, err
	}
	out := apitypes.LatestItems200JSONResponse{Total: page.Total, Items: make([]apitypes.Item, len(page.Items))}
	for i, it := range page.Items {
		b := itemBody(it, tags[it.ID], page.UserData[it.ID])
		if n, ok := page.ChildCount[it.ID]; ok {
			b.ChildCount = &n
		}
		if n := page.NewCount[it.ID]; n > 0 {
			b.NewCount = &n
		}
		if it.Kind == media.Episode && it.SeriesID != nil {
			b.SeriesName = strp(names[*it.SeriesID])
		}
		out.Items[i] = b
	}
	return out, nil
}
