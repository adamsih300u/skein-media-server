package scanstore

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// maxCoverBytes bounds an uploaded cover.
const maxCoverBytes = 32 << 20

func (s *Local) WriteExtras(ctx context.Context, lib uuid.UUID, w apitypes.ScannerExtraWrite) error {
	if len(w.Upsert) > MaxBatchItems {
		return fmt.Errorf("%w: at most %d extras", ErrBatch, MaxBatchItems)
	}
	if len(w.Upsert) > 0 {
		params := make([]dbq.UpsertExtraParams, 0, len(w.Upsert))
		for _, x := range w.Upsert {
			params = append(params, dbq.UpsertExtraParams{
				ID: x.Id, LibraryID: lib, ParentID: x.ParentId, Kind: media.ExtraKind(x.Kind), Key: x.Key, Path: x.Path,
				Name: x.Name, SizeBytes: x.SizeBytes, Mtime: x.Mtime, DurationMs: x.DurationMs,
				Container: x.Container, Width: x.Width, Height: x.Height, Streams: x.Streams,
			})
		}
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			return execBatch(s.q.WithTx(tx).UpsertExtra(ctx, params).Exec)
		})
		if err != nil {
			return err
		}
	}
	if len(w.RemoveIds) > 0 {
		_, err := s.q.DeleteExtras(ctx, w.RemoveIds)
		return err
	}
	return nil
}

func (s *Local) Remove(ctx context.Context, lib uuid.UUID, r apitypes.ScannerRemove) (int64, error) {
	var removed int64
	if len(r.ItemIds) > 0 {
		n, err := s.q.DeleteItems(ctx, r.ItemIds)
		if err != nil {
			return 0, err
		}
		removed = n
	}
	for _, k := range r.EmptyKinds {
		if _, err := s.q.DeleteEmptyFolders(ctx, dbq.DeleteEmptyFoldersParams{LibraryID: lib, Kind: kindOf(k)}); err != nil {
			return removed, err
		}
	}
	return removed, nil
}

func (s *Local) Move(ctx context.Context, _ uuid.UUID, moves []apitypes.ScannerMove) error {
	for _, m := range moves {
		if err := s.q.MoveItem(ctx, dbq.MoveItemParams{ID: m.Id, Key: m.Key}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Local) WriteImages(ctx context.Context, lib uuid.UUID, in apitypes.ScannerImages) error {
	params := make([]dbq.UpsertLocalImageParams, 0, len(in.Images))
	for _, im := range in.Images {
		params = append(params, dbq.UpsertLocalImageParams{
			ItemID: im.ItemId, Kind: media.ImageKind(im.Kind), Idx: 0, Path: im.Path, PreferLocal: im.PreferLocal,
		})
	}
	if err := execBatch(s.q.UpsertLocalImage(ctx, params).Exec); err != nil {
		return err
	}
	_, err := s.q.DeleteStaleLocalImages(ctx, dbq.DeleteStaleLocalImagesParams{LibraryID: lib, Keep: nonNil(in.Keep)})
	return err
}

func (s *Local) WriteNfo(ctx context.Context, lib uuid.UUID, docs []apitypes.ScannerNfoDocument) error {
	meta := make([]dbq.UpsertNFOMetadataParams, 0, len(docs))
	var ids []dbq.SetProviderIDsParams
	for _, d := range docs {
		meta = append(meta, dbq.UpsertNFOMetadataParams{ItemID: d.ItemId, LibraryID: lib, Nfo: d.Nfo})
		if d.ProviderIds != nil {
			ids = append(ids, dbq.SetProviderIDsParams{ID: d.ItemId, ProviderIds: *d.ProviderIds})
		}
	}
	if err := execBatch(s.q.UpsertNFOMetadata(ctx, meta).Exec); err != nil {
		return err
	}
	return execBatch(s.q.SetProviderIDs(ctx, ids).Exec)
}

func (s *Local) SetNames(ctx context.Context, _ uuid.UUID, names []apitypes.ScannerName) error {
	for _, n := range names {
		err := s.q.SetScannedName(ctx, dbq.SetScannedNameParams{ID: n.Id, Name: n.Name, SortName: n.SortName, Year: n.Year})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Local) Refresh(ctx context.Context, lib uuid.UUID, r apitypes.ScannerRefresh) error {
	for _, step := range r.Steps {
		var err error
		switch step {
		case StepTags:
			err = s.q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: lib})
		case StepBookDurations:
			err = s.q.RefreshBookDurations(ctx, lib)
		case StepEmptyBookSeries:
			_, err = s.q.DeleteEmptyBookSeries(ctx, lib)
		case StepGroupGenres:
			if r.ItemIds != nil {
				err = s.q.RefreshGroupGenres(ctx, *r.ItemIds)
			}
		case StepQueueArt:
			err = s.q.EnqueueArt(ctx, dbq.EnqueueArtParams{LibraryID: lib})
		case StepGroupVersions:
			_, err = s.q.GroupVersions(ctx, lib)
		default:
			err = fmt.Errorf("%w: unknown step %q", ErrBatch, step)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", step, err)
		}
	}
	return nil
}

// PutCover stores the image under the data folder and points the item at it.
func (s *Local) PutCover(ctx context.Context, item uuid.UUID, ext string, image io.Reader) error {
	if ext != "jpg" && ext != "png" {
		return fmt.Errorf("%w: cover type %q", ErrBatch, ext)
	}
	dest := artwork.CentralPath(s.dataDir, item, media.ImagePrimary, 0, "."+ext)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	part := dest + ".part"
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(image, maxCoverBytes+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxCoverBytes {
		err = fmt.Errorf("%w: cover over %d bytes", ErrBatch, maxCoverBytes)
	}
	if err == nil {
		err = os.Rename(part, dest)
	}
	if err != nil {
		_ = os.Remove(part)
		return err
	}
	return s.q.InsertEmbeddedCover(ctx, dbq.InsertEmbeddedCoverParams{ItemID: item, Path: dest})
}
