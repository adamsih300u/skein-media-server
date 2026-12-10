package native

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/scanstore"
)

func nonNilIDs(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return []uuid.UUID{}
	}
	return ids
}

func badBatch(err error) apitypes.ErrorJSONResponse {
	return apitypes.ErrorJSONResponse(errBody(err.Error()))
}

func (s *Server) ScannerWriteBatch(ctx context.Context, req apitypes.ScannerWriteBatchRequestObject) (apitypes.ScannerWriteBatchResponseObject, error) {
	ids, err := s.ScanStore.WriteBatch(ctx, req.LibraryId, *req.Body)
	if errors.Is(err, scanstore.ErrBatch) {
		return apitypes.ScannerWriteBatch400JSONResponse{ErrorJSONResponse: badBatch(err)}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerWriteBatch200JSONResponse{FolderIds: ids}, nil
}

func (s *Server) ScannerWriteExtras(ctx context.Context, req apitypes.ScannerWriteExtrasRequestObject) (apitypes.ScannerWriteExtrasResponseObject, error) {
	err := s.ScanStore.WriteExtras(ctx, req.LibraryId, *req.Body)
	if errors.Is(err, scanstore.ErrBatch) {
		return apitypes.ScannerWriteExtras400JSONResponse{ErrorJSONResponse: badBatch(err)}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerWriteExtras204Response{}, nil
}

func (s *Server) ScannerRemove(ctx context.Context, req apitypes.ScannerRemoveRequestObject) (apitypes.ScannerRemoveResponseObject, error) {
	n, err := s.ScanStore.Remove(ctx, req.LibraryId, *req.Body)
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerRemove200JSONResponse{Removed: n}, nil
}

func (s *Server) ScannerMove(ctx context.Context, req apitypes.ScannerMoveRequestObject) (apitypes.ScannerMoveResponseObject, error) {
	if err := s.ScanStore.Move(ctx, req.LibraryId, req.Body.Moves); err != nil {
		return nil, err
	}
	return apitypes.ScannerMove204Response{}, nil
}

func (s *Server) ScannerWriteImages(ctx context.Context, req apitypes.ScannerWriteImagesRequestObject) (apitypes.ScannerWriteImagesResponseObject, error) {
	if err := s.ScanStore.WriteImages(ctx, req.LibraryId, *req.Body); err != nil {
		return nil, err
	}
	return apitypes.ScannerWriteImages204Response{}, nil
}

func (s *Server) ScannerWriteNfo(ctx context.Context, req apitypes.ScannerWriteNfoRequestObject) (apitypes.ScannerWriteNfoResponseObject, error) {
	if err := s.ScanStore.WriteNfo(ctx, req.LibraryId, req.Body.Documents); err != nil {
		return nil, err
	}
	return apitypes.ScannerWriteNfo204Response{}, nil
}

func (s *Server) ScannerSetNames(ctx context.Context, req apitypes.ScannerSetNamesRequestObject) (apitypes.ScannerSetNamesResponseObject, error) {
	if err := s.ScanStore.SetNames(ctx, req.LibraryId, req.Body.Names); err != nil {
		return nil, err
	}
	return apitypes.ScannerSetNames204Response{}, nil
}

func (s *Server) ScannerRefresh(ctx context.Context, req apitypes.ScannerRefreshRequestObject) (apitypes.ScannerRefreshResponseObject, error) {
	if err := s.ScanStore.Refresh(ctx, req.LibraryId, *req.Body); err != nil {
		return nil, err
	}
	return apitypes.ScannerRefresh204Response{}, nil
}

func (s *Server) ScannerPutCover(ctx context.Context, req apitypes.ScannerPutCoverRequestObject) (apitypes.ScannerPutCoverResponseObject, error) {
	err := s.ScanStore.PutCover(ctx, req.ItemId, string(req.Params.Ext), req.Body)
	if errors.Is(err, scanstore.ErrBatch) {
		return apitypes.ScannerPutCover400JSONResponse{ErrorJSONResponse: badBatch(err)}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.ScannerPutCover204Response{}, nil
}
