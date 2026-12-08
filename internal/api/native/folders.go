package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// ListFolders returns the folders inside a folder of a videos library.
func (s *Server) ListFolders(ctx context.Context, req apitypes.ListFoldersRequestObject) (apitypes.ListFoldersResponseObject, error) {
	folder := ""
	if req.Params.Folder != nil {
		folder = *req.Params.Folder
	}
	list, err := s.Catalog.Folders(ctx, req.Id, folder)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.ListFolders404JSONResponse(errBody("library not found")), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.ListFolders400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	out := apitypes.ListFolders200JSONResponse{Folders: make([]apitypes.Folder, len(list))}
	for i, f := range list {
		out.Folders[i] = apitypes.Folder{Name: f.Name, Folder: f.Path, Count: f.Count}
	}
	if isAdmin(ctx) {
		tags, err := s.Catalog.FolderTags(manage(ctx), req.Id, folder)
		if err != nil {
			return nil, err
		}
		out.Tags = &tags
	}
	return out, nil
}

// SetFolderTags replaces a folder's tags.
func (s *Server) SetFolderTags(ctx context.Context, req apitypes.SetFolderTagsRequestObject) (apitypes.SetFolderTagsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetFolderTags403JSONResponse(errBody(adminOnly)), nil
	}
	folder := ""
	if req.Params.Folder != nil {
		folder = *req.Params.Folder
	}
	tags, err := s.Catalog.SetFolderTags(manage(ctx), req.Id, folder, req.Body.Tags)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.SetFolderTags404JSONResponse(errBody("library not found")), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.SetFolderTags400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.SetFolderTags200JSONResponse{Tags: tags}, nil
}
