package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

func seriesBody(s catalog.SeriesSummary) apitypes.SeriesSummary {
	return apitypes.SeriesSummary{Id: s.ID, Name: s.Name, BookCount: s.BookCount, CoverBookId: s.CoverBookID}
}

// ListBookSeries lists a library's audiobook series that the caller can see.
func (s *Server) ListBookSeries(ctx context.Context, req apitypes.ListBookSeriesRequestObject) (apitypes.ListBookSeriesResponseObject, error) {
	list, err := s.Catalog.BookSeriesList(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListBookSeries200JSONResponse, len(list))
	for i, e := range list {
		out[i] = seriesBody(e)
	}
	return out, nil
}

// GetBookSeries returns one series; one with nothing visible is a 404.
func (s *Server) GetBookSeries(ctx context.Context, req apitypes.GetBookSeriesRequestObject) (apitypes.GetBookSeriesResponseObject, error) {
	e, err := s.Catalog.BookSeries(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetBookSeries404JSONResponse(errBody("no such series")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetBookSeries200JSONResponse(seriesBody(e)), nil
}
