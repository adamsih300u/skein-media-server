package native

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
)

// The scanner operations let a scanner on another machine work without a
// database connection (ADR 0056). Each calls the Store that scans in this
// process use, so both paths behave the same.

func (s *Server) ScannerClaim(ctx context.Context, _ apitypes.ScannerClaimRequestObject) (apitypes.ScannerClaimResponseObject, error) {
	c, err := s.ScanStore.Claim(ctx)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return apitypes.ScannerClaim204Response{}, nil
	}
	return apitypes.ScannerClaim200JSONResponse(*c), nil
}

func (s *Server) ScannerHeartbeat(ctx context.Context, req apitypes.ScannerHeartbeatRequestObject) (apitypes.ScannerHeartbeatResponseObject, error) {
	if err := s.ScanStore.Heartbeat(ctx, req.JobId, *req.Body); err != nil {
		return nil, err
	}
	return apitypes.ScannerHeartbeat204Response{}, nil
}

func (s *Server) ScannerFinish(ctx context.Context, req apitypes.ScannerFinishRequestObject) (apitypes.ScannerFinishResponseObject, error) {
	if err := s.ScanStore.Finish(ctx, req.JobId, *req.Body); err != nil {
		return nil, err
	}
	return apitypes.ScannerFinish204Response{}, nil
}

func (s *Server) ScannerLibrary(ctx context.Context, req apitypes.ScannerLibraryRequestObject) (apitypes.ScannerLibraryResponseObject, error) {
	lib, err := s.ScanStore.Library(ctx, req.LibraryId)
	if errors.Is(err, pgx.ErrNoRows) {
		return apitypes.ScannerLibrary404JSONResponse(errBody("Library not found.")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerLibrary200JSONResponse(lib), nil
}

func (s *Server) ScannerItemStates(ctx context.Context, req apitypes.ScannerItemStatesRequestObject) (apitypes.ScannerItemStatesResponseObject, error) {
	items, err := s.ScanStore.Items(ctx, req.LibraryId)
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerItemStates200JSONResponse{Items: items}, nil
}

func (s *Server) ScannerExtraStates(ctx context.Context, req apitypes.ScannerExtraStatesRequestObject) (apitypes.ScannerExtraStatesResponseObject, error) {
	extras, err := s.ScanStore.Extras(ctx, req.LibraryId)
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerExtraStates200JSONResponse{Extras: extras}, nil
}

func (s *Server) ScannerOwners(ctx context.Context, req apitypes.ScannerOwnersRequestObject) (apitypes.ScannerOwnersResponseObject, error) {
	owners, err := s.ScanStore.Owners(ctx, req.LibraryId, media.ItemKind(req.Params.Kind))
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerOwners200JSONResponse{Owners: owners}, nil
}

func (s *Server) ScannerNfoStates(ctx context.Context, req apitypes.ScannerNfoStatesRequestObject) (apitypes.ScannerNfoStatesResponseObject, error) {
	rows, err := s.ScanStore.NfoStates(ctx, req.LibraryId, req.Body.Keys)
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerNfoStates200JSONResponse{Items: rows}, nil
}

func (s *Server) ScannerVideoNames(ctx context.Context, req apitypes.ScannerVideoNamesRequestObject) (apitypes.ScannerVideoNamesResponseObject, error) {
	rows, err := s.ScanStore.VideoNames(ctx, req.LibraryId)
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerVideoNames200JSONResponse{Videos: rows}, nil
}

func (s *Server) ScannerVideosWithoutPoster(ctx context.Context, req apitypes.ScannerVideosWithoutPosterRequestObject) (apitypes.ScannerVideosWithoutPosterResponseObject, error) {
	rows, err := s.ScanStore.WithoutPoster(ctx, req.LibraryId)
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerVideosWithoutPoster200JSONResponse{Videos: rows}, nil
}

func (s *Server) ScannerAlbumsWithoutCover(ctx context.Context, req apitypes.ScannerAlbumsWithoutCoverRequestObject) (apitypes.ScannerAlbumsWithoutCoverResponseObject, error) {
	ids, err := s.ScanStore.WithoutCover(ctx, req.LibraryId, req.Body.Ids)
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerAlbumsWithoutCover200JSONResponse{Ids: nonNilIDs(ids)}, nil
}

func (s *Server) ScannerTrackGroups(ctx context.Context, req apitypes.ScannerTrackGroupsRequestObject) (apitypes.ScannerTrackGroupsResponseObject, error) {
	ids, err := s.ScanStore.TrackGroups(ctx, req.LibraryId, req.Body.Ids)
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerTrackGroups200JSONResponse{Ids: nonNilIDs(ids)}, nil
}
