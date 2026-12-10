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
	return apitypes.GetPerson200JSONResponse(personDetail(p)), nil
}

// PatchPerson saves an admin's bio, or hands it back to the lookup job.
func (s *Server) PatchPerson(ctx context.Context, req apitypes.PatchPersonRequestObject) (apitypes.PatchPersonResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.PatchPerson403JSONResponse(errBody(adminOnly)), nil
	}
	if req.Body == nil || (req.Body.Bio == nil && req.Body.Unlock == nil) {
		return apitypes.PatchPerson400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody("Send a bio or unlock."))}, nil
	}
	unlock := req.Body.Unlock != nil && *req.Body.Unlock
	err := s.Catalog.SetPersonBio(ctx, req.Id, req.Body.Bio, unlock)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.PatchPerson404JSONResponse(errBody("person not found")), nil
	}
	if err != nil {
		return nil, err
	}
	p, err := s.Catalog.Person(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return apitypes.PatchPerson200JSONResponse(personDetail(p)), nil
}

func personDetail(p catalog.Person) apitypes.PersonDetail {
	out := apitypes.PersonDetail{Id: p.ID, Name: p.Name, BioLocked: p.BioLocked, Roles: p.Roles}
	if p.BirthYear != 0 {
		out.BirthYear = &p.BirthYear
	}
	if p.Bio != "" {
		out.Bio = &p.Bio
		out.BioSource = bioSource(p.BioSource)
	}
	if p.ImageTag != "" {
		out.ImageTag = &p.ImageTag
	}
	return out
}

func bioSource(b catalog.BioSource) *apitypes.PersonBioSource {
	if b.Name == "" {
		return nil
	}
	out := &apitypes.PersonBioSource{Name: b.Name, Url: b.URL}
	if b.Licence != "" {
		out.Licence = &b.Licence
	}
	return out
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
