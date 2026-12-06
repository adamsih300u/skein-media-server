package native

import (
	"context"
	"errors"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// ImportAudiobookshelf adds the caller's Audiobookshelf progress and bookmarks.
func (s *Server) ImportAudiobookshelf(ctx context.Context, req apitypes.ImportAudiobookshelfRequestObject) (apitypes.ImportAudiobookshelfResponseObject, error) {
	b := req.Body
	in := catalog.ABSImport{Paths: b.Paths}
	for _, p := range val(b.Progress) {
		rec := catalog.ABSProgress{ItemID: p.ItemId, CurrentSec: p.CurrentTime, Finished: val(p.IsFinished)}
		if ms := val(p.LastUpdate); ms > 0 {
			rec.LastUpdated = time.UnixMilli(ms)
		}
		in.Progress = append(in.Progress, rec)
	}
	for _, m := range val(b.Bookmarks) {
		in.Bookmarks = append(in.Bookmarks, catalog.ABSBookmark{ItemID: m.ItemId, TimeSec: m.Time, Title: val(m.Title)})
	}
	r, err := s.Catalog.ImportAudiobookshelf(ctx, in)
	if errors.Is(err, catalog.ErrInvalid) {
		return apitypes.ImportAudiobookshelf400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.ImportAudiobookshelf200JSONResponse{
		Matched: r.Matched, Unmatched: r.Unmatched, Positions: r.Positions, Kept: r.Kept, Bookmarks: r.Bookmarks,
	}, nil
}
