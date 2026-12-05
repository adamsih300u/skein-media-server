package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

func bookmarkBody(b catalog.Bookmark) apitypes.Bookmark {
	return apitypes.Bookmark{Id: b.ID, PositionMs: b.PositionMs, Title: b.Title, CreatedAt: b.CreatedAt}
}

// ListBookmarks returns the caller's bookmarks in a book.
func (s *Server) ListBookmarks(ctx context.Context, req apitypes.ListBookmarksRequestObject) (apitypes.ListBookmarksResponseObject, error) {
	rows, err := s.Catalog.Bookmarks(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.ListBookmarks404JSONResponse(errBody("book not found")), nil
	}
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListBookmarks200JSONResponse, len(rows))
	for i, b := range rows {
		out[i] = bookmarkBody(b)
	}
	return out, nil
}

// AddBookmark saves a place in a book for the caller.
func (s *Server) AddBookmark(ctx context.Context, req apitypes.AddBookmarkRequestObject) (apitypes.AddBookmarkResponseObject, error) {
	b, err := s.Catalog.AddBookmark(ctx, req.Id, req.Body.PositionMs, val(req.Body.Title))
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.AddBookmark404JSONResponse(errBody("book not found")), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.AddBookmark400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.AddBookmark201JSONResponse(bookmarkBody(b)), nil
}

// RemoveBookmark deletes one of the caller's bookmarks.
func (s *Server) RemoveBookmark(ctx context.Context, req apitypes.RemoveBookmarkRequestObject) (apitypes.RemoveBookmarkResponseObject, error) {
	err := s.Catalog.RemoveBookmark(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.RemoveBookmark404JSONResponse(errBody("bookmark not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.RemoveBookmark204Response{}, nil
}
