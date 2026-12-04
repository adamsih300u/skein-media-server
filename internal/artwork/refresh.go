package artwork

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
	"github.com/adamsih300u/skein/internal/providers/httpx"
)

// Store is the database side of a refresh. *dbq.Queries satisfies it.
type Store interface {
	ListImages(ctx context.Context, itemID uuid.UUID) ([]dbq.ItemImage, error)
	UpsertImage(ctx context.Context, arg dbq.UpsertImageParams) error
	MediaImageAt(ctx context.Context, path string) (int64, error)
}

// Refresher fills an item's missing art from providers.
type Refresher struct {
	Providers *providers.Registry
	Store     Store
	HTTP      *httpx.Client // image downloads
	DataDir   string
}

// ItemJob is one item to refresh. For seasons and episodes Target.IDs are
// the series' ids.
type ItemJob struct {
	ID     uuid.UUID
	Target providers.Target
	Place  placement
	Opts   media.LibraryOptions
	Force  bool
}

// Item refreshes one item and returns how many images it saved.
func (r *Refresher) Item(ctx context.Context, j ItemJob) (int, error) {
	if !j.Opts.FetchMissingArt || !r.Providers.Enabled() {
		return 0, nil
	}
	imgs, err := r.Store.ListImages(ctx, j.ID)
	if err != nil {
		return 0, err
	}
	cur := map[media.ImageKind]*dbq.ItemImage{}
	for i := range imgs {
		if imgs[i].Idx == 0 {
			cur[imgs[i].Kind] = &imgs[i]
		}
	}
	var todo []media.ImageKind
	for _, k := range media.WantedImages[j.Target.Kind] {
		if needsFetch(j.Opts, cur[k], j.Force) {
			todo = append(todo, k)
		}
	}
	if len(todo) == 0 {
		return 0, nil
	}
	cands, err := r.candidates(ctx, j)
	if err != nil {
		return 0, err
	}
	saved := 0
	for _, k := range todo {
		ok, err := r.fill(ctx, j, k, cur[k], cands)
		if err != nil {
			return saved, err
		}
		if ok {
			saved++
		}
	}
	return saved, nil
}

// candidates asks each enabled provider in the library's order. A bad key
// stops the job; any other provider error skips that provider.
func (r *Refresher) candidates(ctx context.Context, j ItemJob) ([]providers.Candidate, error) {
	var out []providers.Candidate
	for _, p := range r.Providers.Ordered(j.Opts.Providers) {
		c, err := p.Images(ctx, j.Target, j.Opts.Language)
		if errors.Is(err, httpx.ErrUnauthorized) || ctx.Err() != nil {
			return nil, errors.Join(err, ctx.Err())
		}
		if err != nil {
			slog.Warn("art: provider failed", "provider", p.Source(), "item", j.ID, "err", err)
			continue
		}
		out = append(out, c...)
	}
	return out, nil
}

// maxTries is how many ranked candidates fill tries before giving up.
const maxTries = 3

// fill downloads the best usable candidate for one kind and records it.
// A candidate that is missing or not a decodable image is skipped for the
// next one.
func (r *Refresher) fill(ctx context.Context, j ItemJob, k media.ImageKind, cur *dbq.ItemImage, cands []providers.Candidate) (bool, error) {
	ranked := Rank(cands, k, j.Opts.Providers, j.Opts.Language)
	for i, best := range ranked[:min(len(ranked), maxTries)] {
		if cur != nil && cur.RemoteUrl == best.URL {
			return false, nil // already showing the best one
		}
		img, err := download(ctx, r.HTTP, best.URL)
		if errors.Is(err, errNotImage) || errors.Is(err, httpx.ErrNotFound) {
			slog.Warn("art: skipped download", "item", j.ID, "kind", k, "try", i+1, "err", err)
			continue
		}
		if err != nil {
			return false, err
		}
		return r.save(ctx, j, k, cur, best, img)
	}
	return false, nil
}

// save writes a downloaded image and records it.
func (r *Refresher) save(ctx context.Context, j ItemJob, k media.ImageKind, cur *dbq.ItemImage, best providers.Candidate, img fetched) (bool, error) {
	path, loc, err := r.write(ctx, j, k, extOf(best.URL), img.data)
	if err != nil {
		return false, err
	}
	w, h := int32(img.width), int32(img.height)
	if err := r.Store.UpsertImage(ctx, dbq.UpsertImageParams{
		ItemID: j.ID, Kind: k, Idx: 0, Source: best.Source, Location: loc,
		Path: path, RemoteUrl: best.URL, Width: &w, Height: &h,
	}); err != nil {
		return false, err
	}
	if cur != nil && cur.Location == media.LocationCentral && cur.Path != path {
		_ = os.Remove(cur.Path) // replaced; a different extension leaves the old file behind
	}
	return true, nil
}

// write saves next to the media when the library asks for it and Skein may
// write there, otherwise in the central store. It never overwrites a file
// Skein didn't write.
func (r *Refresher) write(ctx context.Context, j ItemJob, k media.ImageKind, ext string, data []byte) (string, media.ImageLocation, error) {
	if j.Opts.ImageStore == media.StoreMedia {
		if p := mediaPath(j.Place, k, ext); p != "" {
			ok, err := r.mayWrite(ctx, p)
			if err != nil {
				return "", "", err
			}
			if ok {
				if err := writeAtomic(p, data); err == nil {
					return p, media.LocationMedia, nil
				} else {
					slog.Warn("art: media folder not writable, using central store", "path", p, "err", err)
				}
			}
		}
	}
	p := centralPath(r.DataDir, j.ID, k, 0, ext)
	return p, media.LocationCentral, writeAtomic(p, data)
}

// mayWrite: a new file, or one Skein wrote earlier.
func (r *Refresher) mayWrite(ctx context.Context, p string) (bool, error) {
	if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	n, err := r.Store.MediaImageAt(ctx, p)
	return n > 0, err
}
