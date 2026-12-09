package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// GetPerson returns one credited person.
func (s *Server) GetPerson(ctx context.Context, req apitypes.GetPersonRequestObject) (apitypes.GetPersonResponseObject, error) {
	p, err := s.Catalog.Person(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetPerson404JSONResponse(errBody("person not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetPerson200JSONResponse{Id: p.ID, Name: p.Name}, nil
}

// linkCast sets each cast member's id, so a client can open their titles.
func (s *Server) linkCast(ctx context.Context, m *apitypes.ItemMetadata) error {
	if m == nil || len(m.Cast) == 0 {
		return nil
	}
	names := make([]string, len(m.Cast))
	for i, p := range m.Cast {
		names[i] = p.Name
	}
	ids, err := s.Catalog.PersonIDs(ctx, names)
	if err != nil {
		return err
	}
	for i, p := range m.Cast {
		if id, ok := ids[catalog.PersonKey(p.Name)]; ok {
			m.Cast[i].Id = &id
		}
	}
	return nil
}
