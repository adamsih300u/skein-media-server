package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// itemPage is a list of movies and episodes with their art and the caller's
// data.
func (s *Server) itemPage(ctx context.Context, page catalog.Page) (apitypes.ItemPage, error) {
	tags, err := s.Art.Tags(ctx, page.Items)
	if err != nil {
		return apitypes.ItemPage{}, err
	}
	out := apitypes.ItemPage{Total: page.Total, Items: make([]apitypes.Item, len(page.Items))}
	for i, it := range page.Items {
		out.Items[i] = itemBody(it, tags[it.ID], page.UserData[it.ID])
	}
	return out, s.nameParents(ctx, page.Items, out.Items)
}

// NextUpItems lists the next episode of each show the caller is watching.
func (s *Server) NextUpItems(ctx context.Context, req apitypes.NextUpItemsRequestObject) (apitypes.NextUpItemsResponseObject, error) {
	page, err := s.Catalog.NextUp(ctx, req.Params.SeriesId, val(req.Params.Limit))
	if err != nil {
		return nil, err
	}
	out, err := s.itemPage(ctx, page)
	return apitypes.NextUpItems200JSONResponse(out), err
}

// FollowingEpisode is the episode that plays after this one.
func (s *Server) FollowingEpisode(ctx context.Context, req apitypes.FollowingEpisodeRequestObject) (apitypes.FollowingEpisodeResponseObject, error) {
	page, err := s.Catalog.Following(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.FollowingEpisode404JSONResponse(errBody("item not found")), nil
	}
	if err != nil {
		return nil, err
	}
	out, err := s.itemPage(ctx, page)
	return apitypes.FollowingEpisode200JSONResponse(out), err
}
