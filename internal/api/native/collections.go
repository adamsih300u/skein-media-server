package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/libtile"
)

const noCollection = "collection not found"

// ListCollections lists the collections the caller can see. An admin passing
// manage=true gets every collection with its tag.
func (s *Server) ListCollections(ctx context.Context, req apitypes.ListCollectionsRequestObject) (apitypes.ListCollectionsResponseObject, error) {
	managing := val(req.Params.Manage) && isAdmin(ctx)
	load := s.Catalog.Collections
	if managing {
		load = s.Catalog.AllCollections
	}
	list, err := load(ctx)
	if err != nil {
		return nil, err
	}
	tiles, err := libtile.Maker{Art: s.Art, Appearance: s.Appearance}.CollectionTags(ctx, list)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListCollections200JSONResponse, len(list))
	for i, c := range list {
		out[i] = collectionBody(c, managing, tiles[c.ID])
	}
	return out, nil
}

// CreateCollection makes a collection from a tag.
func (s *Server) CreateCollection(ctx context.Context, req apitypes.CreateCollectionRequestObject) (apitypes.CreateCollectionResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.CreateCollection403JSONResponse(errBody(adminOnly)), nil
	}
	c, err := s.Catalog.SaveCollection(ctx, nil, req.Body.Name, req.Body.Tag)
	if errors.Is(err, catalog.ErrInvalid) {
		return apitypes.CreateCollection400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.CreateCollection201JSONResponse(collectionBody(c, true, "")), nil
}

// UpdateCollection changes a collection's name or tag.
func (s *Server) UpdateCollection(ctx context.Context, req apitypes.UpdateCollectionRequestObject) (apitypes.UpdateCollectionResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.UpdateCollection403JSONResponse(errBody(adminOnly)), nil
	}
	c, err := s.Catalog.SaveCollection(ctx, &req.Id, req.Body.Name, req.Body.Tag)
	switch {
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.UpdateCollection400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.UpdateCollection404JSONResponse(errBody(noCollection)), nil
	case err != nil:
		return nil, err
	}
	return apitypes.UpdateCollection200JSONResponse(collectionBody(c, true, "")), nil
}

// DeleteCollection deletes a collection and leaves its titles alone.
func (s *Server) DeleteCollection(ctx context.Context, req apitypes.DeleteCollectionRequestObject) (apitypes.DeleteCollectionResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.DeleteCollection403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Catalog.DeleteCollection(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.DeleteCollection404JSONResponse(errBody(noCollection)), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.DeleteCollection204Response{}, nil
}

// ListCollectionTags lists the tags a collection can use.
func (s *Server) ListCollectionTags(ctx context.Context, _ apitypes.ListCollectionTagsRequestObject) (apitypes.ListCollectionTagsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ListCollectionTags403JSONResponse(errBody(adminOnly)), nil
	}
	list, err := s.Catalog.TitleTags(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListCollectionTags200JSONResponse, len(list))
	for i, t := range list {
		out[i] = apitypes.TagCount{Tag: t.Tag, Count: int(t.Count)}
	}
	return out, nil
}

func collectionBody(c catalog.Collection, managing bool, imageTag string) apitypes.Collection {
	out := apitypes.Collection{Id: c.ID, Name: c.Name, ItemCount: c.ItemCount, ImageTag: imageTag}
	if managing {
		out.Tag = &c.Tag
	}
	return out
}
