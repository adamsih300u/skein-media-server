// Package libtile gives every library one tile picture: a 16:9 fan of the
// library's posters on a theme color. The server draws it, and the web app,
// the iPhone and Roku apps and Jellyfin apps all show that same picture and
// add the library name themselves. Nothing else draws a library tile.
package libtile

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/appearance"
	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// Maker names the tile picture of each library for the caller in ctx.
type Maker struct {
	Art        *artwork.Service
	Appearance *appearance.Store
}

// Tags returns each library's tile tag. Posters are drawn under the caller's
// access, so a tag names only posters that caller may see. A server with no
// artwork service has no tiles and returns an empty map.
func (m Maker) Tags(ctx context.Context, libs []catalog.Library) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(libs))
	if m.Art == nil || len(libs) == 0 {
		return out, nil
	}
	set := appearance.Defaults()
	if m.Appearance != nil {
		var err error
		if set, err = m.Appearance.Get(ctx); err != nil {
			return nil, err
		}
	}
	ids := make([]uuid.UUID, len(libs))
	for i, l := range libs {
		ids[i] = l.ID
	}
	picks := map[uuid.UUID][]artwork.Poster{}
	if set.LibraryTiles == appearance.TilePosters {
		var err error
		if picks, err = m.Art.Posters(ctx, ids); err != nil {
			return nil, err
		}
	}
	for _, l := range libs {
		spec := artwork.TileSpec{
			Color:  appearance.TileColor(set.Theme, l.ID.String()),
			Square: l.Kind == media.Music || l.Kind == media.Audiobooks,
		}
		for _, p := range picks[l.ID] {
			spec.Posters = append(spec.Posters, artwork.TilePoster{ItemID: p.ItemID, Tag: p.Tag})
		}
		tag, err := m.Art.RegisterTile(spec)
		if err != nil {
			return nil, err
		}
		out[l.ID] = tag
	}
	return out, nil
}
