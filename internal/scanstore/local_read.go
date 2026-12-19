package scanstore

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

func (s *Local) Items(ctx context.Context, lib uuid.UUID) ([]apitypes.ScannerItemState, error) {
	rows, err := s.q.ListItemStates(ctx, lib)
	out := make([]apitypes.ScannerItemState, 0, len(rows))
	for _, r := range rows {
		out = append(out, apitypes.ScannerItemState{
			Id: r.ID, Kind: apitypes.ItemKind(r.Kind), Key: r.Key, SizeBytes: r.SizeBytes, Mtime: r.Mtime,
			ParentIndexNumber: r.ParentIndexNumber, IndexNumber: r.IndexNumber,
		})
	}
	return out, err
}

func (s *Local) Extras(ctx context.Context, lib uuid.UUID) ([]apitypes.ScannerExtraState, error) {
	rows, err := s.q.ListExtraStates(ctx, lib)
	out := make([]apitypes.ScannerExtraState, 0, len(rows))
	for _, r := range rows {
		out = append(out, apitypes.ScannerExtraState{Id: r.ID, ParentId: r.ParentID, Key: r.Key, SizeBytes: r.SizeBytes, Mtime: r.Mtime})
	}
	return out, err
}

func (s *Local) Owners(ctx context.Context, lib uuid.UUID, kind media.ItemKind) ([]apitypes.ScannerOwner, error) {
	rows, err := s.q.FileOwners(ctx, dbq.FileOwnersParams{LibraryID: lib, Kind: kind})
	out := make([]apitypes.ScannerOwner, 0, len(rows))
	for _, r := range rows {
		out = append(out, apitypes.ScannerOwner{Key: r.Key, ParentId: r.ParentID, SeriesId: r.SeriesID})
	}
	return out, err
}

func (s *Local) NfoStates(ctx context.Context, lib uuid.UUID, keys []string) ([]apitypes.ScannerNfoState, error) {
	rows, err := s.q.ItemsNFOState(ctx, dbq.ItemsNFOStateParams{LibraryID: lib, Keys: keys})
	out := make([]apitypes.ScannerNfoState, 0, len(rows))
	for _, r := range rows {
		out = append(out, apitypes.ScannerNfoState{Id: r.ID, Key: r.Key, ProviderIds: r.ProviderIds, NfoAt: r.NfoAt})
	}
	return out, err
}

func (s *Local) VideoNames(ctx context.Context, lib uuid.UUID) ([]apitypes.ScannerVideoName, error) {
	rows, err := s.q.VideoNames(ctx, lib)
	if err != nil {
		return nil, err
	}
	out := make([]apitypes.ScannerVideoName, 0, len(rows))
	for _, r := range rows {
		var meta media.Metadata
		if len(r.Nfo) > 0 {
			if err := json.Unmarshal(r.Nfo, &meta); err != nil {
				return nil, err
			}
		}
		out = append(out, apitypes.ScannerVideoName{Id: r.ID, Path: r.Path, Name: r.Name, SortName: r.SortName, Year: r.Year, Nfo: meta})
	}
	return out, nil
}

func (s *Local) WithoutPoster(ctx context.Context, lib uuid.UUID) ([]apitypes.ScannerPosterCandidate, error) {
	rows, err := s.q.VideosWithoutPoster(ctx, lib)
	out := make([]apitypes.ScannerPosterCandidate, 0, len(rows))
	for _, r := range rows {
		out = append(out, apitypes.ScannerPosterCandidate{Id: r.ID, Path: r.Path, DurationMs: r.DurationMs})
	}
	return out, err
}

func (s *Local) WithoutCover(ctx context.Context, _ uuid.UUID, ids []uuid.UUID) ([]uuid.UUID, error) {
	return s.q.AlbumsWithoutCover(ctx, ids)
}

func (s *Local) TrackGroups(ctx context.Context, _ uuid.UUID, tracks []uuid.UUID) ([]uuid.UUID, error) {
	return s.q.TrackGroups(ctx, tracks)
}
