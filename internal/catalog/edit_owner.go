package catalog

import (
	"context"
	"slices"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// fromFiles names the fields that belong to an item's music files, so are not
// edited in Skein (ADR 0024). A field already edited stays editable, so the
// edit can be undone.
func (s *Store) fromFiles(ctx context.Context, it dbq.Item, edited media.ItemEdit) ([]string, error) {
	owned := []string{}
	switch it.Kind {
	case media.Artist:
		owned = []string{"genres"}
	case media.Album, media.Track:
		owned = []string{"genres"} // apps read music genres from the files
		files, err := s.q.TagTargets(ctx, it.ID)
		if err != nil {
			return nil, err
		}
		if blocked(files) == "" {
			owned = append(owned, "name", "sortName", "year")
		}
	}
	return slices.DeleteFunc(owned, edited.Sets), nil
}
