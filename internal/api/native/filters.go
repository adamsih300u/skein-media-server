package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// ListFilters returns what the Genre panel holds for a list (ADR 0093).
func (s *Server) ListFilters(ctx context.Context, req apitypes.ListFiltersRequestObject) (apitypes.ListFiltersResponseObject, error) {
	f, err := s.Catalog.Filters(ctx, catalog.Query{LibraryID: req.Params.LibraryId, CollectionID: req.Params.CollectionId})
	if err != nil {
		return nil, err
	}
	out := apitypes.ListFilters200JSONResponse{
		Genres:      make([]apitypes.GenreCount, len(f.Genres)),
		Collections: make([]apitypes.CollectionCount, len(f.Collections)),
	}
	for i, g := range f.Genres {
		out.Genres[i] = apitypes.GenreCount{Name: g.Name, Count: g.Count}
	}
	for i, c := range f.Collections {
		out.Collections[i] = apitypes.CollectionCount{Id: c.ID, Name: c.Name, Count: c.Count}
	}
	return out, nil
}
