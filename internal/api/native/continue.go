package native

import (
	"context"
	"errors"
	"fmt"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// ContinueItems lists what the caller can keep watching (ADR 0048).
func (s *Server) ContinueItems(ctx context.Context, req apitypes.ContinueItemsRequestObject) (apitypes.ContinueItemsResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	pr, err := s.Auth.Preferences(ctx, p)
	if err != nil {
		return nil, err
	}
	page, err := s.Catalog.Continue(ctx, pr.ContinueDays, val(req.Params.Limit))
	if err != nil {
		return nil, err
	}
	items, err := s.itemPage(ctx, page)
	if err != nil {
		return nil, err
	}
	captions := make(map[string]string, len(page.Items))
	for _, it := range page.Items {
		captions[it.ID.String()] = continueCaption(it, page.UserData[it.ID])
	}
	return apitypes.ContinueItems200JSONResponse{Items: items.Items, Total: items.Total, Captions: captions, Cards: s.continueCards(ctx, page.Items)}, nil
}

// DismissContinue sets a movie or show aside in Continue watching.
func (s *Server) DismissContinue(ctx context.Context, req apitypes.DismissContinueRequestObject) (apitypes.DismissContinueResponseObject, error) {
	err := s.Catalog.DismissContinue(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.DismissContinue404JSONResponse(errBody("item not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.DismissContinue204Response{}, nil
}

// continueCaption is the line under a card: where an unfinished title stands,
// or which episode comes next.
func continueCaption(it catalog.Item, d catalog.UserData) string {
	code := ""
	if it.Kind == media.Episode && it.ParentIndexNumber != nil && it.IndexNumber != nil {
		code = fmt.Sprintf("S%dE%d", *it.ParentIndexNumber, *it.IndexNumber)
	}
	if d.PositionMs <= 0 {
		return "Next: " + code
	}
	left := ""
	if it.DurationMs != nil && *it.DurationMs > d.PositionMs {
		mins := (*it.DurationMs - d.PositionMs + 59_999) / 60_000
		left = fmt.Sprintf("%d min left", mins)
	}
	switch {
	case code != "" && left != "":
		return code + " · " + left
	case code != "":
		return code
	default:
		return left
	}
}
