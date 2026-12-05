package native

import (
	"context"
	"errors"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// GetItemImage serves an image through the shared artwork service.
func (s *Server) GetItemImage(ctx context.Context, req apitypes.GetItemImageRequestObject) (apitypes.GetItemImageResponseObject, error) {
	kind := media.ImageKind(req.Kind)
	if s.Art == nil || !kind.Valid() {
		return apitypes.GetItemImage404Response{}, nil
	}
	p := req.Params
	return imageResponse{art: s.Art, r: requestFrom(ctx), req: artwork.Request{
		ItemID: req.Id, Kind: kind, Index: val(p.Index), MaxWidth: val(p.MaxWidth), MaxHeight: val(p.MaxHeight),
		Quality: val(p.Quality), Tagged: p.Tag != nil && *p.Tag != "",
	}}, nil
}

// imageResponse writes the image itself, so ETag/304 and HEAD handling are
// the artwork service's, identical to the Jellyfin endpoint.
type imageResponse struct {
	art *artwork.Service
	r   *http.Request
	req artwork.Request
}

func (i imageResponse) VisitGetItemImageResponse(w http.ResponseWriter) error {
	i.art.Write(w, i.r, i.req)
	return nil
}

// ListItemImages lists an item's own images.
func (s *Server) ListItemImages(ctx context.Context, req apitypes.ListItemImagesRequestObject) (apitypes.ListItemImagesResponseObject, error) {
	// The image list isn't behind RLS (images are public by id), so check the
	// caller can see the item first.
	if _, err := s.Catalog.Item(ctx, req.Id); errors.Is(err, catalog.ErrNotFound) {
		return apitypes.ListItemImages200JSONResponse{}, nil
	} else if err != nil {
		return nil, err
	}
	imgs, err := s.Art.List(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListItemImages200JSONResponse, len(imgs))
	for i, im := range imgs {
		out[i] = apitypes.ItemImage{
			Kind: apitypes.ImageKind(im.Kind), Index: int(im.Idx), Source: apitypes.ItemImageSource(im.Source),
			Location: apitypes.ItemImageLocation(im.Location), Locked: im.Locked, Tag: artwork.Tag(im),
			Width: intp(im.Width), Height: intp(im.Height),
		}
	}
	return out, nil
}

// SetItemImageLock locks or unlocks an image.
func (s *Server) SetItemImageLock(ctx context.Context, req apitypes.SetItemImageLockRequestObject) (apitypes.SetItemImageLockResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetItemImageLock403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Art.SetLocked(ctx, req.Id, media.ImageKind(req.Kind), 0, req.Body.Locked)
	if errors.Is(err, artwork.ErrNoImage) {
		return apitypes.SetItemImageLock404JSONResponse(errBody("no such image")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.SetItemImageLock204Response{}, nil
}

// val is the value p points to, or the zero value for an absent parameter.
func val[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
