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

// source is one tile to draw.
type source struct {
	artwork.PosterSource
	square bool
}

// Tags returns each library's tile tag. Posters are drawn under the caller's
// access, so a tag names only posters that caller may see. A server with no
// artwork service has no tiles and returns an empty map.
func (m Maker) Tags(ctx context.Context, libs []catalog.Library) (map[uuid.UUID]string, error) {
	list := make([]source, len(libs))
	for i, l := range libs {
		list[i] = source{
			PosterSource: artwork.PosterSource{ID: l.ID, Tags: l.PosterTags},
			square:       l.Kind == media.Music || l.Kind == media.Audiobooks,
		}
	}
	return m.draw(ctx, list)
}

// CollectionTags returns each collection's tile tag, drawn like a library's.
func (m Maker) CollectionTags(ctx context.Context, cols []catalog.Collection) (map[uuid.UUID]string, error) {
	list := make([]source, len(cols))
	for i, c := range cols {
		list[i] = source{PosterSource: artwork.PosterSource{ID: c.ID, Tags: []string{c.Tag}}}
	}
	return m.draw(ctx, list)
}

func (m Maker) draw(ctx context.Context, list []source) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(list))
	if m.Art == nil || len(list) == 0 {
		return out, nil
	}
	set := appearance.Defaults()
	if m.Appearance != nil {
		var err error
		if set, err = m.Appearance.Get(ctx); err != nil {
			return nil, err
		}
	}
	picks := map[uuid.UUID][]artwork.Poster{}
	if set.LibraryTiles == appearance.TilePosters {
		from := make([]artwork.PosterSource, len(list))
		for i, s := range list {
			from[i] = s.PosterSource
		}
		var err error
		if picks, err = m.Art.Posters(ctx, from); err != nil {
			return nil, err
		}
	}
	for _, s := range list {
		spec := artwork.TileSpec{Color: appearance.TileColor(set.Theme, s.ID.String()), Square: s.square}
		for _, p := range picks[s.ID] {
			spec.Posters = append(spec.Posters, artwork.TilePoster{ItemID: p.ItemID, Tag: p.Tag})
		}
		tag, err := m.Art.RegisterTile(spec)
		if err != nil {
			return nil, err
		}
		out[s.ID] = tag
	}
	return out, nil
}
