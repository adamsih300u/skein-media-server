package native

import (
	"context"
	"log/slog"

	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// cardKinds is the order a card looks for a picture. An episode inherits its
// show's backdrop, so the show's art comes before the episode still.
var cardKinds = []media.ImageKind{media.ImageBackdrop, media.ImagePrimary}

// continueCards registers one 16:9 picture per card and returns its tag by
// item id. An item with no image gets no entry.
func (s *Server) continueCards(ctx context.Context, items []catalog.Item) map[string]string {
	cards := make(map[string]string, len(items))
	if s.Art == nil {
		return cards
	}
	tags, err := s.Art.Tags(ctx, items)
	if err != nil {
		slog.Warn("continue cards", "err", err)
		return cards
	}
	for _, it := range items {
		for _, kind := range cardKinds {
			src := tags[it.ID][kind]
			if src == "" {
				continue
			}
			tag, err := s.Art.RegisterCard(artwork.TileCard{ItemID: it.ID, Kind: kind, Tag: src})
			if err != nil {
				slog.Warn("continue card", "item", it.ID, "err", err)
				break
			}
			cards[it.ID.String()] = tag
			break
		}
	}
	return cards
}
