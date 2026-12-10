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

// GetCardImage serves a Continue watching card's picture by its tag.
func (s *Server) GetCardImage(ctx context.Context, req apitypes.GetCardImageRequestObject) (apitypes.GetCardImageResponseObject, error) {
	if s.Art == nil {
		return apitypes.GetCardImage404Response{}, nil
	}
	return tileResponse{art: s.Art, r: requestFrom(ctx), tag: req.Tag, width: val(req.Params.MaxWidth)}, nil
}

type tileResponse struct {
	art   *artwork.Service
	r     *http.Request
	tag   string
	width int
}

func (t tileResponse) VisitGetLibraryImageResponse(w http.ResponseWriter) error { return t.write(w) }

func (t tileResponse) VisitGetCardImageResponse(w http.ResponseWriter) error { return t.write(w) }

func (t tileResponse) write(w http.ResponseWriter) error {
	if !t.art.WriteTile(w, t.r, t.tag, t.width) {
		http.NotFound(w, t.r)
	}
	return nil
}
