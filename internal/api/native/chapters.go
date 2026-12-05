package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// ListChapters returns the chapter marks of a file. The catalog read applies
// row-level security, so a hidden item is a 404 here too.
func (s *Server) ListChapters(ctx context.Context, req apitypes.ListChaptersRequestObject) (apitypes.ListChaptersResponseObject, error) {
	missing := apitypes.ListChapters404JSONResponse(errBody("no such item"))
	if book, err := s.Catalog.BookChapters(ctx, req.Id); err == nil {
		out := make(apitypes.ListChapters200JSONResponse, len(book))
		for i, c := range book {
			out[i] = apitypes.Chapter{StartMs: c.StartMs, Title: c.Title}
		}
		return out, nil
	} else if !errors.Is(err, catalog.ErrNotFound) {
		return nil, err
	}
	if s.Transcode == nil {
		return apitypes.ListChapters200JSONResponse{}, nil
	}
	f, err := s.Catalog.File(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return missing, nil
	}
	if err != nil {
		return nil, err
	}
	marks, err := s.Transcode.Chapters(ctx, f.Path)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListChapters200JSONResponse, len(marks))
	for i, c := range marks {
		out[i] = apitypes.Chapter{StartMs: c.StartMs, Title: c.Title}
	}
	return out, nil
}
