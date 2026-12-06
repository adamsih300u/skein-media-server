package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

func (s *Server) mixBody(ctx context.Context, v catalog.MixView) (apitypes.MixDetail, error) {
	tags, err := s.Art.Tags(ctx, v.Tracks)
	if err != nil {
		return apitypes.MixDetail{}, err
	}
	out := apitypes.MixDetail{Id: v.ID, Name: v.Name, Description: v.Description, Items: make([]apitypes.Item, len(v.Tracks))}
	for i, t := range v.Tracks {
		out.Items[i] = itemBody(t, tags[t.ID], v.UserData[t.ID])
	}
	return out, nil
}

// ListMixes lists the caller's mixes for today.
func (s *Server) ListMixes(ctx context.Context, _ apitypes.ListMixesRequestObject) (apitypes.ListMixesResponseObject, error) {
	list, err := s.Catalog.Mixes(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListMixes200JSONResponse, len(list))
	for i, m := range list {
		out[i] = apitypes.MixInfo{Id: m.ID, Name: m.Name, Description: m.Description}
	}
	return out, nil
}

// GetMix draws one of the caller's mixes.
func (s *Server) GetMix(ctx context.Context, req apitypes.GetMixRequestObject) (apitypes.GetMixResponseObject, error) {
	v, err := s.Catalog.Mix(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetMix404JSONResponse(errBody("mix not found")), nil
	}
	if err != nil {
		return nil, err
	}
	body, err := s.mixBody(ctx, v)
	return apitypes.GetMix200JSONResponse(body), err
}

// GetRadio draws music like an item the caller can see.
func (s *Server) GetRadio(ctx context.Context, req apitypes.GetRadioRequestObject) (apitypes.GetRadioResponseObject, error) {
	v, err := s.Catalog.Radio(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetRadio404JSONResponse(errBody("item not found")), nil
	}
	if err != nil {
		return nil, err
	}
	body, err := s.mixBody(ctx, v)
	return apitypes.GetRadio200JSONResponse(body), err
}
