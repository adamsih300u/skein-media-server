package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

const adminOnly = "admin only"

// ListLibraries lists every library with its latest scan.
func (s *Server) ListLibraries(ctx context.Context, _ apitypes.ListLibrariesRequestObject) (apitypes.ListLibrariesResponseObject, error) {
	libs, err := s.Catalog.Libraries(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListLibraries200JSONResponse, len(libs))
	for i, l := range libs {
		out[i] = libraryBody(l, isAdmin(ctx))
	}
	return out, nil
}

// CreateLibrary adds a library and queues its first scan.
func (s *Server) CreateLibrary(ctx context.Context, req apitypes.CreateLibraryRequestObject) (apitypes.CreateLibraryResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.CreateLibrary403JSONResponse(errBody(adminOnly)), nil
	}
	lib, err := s.Catalog.CreateLibrary(ctx, req.Body.Name, media.LibraryKind(req.Body.Kind), req.Body.Paths)
	if errors.Is(err, catalog.ErrInvalid) {
		return apitypes.CreateLibrary400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.CreateLibrary201JSONResponse(libraryBody(lib, true)), nil
}

// ScanLibrary queues a scan.
func (s *Server) ScanLibrary(ctx context.Context, req apitypes.ScanLibraryRequestObject) (apitypes.ScanLibraryResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ScanLibrary403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Catalog.RequestScan(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.ScanLibrary404JSONResponse(errBody("library not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.ScanLibrary202Response{}, nil
}

func libraryBody(l catalog.Library, admin bool) apitypes.Library {
	out := apitypes.Library{
		Id: l.ID, Name: l.Name, Kind: apitypes.LibraryKind(l.Kind), ItemCount: l.ItemCount, Paths: []string{},
	}
	if admin {
		out.Paths = l.Paths
	}
	if sc := l.Scan; sc != nil {
		out.Scan = &apitypes.ScanStatus{
			State: apitypes.ScanState(sc.State), FilesSeen: sc.FilesSeen, FilesProbed: sc.FilesProbed,
			FinishedAt: sc.FinishedAt,
		}
		if sc.Error != "" {
			out.Scan.Error = &sc.Error
		}
	}
	if a := l.Art; a != nil {
		out.Art = &apitypes.ArtStatus{
			State: apitypes.ScanState(a.State), ItemsDone: a.ItemsDone, ImagesSaved: a.ImagesSaved, FinishedAt: a.FinishedAt,
		}
		if a.Error != "" {
			out.Art.Error = &a.Error
		}
	}
	return out
}
