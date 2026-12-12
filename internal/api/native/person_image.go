package native

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/personjobs"
)

// GetPersonImage serves a person's photo.
func (s *Server) GetPersonImage(ctx context.Context, req apitypes.GetPersonImageRequestObject) (apitypes.GetPersonImageResponseObject, error) {
	if s.People == nil {
		return apitypes.GetPersonImage404Response{}, nil
	}
	return photoResponse{svc: s.People, r: requestFrom(ctx), id: req.Id, tagged: req.Params.Tag != nil && *req.Params.Tag != ""}, nil
}

// photoResponse writes the file itself, so ETag and 304 handling are net/http's.
type photoResponse struct {
	svc    *personjobs.Service
	r      *http.Request
	id     uuid.UUID
	tagged bool
}

func (p photoResponse) VisitGetPersonImageResponse(w http.ResponseWriter) error {
	p.svc.Serve(w, p.r, p.id, p.tagged)
	return nil
}
