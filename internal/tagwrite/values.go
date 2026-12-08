package tagwrite

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// Values is what the files say for the fields an admin edit can cover.
type Values struct {
	Name, SortName string
	Year           *int32
}

// FileValues returns them for an item: what the scanner read where an edit
// covers it, otherwise what the item shows.
func FileValues(ctx context.Context, q *dbq.Queries, item dbq.Item) (Values, error) {
	v := Values{Name: item.Name, SortName: item.SortName, Year: item.Year}
	e, err := q.GetItemEdit(ctx, item.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	if e.Name != nil {
		v.Name = e.ScannedName
	}
	if e.SortName != nil {
		v.SortName = e.ScannedSort
	}
	if e.Year != nil {
		v.Year = e.ScannedYear
	}
	return v, nil
}

// dropMasked removes the admin edits of exactly the fields written: titles on
// the item itself, year and genres on it and every written track.
func dropMasked(ctx context.Context, q *dbq.Queries, item dbq.Item, e media.MusicEdit, written []dbq.TagTargetsRow) error {
	name, sort := e.Title != nil, e.TitleSort != nil
	if item.Kind == media.Album {
		name, sort = e.Album != nil, e.AlbumSort != nil
	}
	self := []uuid.UUID{item.ID}
	if err := q.DropItemEdits(ctx, dbq.DropItemEditsParams{Ids: self, DropName: name, DropSort: name || sort}); err != nil {
		return err
	}
	all := self
	for _, t := range written {
		all = append(all, t.ID)
	}
	if e.Year != nil {
		if err := q.DropItemEdits(ctx, dbq.DropItemEditsParams{Ids: all, DropYear: true}); err != nil {
			return err
		}
	}
	if e.Genres != nil {
		return q.DropGenreEdits(ctx, all)
	}
	return nil
}
