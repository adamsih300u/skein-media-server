package native

import (
	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// listFilter holds the parameters that listItems and itemLetters share.
type listFilter struct {
	Library, Person, Collection *uuid.UUID
	Genre                       *string
	Kinds                       *[]apitypes.ItemKind
	Played, Favorite            *bool
}

// query builds the catalog query. Both calls use it, so a letter's offset
// always fits the list.
func (f listFilter) query() catalog.Query {
	q := catalog.Query{LibraryID: f.Library, PersonID: f.Person, CollectionID: f.Collection,
		TitleGenre: val(f.Genre), Played: f.Played, Favorite: f.Favorite}
	if f.Kinds != nil {
		for _, k := range *f.Kinds {
			q.Kinds = append(q.Kinds, media.ItemKind(k))
		}
	}
	if f.Collection != nil && len(q.Kinds) == 0 { // the tag also sits on seasons and episodes
		q.Kinds = []media.ItemKind{media.Movie, media.Series}
	}
	q.TopLevel = f.Library != nil && len(q.Kinds) == 0
	return q
}
