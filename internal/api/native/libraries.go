package native

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/dirbrowse"
	"github.com/adamsih300u/skein/internal/libtile"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/userlook"
)

const adminOnly = "admin only"

// ListLibraries lists the caller's libraries with their latest scan. An admin
// passing manage=true gets every library, for the admin screens.
func (s *Server) ListLibraries(ctx context.Context, req apitypes.ListLibrariesRequestObject) (apitypes.ListLibrariesResponseObject, error) {
	managing := req.Params.Manage != nil && *req.Params.Manage
	if managing {
		ctx = manage(ctx)
	}
	load := s.ownLibraries
	if managing {
		load = s.Catalog.Libraries
	}
	libs, err := load(ctx)
	if err != nil {
		return nil, err
	}
	var rows map[uuid.UUID]bool
	if !managing {
		if libs, rows, err = userlook.Visible(ctx, s.Auth, libs); err != nil {
			return nil, err
		}
	}
	tags, err := libtile.Maker{Art: s.Art, Appearance: s.Appearance}.Tags(ctx, libs)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListLibraries200JSONResponse, len(libs))
	for i, l := range libs {
		out[i] = libraryBody(l, isAdmin(ctx), tags[l.ID])
		if rows != nil {
			out[i].HomeRow = rows[l.ID] && l.Kind != media.Collections
		}
	}
	return out, nil
}

// ownLibraries is the caller's libraries plus Collections, when they can see
// one and their client knows that kind.
func (s *Server) ownLibraries(ctx context.Context) ([]catalog.Library, error) {
	libs, err := s.Catalog.Libraries(ctx)
	if err != nil || !clientSpeaks(ctx, collectionsLevel) {
		return libs, err
	}
	return s.Catalog.WithCollections(ctx, libs)
}

// CreateLibrary adds a library and queues its first scan.
func (s *Server) CreateLibrary(ctx context.Context, req apitypes.CreateLibraryRequestObject) (apitypes.CreateLibraryResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.CreateLibrary403JSONResponse(errBody(adminOnly)), nil
	}
	for _, p := range req.Body.Paths {
		if err := dirbrowse.Check(p); err != nil {
			return apitypes.CreateLibrary400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
		}
	}
	lib, err := s.Catalog.CreateLibrary(manage(ctx), req.Body.Name, media.LibraryKind(req.Body.Kind), req.Body.Paths)
	if errors.Is(err, catalog.ErrInvalid) {
		return apitypes.CreateLibrary400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.CreateLibrary201JSONResponse(libraryBody(lib, true, "")), nil
}

// ScanLibrary queues a scan.
func (s *Server) ScanLibrary(ctx context.Context, req apitypes.ScanLibraryRequestObject) (apitypes.ScanLibraryResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ScanLibrary403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Catalog.RequestScan(manage(ctx), req.Id, 0)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.ScanLibrary404JSONResponse(errBody("library not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.ScanLibrary202Response{}, nil
}

func libraryBody(l catalog.Library, admin bool, imageTag string) apitypes.Library {
	out := apitypes.Library{
		Id: l.ID, Name: l.Name, Kind: apitypes.LibraryKind(l.Kind), ItemCount: l.ItemCount, Paths: []string{},
		ImageTag: imageTag,
		HomeRow:  userlook.DefaultRow(l),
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
