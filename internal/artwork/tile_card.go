package artwork

import (
	"context"
	"image"
	"os"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/media"
)

// TileCard names the one source picture a Continue watching card shows.
type TileCard struct {
	ItemID uuid.UUID       `json:"itemId"`
	Kind   media.ImageKind `json:"kind"`
	Tag    string          `json:"tag"` // the source image's tag, so a replaced image redraws the card
}

// RegisterCard saves the card under its tag and returns the tag. It shares
// the tile store, so cards are cached, pruned and prewarmed like library tiles.
func (s *Service) RegisterCard(c TileCard) (string, error) {
	return s.RegisterTile(TileSpec{Card: &c})
}

// drawCard draws the card's source picture as a 16:9 JPEG at the given width.
func (s *Service) drawCard(ctx context.Context, c TileCard, width int, path string) error {
	v, err := s.variant(ctx, Request{ItemID: c.ItemID, Kind: c.Kind, MaxWidth: width})
	if err != nil {
		return err
	}
	f, err := os.Open(v.path)
	if err != nil {
		return err
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	s.slots <- struct{}{}
	data, err := renderCard(src, width)
	<-s.slots
	if err != nil {
		return err
	}
	return writeAtomic(path, data)
}
