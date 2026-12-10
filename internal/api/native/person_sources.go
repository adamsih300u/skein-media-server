package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/personsrc"
)

// GetPersonSources shows where photos and bios come from.
func (s *Server) GetPersonSources(ctx context.Context, _ apitypes.GetPersonSourcesRequestObject) (apitypes.GetPersonSourcesResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetPersonSources403JSONResponse(errBody(adminOnly)), nil
	}
	body, err := s.personSourcesBody(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetPersonSources200JSONResponse(body), nil
}

// SavePersonSources turns sources on or off and sets the lookup scope.
func (s *Server) SavePersonSources(ctx context.Context, req apitypes.SavePersonSourcesRequestObject) (apitypes.SavePersonSourcesResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SavePersonSources403JSONResponse(errBody(adminOnly)), nil
	}
	set, err := s.PersonSources.Get(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body != nil {
		if req.Body.Sources != nil {
			for _, st := range *req.Body.Sources {
				set.Enabled[personsrc.Source(st.Name)] = st.Enabled
			}
		}
		if req.Body.Scope != nil {
			set.Scope = personsrc.Scope(*req.Body.Scope)
		}
	}
	err = s.PersonSources.Set(ctx, set)
	if errors.Is(err, personsrc.ErrInvalid) {
		return apitypes.SavePersonSources400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	body, err := s.personSourcesBody(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.SavePersonSources200JSONResponse(body), nil
}

func (s *Server) personSourcesBody(ctx context.Context) (apitypes.PersonSources, error) {
	set, err := s.PersonSources.Get(ctx)
	if err != nil {
		return apitypes.PersonSources{}, err
	}
	pending, err := s.PersonSources.Pending(ctx)
	if err != nil {
		return apitypes.PersonSources{}, err
	}
	out := apitypes.PersonSources{Scope: apitypes.PersonScope(set.Scope), Pending: pending,
		Sources: make([]apitypes.PersonSourceState, len(personsrc.All))}
	for i, src := range personsrc.All {
		out.Sources[i] = apitypes.PersonSourceState{Name: apitypes.PersonSource(src), Enabled: set.On(src)}
	}
	return out, nil
}
