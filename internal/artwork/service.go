package artwork

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/singleflight"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// ErrNoImage means the item has no image of that kind, even inherited.
var ErrNoImage = errors.New("no image")

// inherit lists the kinds an item borrows from its series when it has none
// of its own, the way Jellyfin clients expect.
var inherit = map[media.ItemKind][]media.ImageKind{
	media.Season:  {media.ImagePrimary, media.ImageBackdrop, media.ImageLogo, media.ImageArt, media.ImageBanner, media.ImageThumb},
	media.Episode: {media.ImageBackdrop, media.ImageLogo, media.ImageArt},
}

// Service resolves and serves item images. Native and Jellyfin endpoints
// share it.
type Service struct {
	pool     *pgxpool.Pool
	q        *dbq.Queries
	cacheDir string
	flight   singleflight.Group
	slots    chan struct{} // bounds concurrent resizes
	posters  *posterCache
}

// NewService serves images, caching resized copies under cacheRoot/images (ADR 0059).
func NewService(pool *pgxpool.Pool, cacheRoot string) *Service {
	return &Service{
		pool: pool, q: dbq.New(pool), cacheDir: filepath.Join(cacheRoot, "images"),
		slots: make(chan struct{}, runtime.NumCPU()), posters: newPosterCache(),
	}
}

// Image is one chosen image.
type Image = dbq.ItemImage

// Tag versions an image: it changes whenever the image is replaced, so
// clients may cache a tagged URL forever.
func Tag(img Image) string {
	sum := sha256.Sum256([]byte(img.Path + "|" + strconv.FormatInt(img.UpdatedAt.UnixNano(), 10)))
	return hex.EncodeToString(sum[:8])
}

// resolve finds an item's image, falling back to its series.
func (s *Service) resolve(ctx context.Context, id uuid.UUID, kind media.ImageKind, idx int) (Image, error) {
	img, err := s.q.GetImage(ctx, dbq.GetImageParams{ItemID: id, Kind: kind, Idx: int32(idx)})
	if err == nil || !errors.Is(err, pgx.ErrNoRows) {
		return img, err
	}
	it, err := s.q.GetItem(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return img, ErrNoImage
	}
	if err != nil {
		return img, err
	}
	if it.SeriesID == nil || !inherits(it.Kind, kind) {
		return img, ErrNoImage
	}
	img, err = s.q.GetImage(ctx, dbq.GetImageParams{ItemID: *it.SeriesID, Kind: kind, Idx: int32(idx)})
	if errors.Is(err, pgx.ErrNoRows) {
		return img, ErrNoImage
	}
	return img, err
}

func inherits(item media.ItemKind, kind media.ImageKind) bool {
	for _, k := range inherit[item] {
		if k == kind {
			return true
		}
	}
	return false
}

// Tags returns, per item, the tag of each image kind it shows (its own or
// inherited from its series), in one query.
func (s *Service) Tags(ctx context.Context, items []dbq.Item) (map[uuid.UUID]map[media.ImageKind]string, error) {
	ids := make([]uuid.UUID, 0, len(items)*2)
	for _, it := range items {
		ids = append(ids, it.ID)
		if it.SeriesID != nil {
			ids = append(ids, *it.SeriesID)
		}
	}
	out := make(map[uuid.UUID]map[media.ImageKind]string, len(items))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.ImagesForItems(ctx, ids)
	if err != nil {
		return nil, err
	}
	own := map[uuid.UUID]map[media.ImageKind]string{}
	for _, r := range rows {
		if r.Idx != 0 {
			continue
		}
		if own[r.ItemID] == nil {
			own[r.ItemID] = map[media.ImageKind]string{}
		}
		own[r.ItemID][r.Kind] = Tag(r)
	}
	for _, it := range items {
		tags := map[media.ImageKind]string{}
		for k, t := range own[it.ID] {
			tags[k] = t
		}
		if it.SeriesID != nil {
			for _, k := range inherit[it.Kind] {
				if t, ok := own[*it.SeriesID][k]; ok && tags[k] == "" {
					tags[k] = t
				}
			}
		}
		out[it.ID] = tags
	}
	return out, nil
}

// List returns an item's own images.
func (s *Service) List(ctx context.Context, id uuid.UUID) ([]Image, error) {
	return s.q.ListImages(ctx, id)
}

// SetLocked locks or unlocks an image so refreshes leave it alone.
func (s *Service) SetLocked(ctx context.Context, id uuid.UUID, kind media.ImageKind, idx int, locked bool) error {
	n, err := s.q.SetImageLock(ctx, dbq.SetImageLockParams{ItemID: id, Kind: kind, Idx: int32(idx), Locked: locked})
	if err == nil && n == 0 {
		return ErrNoImage
	}
	return err
}

// cacheKey names one resized variant of one file version.
func cacheKey(path string, size, mtime int64, maxW, maxH, quality int, ext string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%d|%d|%d|%s", path, size, mtime, maxW, maxH, quality, ext)))
	return hex.EncodeToString(sum[:12])
}
