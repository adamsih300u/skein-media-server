package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/dirbrowse"
)

// BrowseServerFolders lists the folders inside a folder on the server, for
// the folder picker (ADR 0071). Admin only; it never lists files.
func (s *Server) BrowseServerFolders(ctx context.Context, req apitypes.BrowseServerFoldersRequestObject) (apitypes.BrowseServerFoldersResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.BrowseServerFolders403JSONResponse(errBody(adminOnly)), nil
	}
	path := ""
	if req.Params.Path != nil {
		path = *req.Params.Path
	}
	list, err := dirbrowse.List(path)
	if errors.Is(err, dirbrowse.ErrInvalid) {
		return apitypes.BrowseServerFolders400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	out := apitypes.BrowseServerFolders200JSONResponse{Path: list.Path, Folders: make([]apitypes.ServerFolder, len(list.Folders))}
	if list.Parent != "" {
		out.Parent = &list.Parent
	}
	for i, f := range list.Folders {
		out.Folders[i] = apitypes.ServerFolder{Name: f.Name, Path: f.Path}
	}
	return out, nil
}
