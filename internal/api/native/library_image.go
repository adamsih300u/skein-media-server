package native

import (
	"context"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/artwork"
)

// GetLibraryImage serves a library's tile picture by its tag.
func (s *Server) GetLibraryImage(ctx context.Context, req apitypes.GetLibraryImageRequestObject) (apitypes.GetLibraryImageResponseObject, error) {
	if s.Art == nil {
		return apitypes.GetLibraryImage404Response{}, nil
	}
	return tileResponse{art: s.Art, r: requestFrom(ctx), tag: req.Tag, width: val(req.Params.MaxWidth)}, nil
}

type tileResponse struct {
	art   *artwork.Service
	r     *http.Request
	tag   string
	width int
}

func (t tileResponse) VisitGetLibraryImageResponse(w http.ResponseWriter) error {
	if !t.art.WriteTile(w, t.r, t.tag, t.width) {
		http.NotFound(w, t.r)
	}
	return nil
}
