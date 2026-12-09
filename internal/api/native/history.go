package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/history"
)

// GetWatchHistory shows an admin what an account has played.
func (s *Server) GetWatchHistory(ctx context.Context, req apitypes.GetWatchHistoryRequestObject) (apitypes.GetWatchHistoryResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetWatchHistory403JSONResponse(errBody(adminOnly)), nil
	}
	if _, err := s.Auth.User(ctx, req.Id); errors.Is(err, auth.ErrUserNotFound) {
		return apitypes.GetWatchHistory404JSONResponse(errBody(err.Error())), nil
	} else if err != nil {
		return nil, err
	}
	page, err := s.History.List(ctx, req.Id, history.Group(req.Params.Group), val(req.Params.Offset))
	if err != nil {
		return nil, err
	}
	out := apitypes.GetWatchHistory200JSONResponse{Entries: make([]apitypes.WatchEntry, len(page.Entries))}
	for i, e := range page.Entries {
		out.Entries[i] = apitypes.WatchEntry{
			ItemId: e.Item, ArtItemId: e.Art, Title: e.Title, Subtitle: e.Subtitle, At: e.At,
			Finished: e.Finished, PositionMs: e.PositionMs, DurationMs: e.DurationMs,
		}
	}
	if page.Next > 0 {
		out.NextOffset = &page.Next
	}
	return out, nil
}
