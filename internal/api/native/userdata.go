package native

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

type userDataChange func(ctx context.Context, id uuid.UUID) (catalog.UserData, error)

// change runs a played/favorite change and maps not-found the same way for
// all four endpoints. Hidden items are not found, never forbidden.
func change(ctx context.Context, id uuid.UUID, fn userDataChange) (*apitypes.UserData, bool, error) {
	d, err := fn(ctx, id)
	if errors.Is(err, catalog.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	b := userDataBody(d)
	return &b, true, nil
}

func (s *Server) played(v bool) userDataChange {
	return func(ctx context.Context, id uuid.UUID) (catalog.UserData, error) {
		return s.Catalog.SetPlayed(ctx, id, v)
	}
}

func (s *Server) favorite(v bool) userDataChange {
	return func(ctx context.Context, id uuid.UUID) (catalog.UserData, error) {
		return s.Catalog.SetFavorite(ctx, id, v)
	}
}

// MarkPlayed marks an item watched for the caller.
func (s *Server) MarkPlayed(ctx context.Context, req apitypes.MarkPlayedRequestObject) (apitypes.MarkPlayedResponseObject, error) {
	d, ok, err := change(ctx, req.Id, s.played(true))
	if !ok || err != nil {
		return apitypes.MarkPlayed404JSONResponse(errBody("item not found")), err
	}
	return apitypes.MarkPlayed200JSONResponse{UserDataJSONResponse: apitypes.UserDataJSONResponse(*d)}, nil
}

// MarkUnplayed marks an item unwatched for the caller.
func (s *Server) MarkUnplayed(ctx context.Context, req apitypes.MarkUnplayedRequestObject) (apitypes.MarkUnplayedResponseObject, error) {
	d, ok, err := change(ctx, req.Id, s.played(false))
	if !ok || err != nil {
		return apitypes.MarkUnplayed404JSONResponse(errBody("item not found")), err
	}
	return apitypes.MarkUnplayed200JSONResponse{UserDataJSONResponse: apitypes.UserDataJSONResponse(*d)}, nil
}

// AddFavorite marks an item as one of the caller's favorites.
func (s *Server) AddFavorite(ctx context.Context, req apitypes.AddFavoriteRequestObject) (apitypes.AddFavoriteResponseObject, error) {
	d, ok, err := change(ctx, req.Id, s.favorite(true))
	if !ok || err != nil {
		return apitypes.AddFavorite404JSONResponse(errBody("item not found")), err
	}
	return apitypes.AddFavorite200JSONResponse{UserDataJSONResponse: apitypes.UserDataJSONResponse(*d)}, nil
}

// RemoveFavorite unmarks a favorite.
func (s *Server) RemoveFavorite(ctx context.Context, req apitypes.RemoveFavoriteRequestObject) (apitypes.RemoveFavoriteResponseObject, error) {
	d, ok, err := change(ctx, req.Id, s.favorite(false))
	if !ok || err != nil {
		return apitypes.RemoveFavorite404JSONResponse(errBody("item not found")), err
	}
	return apitypes.RemoveFavorite200JSONResponse{UserDataJSONResponse: apitypes.UserDataJSONResponse(*d)}, nil
}

func userDataBody(d catalog.UserData) apitypes.UserData {
	return apitypes.UserData{
		Played: d.Played, PlayCount: d.PlayCount, IsFavorite: d.IsFavorite, PositionMs: d.PositionMs,
		LastPlayedAt: d.LastPlayedAt, UnplayedCount: d.UnplayedCount,
	}
}
